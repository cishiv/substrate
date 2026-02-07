package agent

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"notes-mvp/internal/llm"
	"notes-mvp/internal/note"
)

// Tool name constants
const (
	ToolListNotes   = "list_notes"
	ToolReadNote    = "read_note"
	ToolSearchNotes = "search_notes"
	ToolDeleteNote  = "delete_note"
)

// Validation constants
const (
	MaxSearchQueryLength = 1000
)

// ToolResult contains the result of executing a tool
type ToolResult struct {
	Output         string
	RequireConfirm bool
	ConfirmAction  string
	ConfirmArgs    map[string]any
}

// ToolRegistry manages available tools
type ToolRegistry struct {
	store *note.Store
}

// NewToolRegistry creates a new tool registry
func NewToolRegistry(store *note.Store) *ToolRegistry {
	return &ToolRegistry{store: store}
}

// Definitions returns the tool definitions for the LLM
func (r *ToolRegistry) Definitions() []llm.Tool {
	return []llm.Tool{
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        ToolListNotes,
				Description: "List all notes in the notes directory. Returns note names and paths.",
				Parameters: map[string]any{
					"type":       "object",
					"properties": map[string]any{},
					"required":   []string{},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        ToolReadNote,
				Description: "Read the content of a specific note. Use the note name or relative path.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name": map[string]any{
							"type":        "string",
							"description": "The name or relative path of the note to read",
						},
					},
					"required": []string{"name"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        ToolSearchNotes,
				Description: "Search for notes containing specific text. Returns matching notes with snippets.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"query": map[string]any{
							"type":        "string",
							"description": "The search query to find in note contents",
						},
					},
					"required": []string{"query"},
				},
			},
		},
		{
			Type: "function",
			Function: llm.ToolFunction{
				Name:        ToolDeleteNote,
				Description: "Request to delete a note. This requires user confirmation before execution.",
				Parameters: map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name": map[string]any{
							"type":        "string",
							"description": "The name or relative path of the note to delete",
						},
						"reason": map[string]any{
							"type":        "string",
							"description": "The reason for deleting this note",
						},
					},
					"required": []string{"name", "reason"},
				},
			},
		},
	}
}

// Execute executes a tool and returns the result
func (r *ToolRegistry) Execute(name, argsJSON string) (*ToolResult, error) {
	var args map[string]any
	if argsJSON != "" {
		if err := json.Unmarshal([]byte(argsJSON), &args); err != nil {
			return nil, fmt.Errorf("invalid arguments: %w", err)
		}
	}

	switch name {
	case ToolListNotes:
		return r.listNotes()
	case ToolReadNote:
		noteName, ok := args["name"].(string)
		if !ok {
			return nil, fmt.Errorf("tool %s: 'name' argument must be a string", name)
		}
		return r.readNote(noteName)
	case ToolSearchNotes:
		query, ok := args["query"].(string)
		if !ok {
			return nil, fmt.Errorf("tool %s: 'query' argument must be a string", name)
		}
		return r.searchNotes(query)
	case ToolDeleteNote:
		noteName, ok := args["name"].(string)
		if !ok {
			return nil, fmt.Errorf("tool %s: 'name' argument must be a string", name)
		}
		reason, ok := args["reason"].(string)
		if !ok {
			return nil, fmt.Errorf("tool %s: 'reason' argument must be a string", name)
		}
		return r.deleteNote(noteName, reason)
	default:
		return nil, fmt.Errorf("unknown tool: %s", name)
	}
}

// ExecuteConfirmed executes a confirmed action (like delete)
func (r *ToolRegistry) ExecuteConfirmed(action string, args map[string]any) (*ToolResult, error) {
	switch action {
	case ToolDeleteNote:
		noteName, ok := args["name"].(string)
		if !ok {
			return nil, fmt.Errorf("confirmed action %s: 'name' argument must be a string", action)
		}
		return r.executeDelete(noteName)
	default:
		return nil, fmt.Errorf("unknown confirmed action: %s", action)
	}
}

