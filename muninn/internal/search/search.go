// Package search ranks units for a query. The algorithm is seid search's:
//
//  1. concepts matching query words (exact for <=5 chars, substring otherwise) and bigrams
//  2. communities of those concepts
//  4. direct concept hits score 2 per concept; other concepts of the same
//     communities score 1 (community expansion)
//  5. FTS5: title match +2, content match +1 per query word;
//     5b conjunction bonus +5*n when all n>=2 words match; bigram phrase +3
//     5c semantic cosine (only sims > floor count), weight 10
//  6. total = keyword + log(1+community) + semantic*weight; reserve the first
//     slots for the strongest semantic matches, then fill by total.
//
// muninn adds: a 1-bit Hamming prefilter before exact cosine when the corpus
// is large, a minimum total score for automatic recall, and --explain output.
package search

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/veridit/hug/muninn/internal/embed"
	"github.com/veridit/hug/muninn/internal/index"
	"github.com/veridit/hug/muninn/internal/store"
)

// Options tunes a search.
type Options struct {
	Limit          int
	MinScore       float64 // drop results below this total (0 = keep all)
	SemanticWeight float64
	SemanticFloor  float64
	SemanticSlots  int
	Scopes         []string // empty = all
	ScopeFor       func(store.Unit) (string, bool)
	Kinds          []string // empty = all
	DocumentQuery  bool     // dedupe compares a proposed document to indexed documents
	// Embedded marks the query as embedded by the caller, before it took
	// the write turn (t0qap9): Search then never calls the embedder, and
	// QueryVector (nil when that embed failed) is the query's vector,
	// embedded as a document under the current pipeline.
	Embedded    bool
	QueryVector []float32
	// BM25Scale > 0 scores full-text matches with FTS5 BM25 (title weighted
	// 2, body and tags 1), multiplied by this scale, instead of flat points
	// per word (title +2, body +1). BM25 weighs rare words (ticket ids,
	// branch and project names) up and common words down, and normalises
	// for memory length. 0 keeps the flat points.
	BM25Scale float64
}

// DefaultOptions mirrors seid search.
func DefaultOptions() Options {
	return Options{Limit: 10, SemanticWeight: 10, SemanticFloor: 0.3, SemanticSlots: 3}
}

// Result is one ranked unit with its per-signal scores.
type Result struct {
	Unit      store.Unit
	Keyword   int
	Community int
	Semantic  float64 // raw cosine
	Total     float64
	// Coverage is the fraction of (non-stopword) query words found in the unit
	// by full-text search, 0..1.
	Coverage float64
	// SemanticOn is true when the query embedding succeeded, so Semantic is
	// meaningful (0 then means "below the floor", not "unknown").
	SemanticOn bool
}

// Explain renders the score breakdown.
func (r Result) Explain() string {
	return fmt.Sprintf("total=%.2f keyword=%d community=%d(+%.2f) semantic=%.3f coverage=%.2f", r.Total, r.Keyword,
		r.Community, math.Log(1+float64(r.Community)), r.Semantic, r.Coverage)
}

// Searcher runs queries against the store.
type Searcher struct {
	DB       *store.DB
	Embedder embed.Embedder // nil = keyword-only

	pmu     sync.Mutex
	pending *prefetch // the prompt's embedding started by PrefetchQuery
}

type acc struct {
	kw, comm, words int
	bm              float64 // BM25 keyword score (Options.BM25Scale)
}

// QueryWords tokenises a query, dropping stopwords and 1-char tokens.
func QueryWords(q string) []string {
	var out []string
	for _, w := range index.Words(q) {
		if len(w) > 1 && !index.IsStopword(w) {
			out = append(out, w)
		}
	}
	return out
}

func bigrams(ws []string) []string {
	var out []string
	for i := 0; i+1 < len(ws); i++ {
		out = append(out, ws[i]+" "+ws[i+1])
	}
	return out
}

// fts5Quote makes a phrase literal so operator characters cannot break MATCH.
func fts5Quote(s string) string { return `"` + strings.ReplaceAll(s, `"`, `""`) + `"` }

// PrefilterAbove is the corpus size above which sketches prefilter cosine.
const PrefilterAbove = 4096

