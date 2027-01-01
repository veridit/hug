package cache

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/veridit/hug/huginn/internal/task"
)

// schemaFingerprints is the fingerprint of each SchemaVersion: one line
// per bump, never edited, so a reader sees when what a cache holds
// changed (6q1d1t). 30's was taken afterwards, on 4b1a5781 with this test
// copied in: every commit from there to 0201dca6 has it, 99e99eb6 (8a0ybb)
// is the first that does not.
var schemaFingerprints = map[string]string{
	"30": "f4e73995e99e72daf32a7a484c157ddaff7cc3059ff95f6480c78c7825c0a5b9",
	"31": "d99149ebcf924c95d74b898fc67b6cbef660ff0b5c198a29eb0ee89d96c2db34",
	"32": "5830158daac53a2126430b36c2691c945f0763ce3753494a2b6c83af215919f4",
	"33": "7b55fdc229d4efa883a4a6374c673b2848107789deb05445fd1e816cdc5188e7",
	"34": "427994045d47e80fcb78d07f3c363b26c95db1410105a9450aba7c5d50138d72",
	"35": "3ca237cd0e1f23ac839582af6ec81086699d7275ef33e795bbd536659eddc73f",
	"36": "6797fd130f9d66b15b1dcb0818d816a87718f604da88cf2fc2b1f3e8fbd4bd0e",
	"37": "d9ce34f8509455117a30498f0f09d6dd3d8ab2b5f6c195f4352301ea9f45bdea",
	"38": "7c08f236e1eed0d12032bbb517db2305a32b88d2407dc2bf20780c3b17c1b652",
	"39": "69daaba76b6beea7be4859507dea1c60a759c91096aca27ec960a723ed0629bc",
	"41": "a0808977aed1f77d55ddb6eee28407e3d731bcb814ab18cd25e35ea4bfb7b32e",
	"42": "f3e2cc6aa8ebe251648ad2fe808b30d4d5b0af56c716536a4b42ac71bcfb38b9",
	"43": "0c610a1769472de3c594b2c9c76351cec19773a3139abe38167f1d1dab7609d3",
	"44": "cc24d191251a1221a3ad1a5a8a0849eeb3de1d191a59e13432d9cb8cb6cdb206",
	"45": "551c5bf74d17ae8ec609ce6ba4cfd1ed132732002754a53d81c17f5b5583b9f3",
	"46": "551c5bf74d17ae8ec609ce6ba4cfd1ed132732002754a53d81c17f5b5583b9f3",
	"47": "9f00fc0b509f4f666016da60481834193088bf19691b46aaa036f614a50e9147",
	"48": "3cd00635a2a5f2a00a0fda2c907ef17188222f168433f0b827bf39ad16f08cdb",
	"49": "d40129bcf7706c706c38c2c37daf79955e8c10caf0043f9af3a9b0565014bef8",
	"50": "5b461c934496e752c4c3820c94354039cfd852f8d48f9f2478de4c66a3055f14",
	"51": "8238904f1f9953f53d69f1373fb02f94d41c8859dd54e34fd7cc1f84931a0017",
	"53": "4285bcf60c666ed9d380fa8a4eb5e11883ed89625c213574f4ac899f4b33fc46",
	"54": "7aaa399839b20d5b031ced9e71eea21f67dabf7b87ceb255b81f93b53bbf4872",
	"55": "45a0315ef15c78acfe0cc3025c238b4b6735bc58c5e70f4fad27f2110937a69f",
	"57": "3a52b37cb580f63e6cfa2cb4c43a750dc2107dbb38c5fd4f1890101a4628c0ba",
	"56": "292e108cbb4a59374265cebbd71b38ff2d2d83f69688bcf0bdf86a591701a02d",
	"52": "ad13a2e8cb54bb4686a1f4eb6f6fb3774a9af18ec8660c1c5164973176c3b8a7",
	"40": "d7f9cb68d9a1d40c5ae4f50df7ba41470577bf633954332d6d720f9237ac363c",
}

// schemaCorpus holds the task files whose parse the fingerprint covers.
const schemaCorpus = "testdata/schema"

