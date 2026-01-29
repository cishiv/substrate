package note

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreScanRecursive(t *testing.T) {
	// Create temp directory structure
	tempDir := t.TempDir()

	// Create subdirectories
	projectsDir := filepath.Join(tempDir, "projects")
	archiveDir := filepath.Join(tempDir, "archive")
	if err := os.MkdirAll(projectsDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(archiveDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create test files
	files := map[string]string{
		"daily-log.md":         "# Daily Log",
		"projects/work.md":     "# Work",
		"projects/personal.md": "# Personal",
		"archive/old-note.md":  "# Old Note",
	}

	for path, content := range files {
		fullPath := filepath.Join(tempDir, path)
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	// Scan
	store := NewStore(tempDir)
	if err := store.Scan(); err != nil {
		t.Fatal(err)
	}

	// Verify all notes found
	notes := store.List()
	if len(notes) != 4 {
		t.Errorf("Expected 4 notes, got %d", len(notes))
	}

	// Verify we can get notes by RelPath
	if _, err := store.GetByRelPath("projects/work"); err != nil {
		t.Errorf("Failed to get by relpath 'projects/work': %v", err)
	}

	if _, err := store.GetByRelPath("daily-log"); err != nil {
		t.Errorf("Failed to get by relpath 'daily-log': %v", err)
	}
}

func TestStoreResolve(t *testing.T) {
	// Create temp directory structure
	tempDir := t.TempDir()

	projectsDir := filepath.Join(tempDir, "projects")
	if err := os.MkdirAll(projectsDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create files: two files named "work.md" in different directories
	files := map[string]string{
		"work.md":          "# Root Work",
		"projects/work.md": "# Projects Work",
	}

	for path, content := range files {
		fullPath := filepath.Join(tempDir, path)
		if err := os.WriteFile(fullPath, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}

	store := NewStore(tempDir)
	if err := store.Scan(); err != nil {
		t.Fatal(err)
	}

	// Resolve by exact relPath
	note1, err := store.Resolve("projects/work")
	if err != nil {
		t.Errorf("Failed to resolve 'projects/work': %v", err)
	}
	if note1.RelPath != "projects/work" {
		t.Errorf("Expected relPath 'projects/work', got '%s'", note1.RelPath)
	}

	// Resolve by flat name (should return first match)
	note2, err := store.Resolve("work")
	if err != nil {
		t.Errorf("Failed to resolve 'work': %v", err)
	}
	// Should match one of the work notes
	if note2.Name != "work" {
		t.Errorf("Expected name 'work', got '%s'", note2.Name)
	}
}

func TestStoreCreateInFolder(t *testing.T) {
	tempDir := t.TempDir()

	store := NewStore(tempDir)
	if err := store.Scan(); err != nil {
		t.Fatal(err)
	}

	// Create note in a new folder
	note, err := store.CreateInFolder("test-note", "new-folder")
	if err != nil {
		t.Fatalf("Failed to create note in folder: %v", err)
	}

	if note.RelPath != "new-folder/test-note" {
		t.Errorf("Expected relPath 'new-folder/test-note', got '%s'", note.RelPath)
	}

	// Verify file exists
	expectedPath := filepath.Join(tempDir, "new-folder", "test-note.md")
	if _, err := os.Stat(expectedPath); os.IsNotExist(err) {
		t.Error("Expected file to exist at", expectedPath)
	}

	// Create note at root level
	note2, err := store.CreateInFolder("root-note", "")
	if err != nil {
		t.Fatalf("Failed to create note at root: %v", err)
	}

	if note2.RelPath != "root-note" {
		t.Errorf("Expected relPath 'root-note', got '%s'", note2.RelPath)
	}
}

func TestStoreSkipsHiddenDirs(t *testing.T) {
	tempDir := t.TempDir()

	// Create hidden directory with a note
	hiddenDir := filepath.Join(tempDir, ".hidden")
	if err := os.MkdirAll(hiddenDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(hiddenDir, "secret.md"), []byte("# Secret"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create visible note
	if err := os.WriteFile(filepath.Join(tempDir, "visible.md"), []byte("# Visible"), 0644); err != nil {
		t.Fatal(err)
	}

	store := NewStore(tempDir)
	if err := store.Scan(); err != nil {
		t.Fatal(err)
	}

	notes := store.List()
	if len(notes) != 1 {
		t.Errorf("Expected 1 note (hidden dir skipped), got %d", len(notes))
	}

	if notes[0].Name != "visible" {
		t.Errorf("Expected 'visible' note, got '%s'", notes[0].Name)
	}
}
