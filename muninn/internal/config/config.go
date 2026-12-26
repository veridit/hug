// Package config resolves muninn's directories and settings.
//
// Data and config live in the OS-standard per-user locations, never in the
// repository: $XDG_DATA_HOME / ~/Library/Application Support / %AppData%.
// HUG_HOME overrides everything (used by tests).
package config

import (
	"encoding/json"
	"errors"
	"github.com/veridit/hug/internal/datadir"
	"github.com/veridit/hug/internal/env"
	"os"
	"path/filepath"

	"github.com/veridit/hug/muninn/internal/extract"
)

// Config is the user-editable settings file (config.json in ConfigDir).
type Config struct {
	Extract extract.Config `json:"extract"`
	// Embedder selects the embedding provider: "auto" (default: Ollama when
	// it answers and has EmbedModel, else the built-in model once
	// downloaded), "builtin", "ollama", or "none" (keyword-only).
	Embedder       string `json:"embedder"`
	OllamaURL      string `json:"ollama_url"`
	EmbedModel     string `json:"embed_model"`
	EmbedDelayMS   int    `json:"embed_delay_ms"`
	JcodeMemoryDir string `json:"jcode_memory_dir"` // deprecated: use jcode_homes
	// JcodeHomes are extra JCODE_HOME directories beyond ~/.jcode and the
	// JCODE_INSTANCES registry found in ~/.zshrc.
	JcodeHomes []string `json:"jcode_homes,omitempty"`
	// JcodeDiscover turns off ~/.zshrc instance discovery when false.
	JcodeDiscover *bool `json:"jcode_discover,omitempty"`
	// JcodeShareGlobal is retained for config compatibility only. Deprecated:
	// unified binding never shares the personal jcode instance into clients.
	JcodeShareGlobal bool     `json:"jcode_share_global,omitempty"`
	NotesRoots       []string `json:"notes_roots"`
	// Recall tuning.
	MinScore       float64 `json:"min_score"`
	MaxResults     int     `json:"max_results"`
	SemanticWeight float64 `json:"semantic_weight"`
	SemanticFloor  float64 `json:"semantic_floor"`
	SemanticSlots  int     `json:"semantic_slots"`
	// BM25Scale weighs full-text matches by BM25 (rare words count more,
	// common words less) times this scale; 0 restores flat points per word.
	// 2.0 measured 2026-11-14 on 277 replayed real messages (recall4): long
	// messages +0.39 relevant memories each [CI +0.25, +0.55] with no more
	// irrelevant ones (-0.07 [-0.22, +0.10]); short messages unchanged.
	BM25Scale float64 `json:"bm25_scale"`
	// SkipRecordsAbove: automatic recall leaves out "record" memories (what
	// happened, a state at a time) for messages longer than this many bytes;
	// 0 = never. Default 600. memory_search still finds them.
	SkipRecordsAbove int `json:"skip_records_above"`
	// RelativeFloor drops recall hits scoring below this fraction of the top
	// hit, so one strong match does not drag weak neighbours along.
	RelativeFloor float64 `json:"relative_floor"`
	// RecallMinSemantic is the cosine a memory must reach to be injected
	// automatically. Measured on real memories with nomic-embed-text:
	// unrelated text lands at 0.52-0.62, true matches at 0.66-0.77.
	// Ignored when no embedder is available (keyword-only fallback).
	RecallMinSemantic float64 `json:"recall_min_semantic"`
	// RecallMinSemanticFull applies instead when every query word occurs in
	// the memory ("what indentation" scored 0.633 against the right memory).
	RecallMinSemanticFull float64 `json:"recall_min_semantic_full"`
	// The built-in model scores on its own scale, so it has its own gates
	// (measured: chit-chat max 0.659, true-match p10 0.672 over 2201 memories).
	BuiltinMinSemantic     float64 `json:"builtin_min_semantic"`
	BuiltinMinSemanticFull float64 `json:"builtin_min_semantic_full"`
	ListenAddr             string  `json:"listen_addr"`
	// NudgeBoard: the recall hook adds one line when the task board and the
	// session's work disagree (qawmnb). Unset means on; false turns it off.
	NudgeBoard *bool `json:"nudge_board,omitempty"`
	// ToolRecall: jcode's post_tool_feedback hook also shows the rules,
	// facts and preferences that name a path or command of the agent's tool
	// call, at most 2, each once per session (n7jbmx). Unset means off until
	// the blind measurement on fresh calls passes its bar.
	ToolRecall *bool `json:"tool_recall,omitempty"`
	// Recall holds the recall delivery switches ("recall": {...}).
	Recall RecallSwitches `json:"recall,omitempty"`
	// Team holds hug's team settings ("team": {...}): read by hug's PiG
	// extension (huginn/piginbox), kept here so Save writes them back.
	Team *TeamSettings `json:"team,omitempty"`
	// Pig holds the settings of hug's PiG extension ("pig": {...}): read by it
	// (huginn/pigusage), kept here so Save writes them back.
	Pig *PigSettings `json:"pig,omitempty"`
	// SyncGate is the placement gate at hug mem sync (rnpdnm B). It is
	// local only: config.json is never in a repository, and the terms name
	// clients and people. Absent, sync seeds it once from the local store.
	SyncGate *SyncGate `json:"sync_gate,omitempty"`
}

