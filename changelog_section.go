package tagpr

import (
	"errors"
	"strings"
)

// Markers that delimit the notes maintainers write in a changelog section.
const (
	notesBegin = "<!-- tagpr:notes -->"
	notesEnd   = "<!-- /tagpr:notes -->"
)

// errInvalidNotes is returned when the notes markers of a section are not one well-formed pair.
var errInvalidNotes = errors.New("the notes must be enclosed in one pair of " + notesBegin + " and " + notesEnd + " lines")

// splitLatestSection splits a changelog around its topmost version section, which includes its
// heading. The section is empty if the changelog has none.
func splitLatestSection(md string) (before, section, after string) {
	start, end := -1, len(md)
	inNotes := false
	pos := 0
	for line := range strings.Lines(md) {
		switch strings.TrimSpace(line) {
		case notesBegin:
			// Without its end marker, the notes would swallow the sections that follow
			inNotes = strings.Contains(md[pos:], notesEnd)
		case notesEnd:
			inNotes = false
		}
		if !inNotes && strings.HasPrefix(line, "## ") {
			if start >= 0 {
				end = pos
				break
			}
			start = pos
		}
		pos += len(line)
	}
	if start < 0 {
		return md, "", ""
	}
	return md[:start], md[start:end], md[end:]
}

// sectionHeading returns the heading line of a section.
func sectionHeading(section string) string {
	heading, _, _ := strings.Cut(section, "\n")
	return strings.TrimSpace(heading)
}

// sectionNotes returns the notes written between the markers of a section, or an empty string if it has none.
func sectionNotes(section string) (string, error) {
	var notes strings.Builder
	begins, ends := 0, 0
	for line := range strings.Lines(section) {
		switch strings.TrimSpace(line) {
		case notesBegin:
			begins++
			continue
		case notesEnd:
			ends++
			if ends > begins {
				return "", errInvalidNotes
			}
			continue
		}
		if begins > ends {
			notes.WriteString(line)
		}
	}
	if begins != ends || begins > 1 {
		return "", errInvalidNotes
	}
	return strings.TrimSpace(notes.String()), nil
}

// withoutNotes returns a section without its notes and their markers.
func withoutNotes(section string) string {
	var rest strings.Builder
	inNotes := false
	for line := range strings.Lines(section) {
		switch strings.TrimSpace(line) {
		case notesBegin:
			inNotes = true
		case notesEnd:
			inNotes = false
		default:
			if !inNotes {
				rest.WriteString(line)
			}
		}
	}
	return rest.String()
}

// withNotes puts notes, enclosed in the markers, below the heading of a generated section.
func withNotes(section, notes string) string {
	if notes == "" {
		return section
	}
	heading, body, _ := strings.Cut(section, "\n")
	section = heading + "\n\n" + notesBegin + "\n" + notes + "\n" + notesEnd + "\n"
	if body = strings.TrimSpace(body); body != "" {
		section += "\n" + body + "\n"
	}
	return section
}
