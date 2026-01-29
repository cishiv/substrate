package note

import (
	"path/filepath"
	"sort"
	"strings"
)

type TreeNode struct {
	Name     string      // Display name
	Path     string      // Relative path from notes root
	IsFolder bool
	Expanded bool
	Children []*TreeNode
	Note     *Note // nil for folders
	Depth    int
}

type TreeState struct {
	Root         *TreeNode
	FlatView     []*TreeNode     // Visible nodes (recomputed on expand/collapse)
	ExpandedDirs map[string]bool // Persist expanded state
}

func BuildTree(notes []*Note) *TreeState {
	state := &TreeState{
		Root: &TreeNode{
			Name:     "",
			Path:     "",
			IsFolder: true,
			Expanded: true,
			Children: []*TreeNode{},
			Depth:    -1,
		},
		ExpandedDirs: make(map[string]bool),
	}

	// Group notes by their directory structure
	for _, note := range notes {
		parts := strings.Split(note.RelPath, string(filepath.Separator))
		state.insertNote(parts, note)
	}

	// Sort children at each level
	state.sortChildren(state.Root)

	// Build initial flat view
	state.RebuildFlatView()

	return state
}

func (t *TreeState) insertNote(parts []string, note *Note) {
	current := t.Root
	depth := 0

	// Navigate/create directory structure
	for i := 0; i < len(parts)-1; i++ {
		folderName := parts[i]
		folderPath := strings.Join(parts[:i+1], string(filepath.Separator))

		// Find or create folder node
		var folder *TreeNode
		for _, child := range current.Children {
			if child.IsFolder && child.Name == folderName {
				folder = child
				break
			}
		}

		if folder == nil {
			folder = &TreeNode{
				Name:     folderName,
				Path:     folderPath,
				IsFolder: true,
				Expanded: t.ExpandedDirs[folderPath],
				Children: []*TreeNode{},
				Depth:    depth,
			}
			current.Children = append(current.Children, folder)
		}

		current = folder
		depth++
	}

	// Add note node
	noteNode := &TreeNode{
		Name:  parts[len(parts)-1],
		Path:  note.RelPath,
		Note:  note,
		Depth: depth,
	}
	current.Children = append(current.Children, noteNode)
}

func (t *TreeState) sortChildren(node *TreeNode) {
	if node == nil {
		return
	}

	// Sort: folders first, then alphabetically
	sort.Slice(node.Children, func(i, j int) bool {
		if node.Children[i].IsFolder != node.Children[j].IsFolder {
			return node.Children[i].IsFolder
		}
		return node.Children[i].Name < node.Children[j].Name
	})

	// Recursively sort children
	for _, child := range node.Children {
		if child.IsFolder {
			t.sortChildren(child)
		}
	}
}

func (t *TreeState) RebuildFlatView() {
	t.FlatView = []*TreeNode{}
	t.buildFlatViewRecursive(t.Root)
}

func (t *TreeState) buildFlatViewRecursive(node *TreeNode) {
	if node == nil {
		return
	}

	// Don't include root node
	if node.Depth >= 0 {
		t.FlatView = append(t.FlatView, node)
	}

	// Only traverse children if expanded (or if root)
	if !node.IsFolder || node.Expanded || node.Depth < 0 {
		for _, child := range node.Children {
			t.buildFlatViewRecursive(child)
		}
	}
}

func (t *TreeState) Toggle(node *TreeNode) {
	if !node.IsFolder {
		return
	}

	node.Expanded = !node.Expanded
	t.ExpandedDirs[node.Path] = node.Expanded
	t.RebuildFlatView()
}

// CurrentFolder returns the folder path for the given node.
// If node is a folder, returns its path. If it's a note, returns its parent folder path.
func CurrentFolder(node *TreeNode) string {
	if node == nil {
		return ""
	}
	if node.IsFolder {
		return node.Path
	}
	// Get parent folder from note's path
	return filepath.Dir(node.Path)
}

// RebuildFilteredView rebuilds the flat view with only nodes matching the query.
// A note matches if its name contains the query (case-insensitive).
// A folder is included if any descendant matches.
func (t *TreeState) RebuildFilteredView(query string) {
	if query == "" {
		t.RebuildFlatView()
		return
	}

	query = strings.ToLower(query)

	// First pass: mark nodes that match or have matching descendants
	matching := make(map[*TreeNode]bool)
	t.markMatchingNodes(t.Root, query, matching)

	// Second pass: build flat view with only matching nodes
	t.FlatView = []*TreeNode{}
	t.buildFilteredFlatViewRecursive(t.Root, matching)
}

// markMatchingNodes recursively marks nodes that match the query or have matching descendants.
// Returns true if this node or any descendant matches.
func (t *TreeState) markMatchingNodes(node *TreeNode, query string, matching map[*TreeNode]bool) bool {
	if node == nil {
		return false
	}

	// Check if this node's name matches
	nameMatches := strings.Contains(strings.ToLower(node.Name), query)

	// Check if any children match
	anyChildMatches := false
	for _, child := range node.Children {
		if t.markMatchingNodes(child, query, matching) {
			anyChildMatches = true
		}
	}

	// Mark this node if it matches or has matching descendants
	if nameMatches || anyChildMatches {
		matching[node] = true
		return true
	}

	return false
}

// buildFilteredFlatViewRecursive builds the flat view including only matching nodes.
func (t *TreeState) buildFilteredFlatViewRecursive(node *TreeNode, matching map[*TreeNode]bool) {
	if node == nil {
		return
	}

	// Only include nodes that are in the matching set
	if node.Depth >= 0 && matching[node] {
		t.FlatView = append(t.FlatView, node)
	}

	// Traverse children if this is root, or if folder is expanded and has matching descendants
	if node.Depth < 0 || (node.IsFolder && node.Expanded) {
		for _, child := range node.Children {
			if matching[child] {
				t.buildFilteredFlatViewRecursive(child, matching)
			}
		}
	}
}
