package note

import (
	"testing"
	"time"
)

func TestBuildTree(t *testing.T) {
	notes := []*Note{
		{Name: "work", RelPath: "projects/work", ModTime: time.Now()},
		{Name: "personal", RelPath: "projects/personal", ModTime: time.Now()},
		{Name: "old-note", RelPath: "archive/old-note", ModTime: time.Now()},
		{Name: "daily-log", RelPath: "daily-log", ModTime: time.Now()},
	}

	tree := BuildTree(notes)

	// Folders start collapsed, so flat view has: archive, projects, daily-log
	if len(tree.FlatView) != 3 {
		t.Errorf("Expected 3 items in flat view (2 collapsed folders + 1 root note), got %d", len(tree.FlatView))
	}

	// Check first item is a folder (sorted alphabetically, folders first)
	if !tree.FlatView[0].IsFolder || tree.FlatView[0].Name != "archive" {
		t.Errorf("Expected first item to be 'archive' folder, got %s (isFolder: %v)", tree.FlatView[0].Name, tree.FlatView[0].IsFolder)
	}

	// Check second item is projects folder (folders first, alphabetically)
	if !tree.FlatView[1].IsFolder || tree.FlatView[1].Name != "projects" {
		t.Errorf("Expected second item to be 'projects' folder, got %s (isFolder: %v)", tree.FlatView[1].Name, tree.FlatView[1].IsFolder)
	}

	// Check third item is daily-log note (root level notes come after folders)
	if tree.FlatView[2].IsFolder || tree.FlatView[2].Name != "daily-log" {
		t.Errorf("Expected third item to be 'daily-log' note, got %s (isFolder: %v)", tree.FlatView[2].Name, tree.FlatView[2].IsFolder)
	}
}

func TestTreeToggle(t *testing.T) {
	notes := []*Note{
		{Name: "work", RelPath: "projects/work", ModTime: time.Now()},
		{Name: "daily-log", RelPath: "daily-log", ModTime: time.Now()},
	}

	tree := BuildTree(notes)

	// Initially projects folder is collapsed (not in ExpandedDirs)
	initialCount := len(tree.FlatView)

	// Find projects folder
	var projectsFolder *TreeNode
	for _, node := range tree.FlatView {
		if node.IsFolder && node.Name == "projects" {
			projectsFolder = node
			break
		}
	}

	if projectsFolder == nil {
		t.Fatal("Expected to find 'projects' folder")
	}

	// Toggle to expand
	tree.Toggle(projectsFolder)
	if !projectsFolder.Expanded {
		t.Error("Expected projects folder to be expanded after toggle")
	}

	// Should have more items now (the note inside projects)
	if len(tree.FlatView) <= initialCount {
		t.Errorf("Expected more items after expanding folder, got %d (was %d)", len(tree.FlatView), initialCount)
	}

	// Toggle again to collapse
	tree.Toggle(projectsFolder)
	if projectsFolder.Expanded {
		t.Error("Expected projects folder to be collapsed after second toggle")
	}
}

func TestCurrentFolder(t *testing.T) {
	folderNode := &TreeNode{
		Name:     "projects",
		Path:     "projects",
		IsFolder: true,
	}

	noteNode := &TreeNode{
		Name: "work",
		Path: "projects/work",
		Note: &Note{RelPath: "projects/work"},
	}

	rootNote := &TreeNode{
		Name: "daily-log",
		Path: "daily-log",
		Note: &Note{RelPath: "daily-log"},
	}

	if got := CurrentFolder(folderNode); got != "projects" {
		t.Errorf("Expected 'projects', got '%s'", got)
	}

	if got := CurrentFolder(noteNode); got != "projects" {
		t.Errorf("Expected 'projects', got '%s'", got)
	}

	if got := CurrentFolder(rootNote); got != "." {
		t.Errorf("Expected '.', got '%s'", got)
	}

	if got := CurrentFolder(nil); got != "" {
		t.Errorf("Expected '', got '%s'", got)
	}
}
