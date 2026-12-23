package tui

import (
	"slices"
	"sort"
	"strings"

	"github.com/veridit/hug/huginn/internal/task"
)

// Tags on rows (txjkrm checks 3 and 6; 911j70, Jørgen 2026-11-20 08:26Z):
// a dim prefix of the TITLE cell, "design · Design: imported data pass",
// so they say at a glance what a task is about and take no column width
// of their own. At most tagMax columns (titleCell).

// tagWord is how a tag is written wherever the TUI shows it (vszsg6): #tag.
// The CLI's input stays as it is (--tag tui).
func tagWord(tag string) string { return "#" + tag }

// tagWords is tags written by tagWord, space apart.
func tagWords(tags []string) string {
	words := make([]string, len(tags))
	for i, tg := range tags {
		words[i] = tagWord(tg)
	}
	return strings.Join(words, " ")
}

// orderTags is tags in the order a row or heading shows them: the ones
// hug.toml lists, in the list's order (the board's order of areas), then
// the others as given. It sorts in place and returns tags.
func (m model) orderTags(tags []string) []string {
	sort.SliceStable(tags, func(i, j int) bool {
		a, okA := m.tagOrder[tags[i]]
		b, okB := m.tagOrder[tags[j]]
		if okA != okB {
			return okA
		}
		return okA && a < b
	})
	return tags
}

// tagText is t's tags as its row shows them, written #tag, but under, the
// tags of the heading the row is drawn under (0r39a5, vszsg6): the heading
// names them, so the row does not. "" with none.
func (m model) tagText(t task.Task, under []string) string {
	if len(t.Labels) == 0 {
		return ""
	}
	tags := make([]string, 0, len(t.Labels))
	for _, tg := range t.Labels {
		if tg = oneLine(tg); tg != "" && !slices.Contains(under, tg) {
			tags = append(tags, tg)
		}
	}
	return tagWords(m.orderTags(tags))
}