// schemaFingerprint hashes what a cache written by this hug holds and
// another hug would serve as fresh: the rule tables Parse reads
// (task.ParseRules), the shape of the cached record (a field an older hug
// never filled decodes as zero), and for each corpus file the Task, the
// Findings and the texts the sync stores.
func schemaFingerprint(t *testing.T) string {
	t.Helper()
	old := task.Now // untilFindings' fix names tomorrow
	task.Now = func() time.Time { return time.Date(2026, 11, 22, 12, 0, 0, 0, time.Local) }
	defer func() { task.Now = old }()
	h := sha256.New()
	add := func(label string, v any) {
		b, e := json.Marshal(v)
		if e != nil {
			t.Fatal(label, e)
		}
		fmt.Fprintf(h, "%s %d\n", label, len(b))
		h.Write(b)
	}
	add("rules", task.ParseRules())
	add("record", typeShape(reflect.TypeOf(record{}), map[reflect.Type]bool{}))
	var paths []string
	e := filepath.WalkDir(schemaCorpus, func(p string, d fs.DirEntry, e error) error {
		if e == nil && !d.IsDir() && strings.HasSuffix(p, ".md") && filepath.Base(p) != "README.md" {
			rel, e := filepath.Rel(schemaCorpus, p)
			if e != nil {
				return e
			}
			paths = append(paths, filepath.ToSlash(rel)) // one order and one label on every OS
		}
		return e
	})
	if e != nil {
		t.Fatal(e)
	}
	sort.Strings(paths)
	if len(paths) < 10 {
		t.Fatalf("the schema corpus has %d task files, want 10", len(paths))
	}
	for _, rel := range paths {
		b, e := os.ReadFile(filepath.Join(schemaCorpus, filepath.FromSlash(rel)))
		if e != nil {
			t.Fatal(e)
		}
		// A Windows checkout may turn LF into CRLF; the corpus is LF.
		b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
		d := task.Parse(rel, b)
		// As a cache row holds them: Findings written with their Code and
		// Fix (MarshalJSON fills both) and read back, so a change to the
		// code table or a default fix counts and severity, looked up on
		// every read, does not. Texts as table texts and the lean Refs.
		rows, e := json.Marshal(d.Findings)
		if e != nil {
			t.Fatal(e)
		}
		var fs []task.Finding
		if e := json.Unmarshal(rows, &fs); e != nil {
			t.Fatal(e)
		}
		type stored struct {
			Path, Problem, Code, Fix string
			Line                     int
		}
		read := make([]stored, len(fs))
		for i, f := range fs {
			read[i] = stored{f.Path, f.Problem, f.Code, f.Fix, f.Line}
		}
		add("task "+rel, d.Task)
		add("findings "+rel, read)
		add("bodies "+rel, string(encodeBodies(d.Task.Texts)))
		add("refs "+rel, lean(d.Task.Texts))
	}
	return hex.EncodeToString(h.Sum(nil))
}

// typeShape names t's fields and their types, recursively: a field added
// to Task, Finding or Texts changes it.
func typeShape(t reflect.Type, seen map[reflect.Type]bool) string {
	switch t.Kind() {
	case reflect.Pointer:
		return "*" + typeShape(t.Elem(), seen)
	case reflect.Slice:
		return "[]" + typeShape(t.Elem(), seen)
	case reflect.Map:
		return "map[" + typeShape(t.Key(), seen) + "]" + typeShape(t.Elem(), seen)
	case reflect.Struct:
		if seen[t] {
			return t.String()
		}
		seen[t] = true
		var b strings.Builder
		b.WriteString(t.String() + "{")
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			fmt.Fprintf(&b, "%s %s %q;", f.Name, typeShape(f.Type, seen), f.Tag)
		}
		return b.String() + "}"
	}
	return t.String()
}

// 6q1d1t: a change to what Parse makes of a task file, or to the record
// the cache keeps, bumps SchemaVersion, else an older hug's cache (same
// file, cache-SchemaVersion.db) is served as this one's. 8a0ybb changed
// SectionOrder under schema 30 and v0.7.103 served v0.7.101's
// section-order finding.
func TestSchemaFingerprint(t *testing.T) {
	fp := schemaFingerprint(t)
	want, ok := schemaFingerprints[SchemaVersion]
	if !ok {
		t.Fatalf("SchemaVersion %s has no fingerprint\nfix: add %q: %q to schemaFingerprints in huginn/internal/cache/fingerprint_test.go", SchemaVersion, SchemaVersion, fp)
	}
	if fp != want {
		t.Fatalf("what a cache holds changed (parse rules, the parse of %s, or the cached record) and SchemaVersion is still %s: an older hug's cache-%s.db would be served as this one's\nfix: bump SchemaVersion in huginn/internal/cache/cache.go with a comment for the change, then add \"NEW\": %q to schemaFingerprints in huginn/internal/cache/fingerprint_test.go", schemaCorpus, SchemaVersion, SchemaVersion, fp)
	}
}
