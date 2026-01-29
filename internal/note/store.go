package note

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type Store struct {
	dir            string
	notes          map[string]*Note // By flat name (first match for backward compat)
	notesByRelPath map[string]*Note // By relative path (unique)
}

func NewStore(dir string) *Store {
	return &Store{
		dir:            dir,
		notes:          make(map[string]*Note),
		notesByRelPath: make(map[string]*Note),
	}
}

func (s *Store) Scan() error {
	s.notes = make(map[string]*Note)
	s.notesByRelPath = make(map[string]*Note)

	err := filepath.WalkDir(s.dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil // Skip directories we can't read
		}

		// Skip hidden directories
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}

		if d.IsDir() {
			return nil
		}

		if !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return nil
		}

		note := NewNote(path, s.dir, info.ModTime())
		s.notesByRelPath[note.RelPath] = note

		// Only add to flat name map if not already present (first match wins)
		if _, exists := s.notes[note.Name]; !exists {
			s.notes[note.Name] = note
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("failed to scan notes directory: %w", err)
	}

	return nil
}

func (s *Store) List() []*Note {
	notes := make([]*Note, 0, len(s.notesByRelPath))
	for _, note := range s.notesByRelPath {
		notes = append(notes, note)
	}

	// Sort by modification time, newest first
	sort.Slice(notes, func(i, j int) bool {
		return notes[i].ModTime.After(notes[j].ModTime)
	})

	return notes
}

func (s *Store) GetByRelPath(relPath string) (*Note, error) {
	note, exists := s.notesByRelPath[relPath]
	if !exists {
		return nil, fmt.Errorf("note not found: %s", relPath)
	}

	if !note.loaded {
		content, err := os.ReadFile(note.Path)
		if err != nil {
			return nil, fmt.Errorf("failed to read note: %w", err)
		}
		note.Content = string(content)
		note.loaded = true
	}

	return note, nil
}

// Resolve looks up a note by target string.
// First tries exact relPath match, then falls back to flat name match (backward compat).
func (s *Store) Resolve(target string) (*Note, error) {
	// Try exact relPath match first
	if note, exists := s.notesByRelPath[target]; exists {
		if !note.loaded {
			content, err := os.ReadFile(note.Path)
			if err != nil {
				return nil, fmt.Errorf("failed to read note: %w", err)
			}
			note.Content = string(content)
			note.loaded = true
		}
		return note, nil
	}

	// Fall back to flat name match
	return s.Get(target)
}

func (s *Store) Get(name string) (*Note, error) {
	note, exists := s.notes[name]
	if !exists {
		return nil, fmt.Errorf("note not found: %s", name)
	}

	if !note.loaded {
		content, err := os.ReadFile(note.Path)
		if err != nil {
			return nil, fmt.Errorf("failed to read note: %w", err)
		}
		note.Content = string(content)
		note.loaded = true
	}

	return note, nil
}

func (s *Store) Save(note *Note) error {
	if err := os.WriteFile(note.Path, []byte(note.Content), 0644); err != nil {
		return fmt.Errorf("failed to save note: %w", err)
	}

	info, err := os.Stat(note.Path)
	if err == nil {
		note.ModTime = info.ModTime()
	}

	return nil
}

func (s *Store) Create(name string) (*Note, error) {
	return s.CreateInFolder(name, "")
}

func (s *Store) CreateInFolder(name, folder string) (*Note, error) {
	// Sanitize name
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("note name cannot be empty")
	}

	// Build the relative path
	var relPath string
	if folder == "" {
		relPath = name
	} else {
		relPath = filepath.Join(folder, name)
	}

	// Check if already exists
	if _, exists := s.notesByRelPath[relPath]; exists {
		return s.GetByRelPath(relPath)
	}

	path := filepath.Join(s.dir, relPath+".md")

	// Ensure parent directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	// Create empty file
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		return nil, fmt.Errorf("failed to create note: %w", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}

	note := NewNote(path, s.dir, info.ModTime())
	note.Content = ""
	note.loaded = true
	s.notesByRelPath[relPath] = note

	// Only add to flat name map if not already present
	if _, exists := s.notes[note.Name]; !exists {
		s.notes[note.Name] = note
	}

	return note, nil
}

func (s *Store) Names() []string {
	names := make([]string, 0, len(s.notes))
	for name := range s.notes {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (s *Store) Dir() string {
	return s.dir
}

// Delete removes a note from the filesystem and store
func (s *Store) Delete(note *Note) error {
	if err := os.Remove(note.Path); err != nil {
		return fmt.Errorf("failed to delete note: %w", err)
	}

	// Remove from maps
	delete(s.notesByRelPath, note.RelPath)
	if existing, ok := s.notes[note.Name]; ok && existing.Path == note.Path {
		delete(s.notes, note.Name)
	}

	return nil
}
