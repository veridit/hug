# third_party/reflow

A copy of [muesli/reflow](https://github.com/muesli/reflow) **v0.3.0** (tag
`v0.3.0`), MIT: `LICENSE` here is upstream's, unchanged. go.mod has
`replace github.com/muesli/reflow => ./third_party/reflow`, so glamour's
word wrap uses this copy (zybbxp). Upstream's README and `reflow.png` are not
carried.

## Why

`wordwrap.WordWrap.Write`, on a breakpoint rune (`-`), wrote it to the line
without adding it to `lineLen`. Each hyphen let a line run one column over
the limit. glamour wraps a second time at the true width
(`ansi/blockelement.go:36` in glamour v0.10.0 and v1.0.0), and that second
wrap broke the overlong line before its last word, leaving one-word lines:
`Run` and `the` on kkj0mn's Purpose at 100 columns. glamour v1.0.1 still
calls reflow the same way, so no glamour bump fixes it.

## What differs from v0.3.0

One line in `wordwrap/wordwrap.go`, after the breakpoint write:
`w.lineLen++`, with a comment. Plus `wordwrap/hyphen_test.go`, hug's, which
fails without the line. Nothing else: `go.sum` and the other packages are
upstream's.

## Limit

A `replace` is ignored when hug is built as a dependency and refused by
`go install module@version`. hug is installed from a clone
(`go install ./cmd/hug`, README.md) and from release binaries, where it holds.
The TUI's reinstall fix line (`reinstallFix`, huginn/internal/tui/reload.go) is
therefore a clone and `go install ./cmd/hug`, never `go install ...@latest`;
`TestReinstallFixRunsWithAReplace` keeps it so while go.mod has a replace.
Drop this copy when a reflow or glamour release counts the hyphen.

The hyphen test is not in `go test ./...` of hug (separate module); CI runs it
in the test job of shard 1 on each OS.
