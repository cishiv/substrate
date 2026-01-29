package note

import (
	"path/filepath"
	"strings"
	"time"
)

type Note struct {
	Name     string    // Base filename without .md extension (for backward compat wiki-links)
	RelPath  string    // Relative path without .md (e.g., "projects/work")
	Path     string    // Full path to file
	Content  string    // Markdown content (lazy-loaded)
	ModTime  time.Time // Last modification time
	loaded   bool
}

func (n *Note) Title() string {
	return n.Name
}

func (n *Note) Description() string {
	if !n.loaded || n.Content == "" {
		return ""
	}
	// Return first line or first 80 chars as description
	lines := strings.Split(n.Content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Skip empty lines and headers
		if line != "" && !strings.HasPrefix(line, "#") {
			if len(line) > 80 {
				return line[:77] + "..."
			}
			return line
		}
	}
	return ""
}

func (n *Note) FilterValue() string {
	return n.Name
}

func NewNote(fullPath, notesDir string, modTime time.Time) *Note {
	relPath, _ := filepath.Rel(notesDir, fullPath)
	relPath = strings.TrimSuffix(relPath, ".md")
	name := filepath.Base(relPath)
	return &Note{
		Name:    name,
		RelPath: relPath,
		Path:    fullPath,
		ModTime: modTime,
	}
}
