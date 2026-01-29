package parser

import (
	"regexp"
	"strings"
)

var (
	// Matches [[target]] or [[target|display]]
	wikiLinkRegex = regexp.MustCompile(`\[\[([^\]|]+)(?:\|([^\]]+))?\]\]`)

	// Matches partial [[ at end of string for autocomplete detection
	partialLinkRegex = regexp.MustCompile(`\[\[([^\]\[]*)$`)
)

type WikiLink struct {
	Target  string // The actual link target
	Display string // Display text (if provided)
	Start   int    // Start position in text
	End     int    // End position in text
}

func ParseWikiLinks(content string) []WikiLink {
	matches := wikiLinkRegex.FindAllStringSubmatchIndex(content, -1)
	links := make([]WikiLink, 0, len(matches))

	for _, match := range matches {
		target := content[match[2]:match[3]]
		var display string
		if match[4] != -1 {
			display = content[match[4]:match[5]]
		}

		links = append(links, WikiLink{
			Target:  strings.TrimSpace(target),
			Display: strings.TrimSpace(display),
			Start:   match[0],
			End:     match[1],
		})
	}

	return links
}

type PartialLink struct {
	Prefix string // What user has typed after [[
	Start  int    // Start position of [[
}

// DetectPartialLinkAtEnd checks if there's a partial wiki-link at the end of content
func DetectPartialLinkAtEnd(content string) *PartialLink {
	match := partialLinkRegex.FindStringSubmatchIndex(content)
	if match == nil {
		return nil
	}

	return &PartialLink{
		Prefix: content[match[2]:match[3]],
		Start:  match[0],
	}
}

func FilterNotes(names []string, prefix string) []string {
	prefix = strings.ToLower(prefix)
	var matches []string

	for _, name := range names {
		if strings.Contains(strings.ToLower(name), prefix) {
			matches = append(matches, name)
		}
	}

	return matches
}

func CompleteLink(content string, partialStart int, noteName string) string {
	before := content[:partialStart]
	return before + "[[" + noteName + "]]"
}

// FindLinkAtPosition finds a wiki-link that contains the given position
func FindLinkAtPosition(content string, line int, col int) *WikiLink {
	// Calculate byte position from line and column
	lines := strings.Split(content, "\n")
	if line >= len(lines) {
		return nil
	}

	bytePos := 0
	for i := 0; i < line; i++ {
		bytePos += len(lines[i]) + 1 // +1 for newline
	}
	bytePos += col

	links := ParseWikiLinks(content)
	for _, link := range links {
		if bytePos >= link.Start && bytePos <= link.End {
			return &link
		}
	}

	return nil
}
