package task

import (
	"os"
	"strings"
	"testing"
)

// 4gzfyc check 3: a section that equals a text hug shipped before is older; a
// section equal to today's, or one the project edited, is not.
func TestOlderSectionIsAShippedText(t *testing.T) {
	b, err := os.ReadFile("testdata/section_v0.7.100.md")
	if err != nil {
		t.Fatal(err)
	}
	old := strings.TrimSpace(string(b))
	if !OlderSection(old) {
		t.Fatal("the section of v0.7.100 is not known as older")
	}
	if !OlderSection(strings.ReplaceAll(old, "\n", " \r\n") + "\r\n\r\n") {
		t.Error("line endings and trailing space make an older section unknown")
	}
	if OlderSection(old + "\nOur own rule: run hug task next first.") {
		t.Error("a section the project edited is called older")
	}
	if OlderSection("## Tasks: hug\nSomething of our own.") {
		t.Error("an unknown section is called older")
	}
	if len(ShippedSectionHashes) == 0 {
		t.Fatal("no shipped section hashes")
	}
	today := ShippedSectionHashes[len(ShippedSectionHashes)-1]
	if today == SectionHash(old) {
		t.Fatal("today's text is the old one")
	}
}

func TestSectionOfFindsTheSectionInAFile(t *testing.T) {
	text := "# Project\n\nintro\n\n## Tasks: hug\nline one\nline two\n\n## Other\nx\n"
	got, ok := SectionOf(text)
	if !ok || got != "## Tasks: hug\nline one\nline two" {
		t.Fatalf("got %q %v", got, ok)
	}
	if _, ok := SectionOf("# Project\nno tasks here\n"); ok {
		t.Fatal("a section where there is none")
	}
}