// SyncGate: Terms are the names (other projects, clients, people) that
// keep a project memory local; Release lists memory ids that push anyway,
// one local exception each (hug mem sync --release ID).
type SyncGate struct {
	Terms   []string `json:"terms"`
	Release []string `json:"release,omitempty"`
}

// ConfigPath is config.json's location.
func ConfigPath() string { return filepath.Join(ConfigDir(), "config.json") }

// BoardNudges reports whether board nudges are on (nudge_board, default true).
func (c Config) BoardNudges() bool { return c.NudgeBoard == nil || *c.NudgeBoard }

// TeamSettings are the settings of a hug team member's session. Compact is
// piginbox.CompactSettings (the extension reads it from this file; the shape is
// repeated here as raw JSON so a Save keeps whatever it holds).
type TeamSettings struct {
	Compact json.RawMessage `json:"compact,omitempty"`
}

// PigSettings: Usage false turns the usage-against-time display of hug's PiG
// extension off (yc7kgz); unset means on.
type PigSettings struct {
	Usage *bool `json:"usage,omitempty"`
}

// ToolRecalls reports whether tool-call recall is on (tool_recall, default off).
func (c Config) ToolRecalls() bool { return c.ToolRecall != nil && *c.ToolRecall }

// RecallSwitches are prototypes of how recall reaches the agent. They change
// when a block arrives, never what is recalled.
type RecallSwitches struct {
	// JcodeMidturn (x8zzzn): jcode's post_tool_feedback hook also recalls
	// each message the person typed into the running turn (a soft
	// interrupt, which runs no turn_start) and puts its block in that tool
	// result; such a message no longer makes the turn's parked block stale.
	// Unset means off until a day of use decides.
	JcodeMidturn *bool `json:"jcode_midturn,omitempty"`
}

// JcodeMidturn reports whether mid-turn recall is on (recall.jcode_midturn,
// default off).
func (c Config) JcodeMidturn() bool { return c.Recall.JcodeMidturn != nil && *c.Recall.JcodeMidturn }

// Defaults returns the built-in configuration.
func Defaults() Config {
	return Config{
		Extract:        extract.Defaults(),
		Embedder:       "auto",
		OllamaURL:      "http://127.0.0.1:11434",
		EmbedModel:     "nomic-embed-text",
		JcodeMemoryDir: "",
		MinScore:       6.0,
		MaxResults:     5,
		SemanticWeight: 10.0, // seid search: semantic_weight
		SemanticFloor:  0.5,
		SemanticSlots:  3, // seid search: reserved semantic slots
		BM25Scale:      2.0,
		// 600 measured 2026-11-15 on 147 fresh messages judged blind (recall4,
		// wdkq16): long messages -2.56 irrelevant each [CI -3.00, -2.08],
		// relevant -0.08 [-0.26, +0.08]; short messages unchanged.
		SkipRecordsAbove:       600,
		RelativeFloor:          0.62, // e2e: weak neighbours land at 0.51-0.60 of the top hit
		RecallMinSemantic:      0.64,
		RecallMinSemanticFull:  0.58,
		BuiltinMinSemantic:     0.665,
		BuiltinMinSemanticFull: 0.62,
		ListenAddr:             "127.0.0.1:7431",
	}
}

// Home returns the HUG_HOME override, if set.
func Home() string { return env.Get(env.Home) }

// DataDir holds the database: HUG_HOME/data, else $XDG_DATA_HOME/muninn,
// else the platform's (internal/datadir, shared with hug task).
func DataDir() string { return datadir.Dir(nil) }

// ConfigDir holds config.json.
func ConfigDir() string {
	if h := Home(); h != "" {
		return filepath.Join(h, "config")
	}
	d, err := os.UserConfigDir()
	if err != nil {
		home, _ := os.UserHomeDir()
		d = filepath.Join(home, ".config")
	}
	return filepath.Join(d, "muninn")
}

// DBPath is the SQLite database location.
func DBPath() string { return filepath.Join(DataDir(), "muninn.db") }

// Load reads config.json over the defaults. A missing file is not an error.
func Load() (Config, error) {
	c := Defaults()
	b, err := os.ReadFile(filepath.Join(ConfigDir(), "config.json"))
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, nil
}

// Save writes config.json.
func Save(c Config) error {
	if err := os.MkdirAll(ConfigDir(), 0o700); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	return os.WriteFile(filepath.Join(ConfigDir(), "config.json"), append(b, '\n'), 0o600)
}