// Search ranks units for query.
func (s *Searcher) Search(ctx context.Context, query string, o Options) ([]Result, error) {
	if o.Limit <= 0 {
		o.Limit = 10
	}
	words := QueryWords(query)
	scores := map[int64]*acc{}
	get := func(id int64) *acc {
		a := scores[id]
		if a == nil {
			a = &acc{}
			scores[id] = a
		}
		return a
	}

	// 1. matching concepts.
	concepts := map[int]bool{}
	addConcepts := func(q string, args ...any) error {
		rows, err := s.DB.QueryContext(ctx, q, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var id int
			rows.Scan(&id)
			concepts[id] = true
		}
		return rows.Err()
	}
	// Each distinct word and bigram is looked up once: concepts is a set, so
	// a repeated word (a transcript repeats many) adds nothing. Words longer
	// than 5 match as `term LIKE '%w%'`, all of them in one read of concepts
	// (likeConcepts) instead of one full-table scan per word.
	looked := map[string]bool{}
	var likes []string
	for _, w := range words {
		if looked[w] {
			continue
		}
		looked[w] = true
		var err error
		if len(w) <= 5 {
			err = addConcepts(`SELECT id FROM concepts WHERE term=?`, w)
		} else if p := "%" + w + "%"; len(p) <= likePatternLimit {
			likes = append(likes, p)
		} else {
			err = addConcepts(`SELECT id FROM concepts WHERE term LIKE ?`, p)
		}
		if err != nil {
			return nil, err
		}
	}
	if len(likes) > 0 {
		if err := s.likeConcepts(ctx, likes, concepts); err != nil {
			return nil, err
		}
	}
	lookedBigram := map[string]bool{}
	for _, b := range bigrams(words) {
		if lookedBigram[b] {
			continue
		}
		lookedBigram[b] = true
		if err := addConcepts(`SELECT id FROM concepts WHERE term=?`, b); err != nil {
			return nil, err
		}
	}
	if len(concepts) > 0 {
		ids := intList(concepts)
		// 4. direct hits: 2 points per matching concept in a unit.
		rows, err := s.DB.QueryContext(ctx, `SELECT unit_id, COUNT(*) FROM unit_concepts WHERE concept_id IN (`+ids+`) GROUP BY unit_id`)
		if err != nil {
			return nil, err
		}
		direct := map[int64]int{}
		for rows.Next() {
			var u int64
			var n int
			rows.Scan(&u, &n)
			get(u).kw += 2 * n
			direct[u] = n
		}
		rows.Close()
		// 2+4. community expansion: 1 point per other concept of the query communities.
		rows, err = s.DB.QueryContext(ctx, `SELECT unit_id, SUM(n) FROM unit_communities
		  WHERE community_id IN (SELECT DISTINCT community_id FROM communities WHERE concept_id IN (`+ids+`))
		  GROUP BY unit_id`)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var u int64
			var n int
			rows.Scan(&u, &n)
			if c := n - direct[u]; c > 0 {
				get(u).comm += c
			}
		}
		rows.Close()
	}

	// 5. FTS5 per word: title +2, content (body or tags) +1, or BM25.
	match := func(col, term string, f func(int64)) error {
		rows, err := s.DB.QueryContext(ctx, `SELECT rowid FROM units_fts WHERE `+col+` MATCH ?`, fts5Quote(term))
		if err != nil {
			return nil // a malformed term never fails the whole search
		}
		defer rows.Close()
		for rows.Next() {
			var id int64
			rows.Scan(&id)
			f(id)
		}
		return rows.Err()
	}
	if o.BM25Scale > 0 {
		if err := s.bm25(ctx, words, o, get); err != nil {
			return nil, err
		}
	}
	for _, w := range words {
		if o.BM25Scale > 0 {
			break
		}
		hit := map[int64]bool{}
		if err := match("title", w, func(id int64) { get(id).kw += 2; hit[id] = true }); err != nil {
			return nil, err
		}
		if err := match("units_fts", w, func(id int64) {
			if !hit[id] {
				get(id).kw++
			}
			hit[id] = true
		}); err != nil {
			return nil, err
		}
		for id := range hit {
			get(id).words++
		}
	}
	// 5b. conjunction bonus and bigram phrases.
	if n := len(words); n >= 2 {
		for _, a := range scores {
			if a.words >= n {
				a.kw += 5 * n
			}
		}
		for _, b := range bigrams(words) {
			if err := match("units_fts", b, func(id int64) { get(id).kw += 3 }); err != nil {
				return nil, err
			}
		}
	}

	// 5c. semantic similarity.
	sem := map[int64]float64{}
	semOn := false
	if o.Embedded {
		if o.QueryVector != nil && s.Embedder != nil && strings.TrimSpace(query) != "" &&
			s.DB.GetMeta("pipeline_hash") == index.PipelineHash(s.Embedder.Model()) {
			semOn = true
			if err := s.semantic(ctx, o.QueryVector, o, sem); err != nil {
				return nil, err
			}
			for id := range sem {
				get(id)
			}
		}
	} else if s.Embedder != nil && strings.TrimSpace(query) != "" &&
		(!o.DocumentQuery || s.DB.GetMeta("pipeline_hash") == index.PipelineHash(s.Embedder.Model())) {
		// Embed the query the way the active pipeline's documents were
		// embedded (mid-migration that may be the previous prompt recipe).
		qtext := s.queryText(query, o)
		vecs, err := s.takePrefetch(qtext)
		if vecs == nil && err == nil {
			vecs, err = s.Embedder.Embed(ctx, []string{qtext})
		}
		if err == nil && len(vecs) == 1 {
			semOn = true
			if err := s.semantic(ctx, vecs[0], o, sem); err != nil {
				return nil, err
			}
			for id := range sem {
				get(id)
			}
		}
	}

	// Score candidates without touching rows, keep the best few (by total and
	// by semantic, for the reserved slots), and only then load those units.
	// Loading every candidate one query at a time dominated search time.
	type cand struct {
		id    int64
		a     *acc
		total float64
	}
	cands := make([]cand, 0, len(scores))
	// Apply binding before the candidate budget, not only before printing.
	// Otherwise a large other-client corpus can crowd out visible matches.
	visible := map[int64]bool{}
	where, args := ScopeSQL("scope", o.Scopes)
	if o.ScopeFor != nil {
		where, args = "1", nil
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT id,source_id,scope,kind FROM units WHERE active=1 AND (`+where+`)`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var sourceID int64
		var scope, kind string
		if err := rows.Scan(&id, &sourceID, &scope, &kind); err != nil {
			rows.Close()
			return nil, err
		}
		if o.ScopeFor != nil {
			var ok bool
			scope, ok = o.ScopeFor(store.Unit{ID: id, SourceID: sourceID, Scope: scope})
			if !ok {
				continue
			}
		}
		if Allowed(scope, o.Scopes) && Allowed(kind, o.Kinds) {
			visible[id] = true
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	for id, a := range scores {
		if !visible[id] {
			continue
		}
		t := float64(a.kw) + a.bm + math.Log(1+float64(a.comm)) + sem[id]*o.SemanticWeight
		if t > 0.001 && t >= o.MinScore {
			cands = append(cands, cand{id, a, t})
		}
	}
	keep := map[int64]bool{}
	pool := 4*o.Limit + 4*o.SemanticSlots + 16 // headroom for scope/kind/inactive filtering
	sort.Slice(cands, func(i, j int) bool { return cands[i].total > cands[j].total })
	for i := 0; i < len(cands) && i < pool; i++ {
		keep[cands[i].id] = true
	}
	bySem := append([]cand(nil), cands...)
	sort.Slice(bySem, func(i, j int) bool { return sem[bySem[i].id] > sem[bySem[j].id] })
	for i := 0; i < len(bySem) && i < pool; i++ {
		keep[bySem[i].id] = true
	}

	// Load the kept units and apply filters. Identical text from two sources
	// (a jcode memory and its imported copy) is one result.
	results := make([]Result, 0, len(keep))
	seenText := map[string]bool{}
	seenSID := map[string]bool{}
	for _, c := range cands {
		if !keep[c.id] {
			continue
		}
		id, a := c.id, c.a
		u, err := s.DB.GetUnit(id)
		if err == sql.ErrNoRows {
			continue
		}
		if err != nil {
			return nil, err
		}
		if o.ScopeFor != nil {
			var ok bool
			u.Scope, ok = o.ScopeFor(u)
			if !ok {
				continue
			}
		}
		if !u.Active || !s.DB.IsCanonical(u) || !allowed(u.Scope, o.Scopes) || !allowed(u.Kind, o.Kinds) || seenSID[u.SID] || seenText[u.ContentHash] {
			continue
		}
		seenText[u.ContentHash] = true
		seenSID[u.SID] = true
		r := Result{Unit: u, Keyword: a.kw + int(math.Round(a.bm)), Community: a.comm, Semantic: sem[id], Total: c.total, SemanticOn: semOn}
		if len(words) > 0 {
			r.Coverage = math.Min(1, float64(a.words)/float64(len(words)))
		}
		results = append(results, r)
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].Total != results[j].Total {
			return results[i].Total > results[j].Total
		}
		return results[i].Unit.ID < results[j].Unit.ID
	})

	// 6. reserve semantic slots, then fill by total; never pad.
	byS := append([]Result(nil), results...)
	sort.SliceStable(byS, func(i, j int) bool { return byS[i].Semantic > byS[j].Semantic })
	chosen := map[int64]bool{}
	var top []Result
	for _, r := range byS {
		if len(top) >= o.SemanticSlots || r.Semantic <= 0 {
			break
		}
		if r.Total >= o.MinScore {
			chosen[r.Unit.ID] = true
			top = append(top, r)
		}
	}
	for _, r := range results {
		if len(top) >= o.Limit {
			break
		}
		if !chosen[r.Unit.ID] && r.Total >= o.MinScore {
			chosen[r.Unit.ID] = true
			top = append(top, r)
		}
	}
	sort.SliceStable(top, func(i, j int) bool { return top[i].Total > top[j].Total })
	if len(top) > o.Limit {
		top = top[:o.Limit]
	}
	return top, nil
}

// semantic scores every embedded active unit by cosine; above PrefilterAbove
// vectors it first keeps the closest candidates by sketch Hamming distance.
func (s *Searcher) semantic(ctx context.Context, q []float32, o Options, out map[int64]float64) error {
	pipeline := s.DB.GetMeta("pipeline_hash")
	if pipeline == "" {
		pipeline = index.PipelineHash(s.Embedder.Model())
	}
	// Candidates: active units in scope with a vector, read from the narrow
	// sketches table (scope and kind filters apply before any vector work).
	all, err := s.sketchDistances(ctx, pipeline, embed.Sketch(q), o)
	if err != nil {
		return err
	}
	// Measured on 5000 random 768-d vectors: keep 256 -> recall@5 0.83,
	// 512 -> 0.91, 1024 -> 0.98. 1024 rescored dot products are cheap.
	if keep := max(1024, 32*o.Limit); len(all) > PrefilterAbove && len(all) > keep {
		sort.Slice(all, func(i, j int) bool { return all[i].d < all[j].d })
		all = all[:keep]
	}
	// Exact rescore: fetch float32 vectors for the candidates only.
	const batch = 500
	for start := 0; start < len(all); start += batch {
		ids := make([]string, 0, batch)
		for _, c := range all[start:min(start+batch, len(all))] {
			ids = append(ids, strconv.FormatInt(c.id, 10))
		}
		rows, err := s.DB.QueryContext(ctx, `SELECT u.id, e.vec FROM units u JOIN embeddings e
		  ON e.content_hash=u.content_hash AND e.pipeline_hash=? WHERE u.id IN (`+strings.Join(ids, ",")+`)`, pipeline)
		if err != nil {
			return err
		}
		for rows.Next() {
			var id int64
			var blob []byte
			if err := rows.Scan(&id, &blob); err != nil {
				rows.Close()
				return err
			}
			if sim := float64(embed.Dot(q, embed.DecodeF32(blob))); sim > o.SemanticFloor {
				out[id] = sim
			}
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return err
		}
	}
	return nil
}

// hd is a unit and its sketch Hamming distance to the query.
type hd struct {
	id int64
	d  int
}

// sketchDistances is the Hamming distance of every active unit in scope to the
// query sketch qs, in the order the units table yields them.
func (s *Searcher) sketchDistances(ctx context.Context, pipeline string, qs []byte, o Options) ([]hd, error) {
	// Two plain scans joined here by content hash: the join in SQL was one
	// primary-key lookup per unit (113-137 ms on 30,000 units, 70 as two scans).
	// The units query keeps the old WHERE and no ORDER BY, so its rows reach
	// the unstable sort in the order they did (ties at the cut-off). Both reads
	// share one read snapshot (a plain BEGIN: the pool's BeginTx is immediate,
	// a writer), so a write between them cannot pair a unit with other sketches.
	conn, err := s.DB.Conn(ctx)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	if _, err := conn.ExecContext(ctx, `BEGIN`); err != nil {
		return nil, err
	}
	defer conn.ExecContext(context.WithoutCancel(ctx), `ROLLBACK`)
	sketches := map[string][]byte{}
	srows, err := conn.QueryContext(ctx, `SELECT content_hash, sketch FROM sketches WHERE pipeline_hash=?`, pipeline)
	if err != nil {
		return nil, err
	}
	for srows.Next() {
		var h string
		var sk []byte
		if err := srows.Scan(&h, &sk); err != nil {
			srows.Close()
			return nil, err
		}
		sketches[h] = sk
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		return nil, err
	}
	var all []hd
	where, args := scopeSQL("u.scope", o.Scopes)
	if o.ScopeFor != nil {
		where, args = "1", nil
	}
	rows, err := conn.QueryContext(ctx, `SELECT u.id, u.source_id, u.scope, u.kind, u.content_hash FROM units u WHERE u.active=1 AND (`+where+`)`, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int64
		var sourceID int64
		var scope, kind, hash string
		if err := rows.Scan(&id, &sourceID, &scope, &kind, &hash); err != nil {
			rows.Close()
			return nil, err
		}
		sk, ok := sketches[hash]
		if !ok {
			continue // the join left out a unit with no sketch too
		}
		if o.ScopeFor != nil {
			var ok bool
			scope, ok = o.ScopeFor(store.Unit{ID: id, SourceID: sourceID, Scope: scope})
			if !ok {
				continue
			}
		}
		if !allowed(scope, o.Scopes) || !allowed(kind, o.Kinds) {
			continue
		}
		all = append(all, hd{id, embed.Hamming(qs, sk)})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return all, nil
}

// Similarities is the cosine between query and each unit's stored vector,
// embedded the way Search embeds a query. Units without a vector are left
// out; an embedder error is returned (tool-call recall, n7jbmx).
func (s *Searcher) Similarities(ctx context.Context, query string, ids []int64) (map[int64]float64, error) {
	out := map[int64]float64{}
	if s.Embedder == nil || len(ids) == 0 {
		return out, nil
	}
	pipeline := s.DB.GetMeta("pipeline_hash")
	if pipeline == "" {
		pipeline = index.PipelineHash(s.Embedder.Model())
	}
	qtext := embed.Query(s.Embedder, query)
	if pipeline != index.PipelineHash(s.Embedder.Model()) {
		qtext = s.DB.GetMeta("pipeline_query_prefix") + query
	}
	vecs, err := s.Embedder.Embed(ctx, []string{qtext})
	if err != nil || len(vecs) != 1 {
		return nil, fmt.Errorf("embed tool call: %v", err)
	}
	list := make([]string, len(ids))
	for i, id := range ids {
		list[i] = strconv.FormatInt(id, 10)
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT u.id, e.vec FROM units u JOIN embeddings e
	  ON e.content_hash=u.content_hash AND e.pipeline_hash=? WHERE u.id IN (`+strings.Join(list, ",")+`)`, pipeline)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var blob []byte
		if err := rows.Scan(&id, &blob); err != nil {
			return nil, err
		}
		out[id] = float64(embed.Dot(vecs[0], embed.DecodeF32(blob)))
	}
	return out, rows.Err()
}

