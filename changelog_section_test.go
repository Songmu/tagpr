package tagpr

import (
	"errors"
	"strings"
	"testing"
)

func TestSplitLatestSection(t *testing.T) {
	const latest = "## [v0.2.0](link) - 2026-01-02\n\n" + notesBegin + "\n## Upgrade notes\n" + notesEnd + "\n\n- b\n\n"
	const older = "## [v0.1.0](link) - 2026-01-01\n\n- a\n"
	const unclosed = "## [v0.2.0](link)\n" + notesBegin + "\nnotes\n\n"
	for name, tt := range map[string]struct{ md, before, section, after string }{
		"empty":                 {},
		"no section":            {"# Changelog\n", "# Changelog\n", "", ""},
		"one section":           {"# Changelog\n\n" + older, "# Changelog\n\n", older, ""},
		"heading in the notes":  {"# Changelog\n\n" + latest + older, "# Changelog\n\n", latest, older},
		"notes are not closed":  {unclosed + older, "", unclosed, older},
		"missing final newline": {"## v1", "", "## v1", ""},
	} {
		t.Run(name, func(t *testing.T) {
			before, section, after := splitLatestSection(tt.md)
			if before != tt.before || section != tt.section || after != tt.after {
				t.Errorf("splitLatestSection() = %q, %q, %q", before, section, after)
			}
		})
	}
}

func TestNotes(t *testing.T) {
	const b, e = notesBegin + "\n", notesEnd + "\n"
	for name, tt := range map[string]struct {
		section, want string
		invalid       bool
	}{
		"none":           {section: "## v1\n\n- a\n"},
		"empty":          {section: "## v1\n" + b + "\n" + e},
		"notes":          {section: "## v1\n\n" + b + "### Upgrade\n\n- x\n" + e + "- a\n", want: "### Upgrade\n\n- x"},
		"CRLF":           {section: "## v1\r\n" + notesBegin + "\r\nx\r\n" + notesEnd + "\r\n", want: "x"},
		"after the list": {section: "## v1\n\n- a\n\n" + b + "x\n" + e, want: "x"},
		"not closed":     {section: "## v1\n" + b + "x\n", invalid: true},
		"not opened":     {section: "## v1\nx\n" + e, invalid: true},
		"reversed":       {section: "## v1\n" + e + "x\n" + b, invalid: true},
		"twice":          {section: "## v1\n" + b + "x\n" + e + b + "y\n" + e, invalid: true},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := sectionNotes(tt.section)
			if got != tt.want || errors.Is(err, errInvalidNotes) != tt.invalid {
				t.Errorf("sectionNotes() = %q, %v", got, err)
			}
		})
	}
}

func TestWithNotes(t *testing.T) {
	const section = "## v1\n\n- a\n"
	if got := withNotes(section, ""); got != section {
		t.Errorf("without notes = %q", got)
	}
	want := "## v1\n\n" + notesBegin + "\nx\n" + notesEnd + "\n\n- a\n"
	got := withNotes(section, "x")
	if got != want {
		t.Errorf("withNotes() = %q, want %q", got, want)
	}
	if notes, err := sectionNotes(got); notes != "x" || err != nil {
		t.Errorf("round trip = %q, %v", notes, err)
	}
	if rest := withoutNotes(got); strings.Join(strings.Fields(rest), " ") != "## v1 - a" {
		t.Errorf("withoutNotes() = %q", rest)
	}
	if got := withNotes("## v1\n", "x"); got != "## v1\n\n"+notesBegin+"\nx\n"+notesEnd+"\n" {
		t.Errorf("empty section = %q", got)
	}
}