func (r *ToolRegistry) listNotes() (*ToolResult, error) {
	notes := r.store.List()
	if len(notes) == 0 {
		return &ToolResult{Output: "No notes found."}, nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d notes:\n\n", len(notes)))
	for _, n := range notes {
		sb.WriteString(fmt.Sprintf("- %s\n", n.RelPath))
	}
	return &ToolResult{Output: sb.String()}, nil
}

func (r *ToolRegistry) readNote(name string) (*ToolResult, error) {
	if name == "" {
		return &ToolResult{Output: "Error: note name is required"}, nil
	}

	// Validate input - prevent path traversal attacks
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return &ToolResult{Output: "Error: invalid note name - path traversal not allowed"}, nil
	}
	// Clean the path to normalize separators
	name = filepath.Clean(name)

	n, err := r.store.Resolve(name)
	if err != nil {
		return &ToolResult{Output: fmt.Sprintf("Note not found: %s", name)}, nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", n.RelPath))
	sb.WriteString(n.Content)
	return &ToolResult{Output: sb.String()}, nil
}

func (r *ToolRegistry) searchNotes(query string) (*ToolResult, error) {
	if query == "" {
		return &ToolResult{Output: "Error: search query is required"}, nil
	}

	// Validate query length to prevent resource exhaustion
	if len(query) > MaxSearchQueryLength {
		return &ToolResult{Output: fmt.Sprintf("Error: search query too long (max %d characters)", MaxSearchQueryLength)}, nil
	}

	notes := r.store.List()
	queryLower := strings.ToLower(query)

	type match struct {
		relPath string
		snippet string
	}
	var matches []match

	for _, n := range notes {
		// Load the note content via Resolve
		loaded, err := r.store.Resolve(n.RelPath)
		if err != nil {
			continue
		}

		content := strings.ToLower(loaded.Content)
		if idx := strings.Index(content, queryLower); idx >= 0 {
			// Extract snippet around match
			start := idx - 50
			if start < 0 {
				start = 0
			}
			end := idx + len(query) + 50
			if end > len(loaded.Content) {
				end = len(loaded.Content)
			}

			snippet := loaded.Content[start:end]
			if start > 0 {
				snippet = "..." + snippet
			}
			if end < len(loaded.Content) {
				snippet = snippet + "..."
			}

			matches = append(matches, match{relPath: loaded.RelPath, snippet: snippet})
		}
	}

	if len(matches) == 0 {
		return &ToolResult{Output: fmt.Sprintf("No notes found containing '%s'", query)}, nil
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Found %d notes containing '%s':\n\n", len(matches), query))
	for _, m := range matches {
		sb.WriteString(fmt.Sprintf("## %s\n", m.relPath))
		sb.WriteString(fmt.Sprintf("```\n%s\n```\n\n", m.snippet))
	}
	return &ToolResult{Output: sb.String()}, nil
}

func (r *ToolRegistry) deleteNote(name, reason string) (*ToolResult, error) {
	if name == "" {
		return &ToolResult{Output: "Error: note name is required"}, nil
	}

	// Validate input - prevent path traversal attacks
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return &ToolResult{Output: "Error: invalid note name - path traversal not allowed"}, nil
	}
	// Clean the path to normalize separators
	name = filepath.Clean(name)

	if reason == "" {
		return &ToolResult{Output: "Error: deletion reason is required"}, nil
	}

	n, err := r.store.Resolve(name)
	if err != nil {
		return &ToolResult{Output: fmt.Sprintf("Note not found: %s", name)}, nil
	}

	// Return confirmation request instead of deleting
	return &ToolResult{
		Output:         fmt.Sprintf("Requesting to delete note '%s'.\nReason: %s\n\nAwaiting user confirmation...", n.RelPath, reason),
		RequireConfirm: true,
		ConfirmAction:  ToolDeleteNote,
		ConfirmArgs: map[string]any{
			"name":   n.RelPath,
			"reason": reason,
		},
	}, nil
}

func (r *ToolRegistry) executeDelete(name string) (*ToolResult, error) {
	// Validate input even in confirmed execution
	if strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return &ToolResult{Output: "Error: invalid note name - path traversal not allowed"}, nil
	}
	name = filepath.Clean(name)

	n, err := r.store.Resolve(name)
	if err != nil {
		return &ToolResult{Output: fmt.Sprintf("Note not found: %s", name)}, nil
	}

	if err := r.store.Delete(n); err != nil {
		return &ToolResult{Output: fmt.Sprintf("Error deleting note: %v", err)}, nil
	}

	return &ToolResult{Output: fmt.Sprintf("Successfully deleted note: %s", n.RelPath)}, nil
}