// Related returns a unit's stored nearest neighbours.
func (s *Searcher) Related(ctx context.Context, unitID int64, limit int) ([]Result, error) {
	return s.RelatedIn(ctx, unitID, limit, nil)
}

// RelatedIn is Related restricted to scopes (nil = all). A unit outside the
// scopes yields nothing, so an id cannot be used to probe another client's
// memories.
func (s *Searcher) RelatedIn(ctx context.Context, unitID int64, limit int, scopes []string, scopeFns ...func(store.Unit) (string, bool)) ([]Result, error) {
	var scopeFor func(store.Unit) (string, bool)
	if len(scopeFns) > 0 {
		scopeFor = scopeFns[0]
	}
	if len(scopes) > 0 || scopeFor != nil {
		u, err := s.DB.GetUnit(unitID)
		if scopeFor != nil {
			var ok bool
			u.Scope, ok = scopeFor(u)
			if !ok {
				return nil, nil
			}
		}
		if err != nil || !allowed(u.Scope, scopes) {
			return nil, nil
		}
	}
	rows, err := s.DB.QueryContext(ctx, `SELECT nbr_id, sim FROM neighbors WHERE unit_id=? ORDER BY sim DESC`, unitID)
	if err != nil {
		return nil, err
	}
	type ns struct {
		id  int64
		sim float64
	}
	var list []ns
	for rows.Next() {
		var x ns
		rows.Scan(&x.id, &x.sim)
		list = append(list, x)
	}
	rows.Close()
	var out []Result
	seenSID := map[string]bool{}
	for _, x := range list {
		u, err := s.DB.GetUnit(x.id)
		if scopeFor != nil {
			var ok bool
			u.Scope, ok = scopeFor(u)
			if !ok {
				continue
			}
		}
		if err != nil || !u.Active || !s.DB.IsCanonical(u) || seenSID[u.SID] || !allowed(u.Scope, scopes) {
			continue
		}
		seenSID[u.SID] = true
		out = append(out, Result{Unit: u, Semantic: x.sim, Total: x.sim})
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

// scopeSQL turns a scope set into an index-friendly predicate: exact entries
// become equality, "prefix*" entries become a half-open range. allowed()
// remains the authority; this only narrows what SQLite reads.
func ScopeSQL(col string, set []string) (string, []any) {
	var positive, negative []string
	var pa, na []any
	for _, entry := range set {
		s, deny := strings.CutPrefix(entry, "!")
		var clause string
		var args []any
		if p, ok := strings.CutSuffix(s, "*"); ok {
			clause = "(" + col + " >= ? AND " + col + " < ?)"
			args = []any{p, p + "\U0010FFFF"}
		} else {
			clause, args = col+" = ?", []any{s}
		}
		if deny {
			negative, na = append(negative, "NOT ("+clause+")"), append(na, args...)
		} else {
			positive, pa = append(positive, clause), append(pa, args...)
		}
	}
	where := "1"
	if len(positive) > 0 {
		where = "(" + strings.Join(positive, " OR ") + ")"
	}
	if len(negative) > 0 {
		where += " AND " + strings.Join(negative, " AND ")
	}
	return where, append(pa, na...)
}

func scopeSQL(col string, set []string) (string, []any) { return ScopeSQL(col, set) }

// Allowed applies exact/prefix allow rules and mandatory ! exclusions.
// A deny-only set allows everything else. Empty means explicitly unrestricted.
func Allowed(v string, set []string) bool {
	positive, matched := false, false
	for _, entry := range set {
		s, deny := strings.CutPrefix(entry, "!")
		match := s == v || (strings.HasSuffix(s, "*") && strings.HasPrefix(v, strings.TrimSuffix(s, "*")))
		if deny && match {
			return false
		}
		if !deny {
			positive = true
			matched = matched || match
		}
	}
	return !positive || matched
}

func allowed(v string, set []string) bool { return Allowed(v, set) }

func intList(m map[int]bool) string {
	ids := make([]int, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Ints(ids)
	parts := make([]string, len(ids))
	for i, id := range ids {
		parts[i] = fmt.Sprint(id)
	}
	return strings.Join(parts, ",")
}

// bm25 adds FTS5 BM25 scores per query word (title weight 2, body and tags 1).
func (s *Searcher) bm25(ctx context.Context, words []string, o Options, get func(int64) *acc) error {
	seen := map[string]bool{}
	for _, w := range words {
		if seen[w] {
			continue
		}
		seen[w] = true
		// Per word, so coverage and the all-words bonus count words as before.
		rows, err := s.DB.QueryContext(ctx, `SELECT rowid, -bm25(units_fts, 2.0, 1.0, 1.0) FROM units_fts WHERE units_fts MATCH ?`, fts5Quote(w))
		if err != nil {
			continue // a malformed term never fails the whole search
		}
		for rows.Next() {
			var id int64
			var v float64
			if err := rows.Scan(&id, &v); err != nil {
				rows.Close()
				return err
			}
			a := get(id)
			a.bm += v * o.BM25Scale
			a.words++
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// SourceKind is the kind of a source and whether it is a memory file that is
// gone: a pass does not stat every memory file (bkeg94), so a file removed by
// hand stays indexed until the next walk, and is not shown meanwhile.
func SourceKind(db *store.DB, id int64) (kind string, gone bool) {
	var path string
	db.QueryRow(`SELECT kind, path FROM sources WHERE id=?`, id).Scan(&kind, &path)
	if kind == "native" && strings.HasSuffix(path, ".md") {
		_, err := os.Stat(path)
		return kind, os.IsNotExist(err)
	}
	return kind, false
}

// DropGone leaves out the results whose memory file is gone. Callers pass the
// few results they are about to show, never the whole corpus.
func DropGone(db *store.DB, res []Result) []Result {
	kept := make([]Result, 0, len(res))
	for _, r := range res {
		if _, gone := SourceKind(db, r.Unit.SourceID); !gone {
			kept = append(kept, r)
		}
	}
	return kept
}

// queryText is the text Search sends to the embedder for query: the way the
// active pipeline's documents were embedded (mid-migration that may be the
// previous prompt recipe).
func (s *Searcher) queryText(query string, o Options) string {
	qtext := embed.Query(s.Embedder, query)
	if o.DocumentQuery {
		qtext = embed.Documents(s.Embedder, []string{index.EmbeddingText("", query)})[0]
	}
	if !o.DocumentQuery && s.DB.GetMeta("pipeline_hash") != index.PipelineHash(s.Embedder.Model()) {
		qtext = s.DB.GetMeta("pipeline_query_prefix") + query
	}
	return qtext
}

// prefetch is one embedding of a query text, started beside other work.
type prefetch struct {
	qtext  string
	done   chan struct{}
	vecs   [][]float32
	err    error
	cancel context.CancelFunc
}

// PrefetchQuery starts embedding query now, for the Search that follows with
// the same query and options, when the embedder only waits for an answer
// over a socket (embed.NetworkBound) and Search would embed at all. Search
// uses the answer when the text it would send is the same (the pipeline may
// have changed meanwhile), and embeds as before when not; a failure is the
// same failure Search's own call would have had. The goroutine only calls
// Embed: it never reads or writes the store. stop cancels it and waits for
// it, and is safe to call twice.
func (s *Searcher) PrefetchQuery(ctx context.Context, query string, o Options) (stop func()) {
	nb, ok := s.Embedder.(embed.NetworkBound)
	if !ok || !nb.NetworkBound() || o.Embedded || o.DocumentQuery || strings.TrimSpace(query) == "" {
		return func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	p := &prefetch{qtext: s.queryText(query, o), done: make(chan struct{}), cancel: cancel}
	s.pmu.Lock()
	s.pending = p
	s.pmu.Unlock()
	go func() {
		defer close(p.done)
		p.vecs, p.err = s.Embedder.Embed(ctx, []string{p.qtext})
	}()
	return func() {
		cancel()
		<-p.done
		s.pmu.Lock()
		if s.pending == p {
			s.pending = nil
		}
		s.pmu.Unlock()
	}
}

// takePrefetch is the prefetched answer for qtext, waiting for it, or
// (nil, nil) when none was started for exactly this text. It is used once.
func (s *Searcher) takePrefetch(qtext string) ([][]float32, error) {
	s.pmu.Lock()
	p := s.pending
	if p != nil && p.qtext == qtext {
		s.pending = nil
	} else {
		p = nil
	}
	s.pmu.Unlock()
	if p == nil {
		return nil, nil
	}
	<-p.done
	if p.err != nil {
		return nil, p.err
	}
	return p.vecs, nil
}
