package screen

import (
	"fmt"
	"strings"

	"notes-mvp/internal/messages"
	"notes-mvp/internal/note"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type TreeListModel struct {
	store       *note.Store
	tree        *note.TreeState
	cursor      int // Index in FlatView
	creating    bool
	nameInput   textinput.Model
	createInDir string // Target folder for new note
	searching   bool
	searchInput textinput.Model
	searchQuery string // Keep query active after exiting input mode
	width       int
	height      int
	err         error
}

func NewTreeListModel(store *note.Store) TreeListModel {
	tree := note.BuildTree(store.List())

	ti := textinput.New()
	ti.Placeholder = "Note name"
	ti.CharLimit = 100
	ti.Width = 40

	si := textinput.New()
	si.Placeholder = "Search..."
	si.CharLimit = 100
	si.Width = 40

	return TreeListModel{
		store:       store,
		tree:        tree,
		nameInput:   ti,
		searchInput: si,
	}
}

func (m TreeListModel) Init() tea.Cmd {
	return nil
}

func (m TreeListModel) Update(msg tea.Msg) (TreeListModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case messages.StartCreatingMsg:
		m.createInDir = ""
		m.creating = true
		m.nameInput.Reset()
		m.nameInput.Focus()
		return m, textinput.Blink

	case messages.RefreshListMsg:
		_ = m.store.Scan()
		m.tree = note.BuildTree(m.store.List())
		// Keep cursor in bounds
		if m.cursor >= len(m.tree.FlatView) {
			m.cursor = max(0, len(m.tree.FlatView)-1)
		}

	case tea.KeyMsg:
		if m.creating {
			return m.handleCreatingInput(msg)
		}
		if m.searching {
			return m.handleSearchInput(msg)
		}

		switch {
		case key.Matches(msg, ui.Keys.Down):
			if m.cursor < len(m.tree.FlatView)-1 {
				m.cursor++
			}

		case key.Matches(msg, ui.Keys.Up):
			if m.cursor > 0 {
				m.cursor--
			}

		case key.Matches(msg, ui.Keys.Enter):
			if len(m.tree.FlatView) == 0 {
				return m, nil
			}

			node := m.tree.FlatView[m.cursor]
			if node.IsFolder {
				// Toggle expand/collapse
				m.tree.Toggle(node)
				// Keep cursor in bounds after toggle
				if m.cursor >= len(m.tree.FlatView) {
					m.cursor = max(0, len(m.tree.FlatView)-1)
				}
			} else {
				// Open note in editor
				loadedNote, err := m.store.GetByRelPath(node.Note.RelPath)
				if err != nil {
					m.err = err
					return m, nil
				}
				return m, func() tea.Msg {
					return messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: loadedNote}
				}
			}

		case key.Matches(msg, ui.Keys.New):
			// Determine target folder based on current selection
			if len(m.tree.FlatView) > 0 {
				node := m.tree.FlatView[m.cursor]
				m.createInDir = note.CurrentFolder(node)
			} else {
				m.createInDir = ""
			}
			m.creating = true
			m.nameInput.Reset()
			m.nameInput.Focus()
			return m, textinput.Blink

		case key.Matches(msg, ui.Keys.Search):
			m.searching = true
			m.searchInput.SetValue(m.searchQuery) // Preserve existing query
			m.searchInput.Focus()
			return m, textinput.Blink

		case key.Matches(msg, ui.Keys.Back):
			// Clear active filter when pressing Esc
			if m.searchQuery != "" {
				m.searchQuery = ""
				m.searchInput.Reset()
				m.tree.RebuildFlatView()
				m.cursor = 0
			}
			return m, nil
		}
	}

	return m, nil
}

func (m TreeListModel) handleCreatingInput(msg tea.KeyMsg) (TreeListModel, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		name := strings.TrimSpace(m.nameInput.Value())
		if name != "" {
			newNote, err := m.store.CreateInFolder(name, m.createInDir)
			if err != nil {
				m.err = err
				m.creating = false
				return m, nil
			}
			m.creating = false
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: newNote}
			}
		}
		m.creating = false

	case tea.KeyEsc:
		m.creating = false
		return m, nil
	}

	var cmd tea.Cmd
	m.nameInput, cmd = m.nameInput.Update(msg)
	return m, cmd
}

func (m TreeListModel) handleSearchInput(msg tea.KeyMsg) (TreeListModel, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEsc:
		// Exit search and clear filter
		m.searching = false
		m.searchQuery = ""
		m.searchInput.Reset()
		m.tree.RebuildFlatView()
		m.cursor = 0
		return m, nil

	case tea.KeyEnter:
		// Exit search input but keep filter active
		m.searching = false
		m.searchQuery = m.searchInput.Value()
		return m, nil
	}

	// Update input and apply filter
	var cmd tea.Cmd
	m.searchInput, cmd = m.searchInput.Update(msg)
	m.searchQuery = m.searchInput.Value()
	m.tree.RebuildFilteredView(m.searchQuery)
	// Reset cursor when filter changes
	m.cursor = 0
	return m, cmd
}

func (m TreeListModel) View() string {
	var b strings.Builder

	if m.creating {
		b.WriteString(ui.TitleStyle.Render("New Note"))
		b.WriteString("\n\n")
		if m.createInDir != "" {
			b.WriteString(ui.HelpStyle.Render("in: " + m.createInDir + "/"))
			b.WriteString("\n")
		}
		b.WriteString(m.nameInput.View())
		b.WriteString("\n\n")
		b.WriteString(ui.HelpStyle.Render("enter: create | esc: cancel"))
	} else {
		b.WriteString(ui.TitleStyle.Render("Notes"))
		b.WriteString("\n\n")

		// Show search input when searching
		if m.searching {
			b.WriteString("/ ")
			b.WriteString(m.searchInput.View())
			b.WriteString("\n\n")
		} else if m.searchQuery != "" {
			// Show active filter indicator
			b.WriteString(ui.HelpStyle.Render("Filter: " + m.searchQuery + " (press / to edit, esc to clear)"))
			b.WriteString("\n\n")
		}

		if len(m.tree.FlatView) == 0 {
			if m.searchQuery != "" {
				b.WriteString(ui.HelpStyle.Render("No matching notes"))
			} else {
				b.WriteString(ui.HelpStyle.Render("No notes found. Press 'n' to create one."))
			}
		} else {
			// Calculate visible window
			visibleHeight := m.height - 8 // Account for title, help, padding
			if visibleHeight < 1 {
				visibleHeight = 10
			}

			startIdx := 0
			if m.cursor >= visibleHeight {
				startIdx = m.cursor - visibleHeight + 1
			}

			endIdx := startIdx + visibleHeight
			if endIdx > len(m.tree.FlatView) {
				endIdx = len(m.tree.FlatView)
			}

			for i := startIdx; i < endIdx; i++ {
				node := m.tree.FlatView[i]
				line := m.renderNode(node, i == m.cursor)
				b.WriteString(line)
				b.WriteString("\n")
			}
		}

		b.WriteString("\n")
		b.WriteString(ui.HelpStyle.Render(ui.TreeListHelp()))
	}

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ui.ErrorStyle.Render(m.err.Error()))
	}

	return b.String()
}

// InInputMode returns true when the model is in an input mode (searching or creating)
// where global keybindings should be suppressed.
func (m TreeListModel) InInputMode() bool {
	return m.searching || m.creating
}

func (m TreeListModel) renderNode(node *note.TreeNode, selected bool) string {
	// Build indentation
	indent := strings.Repeat("    ", node.Depth)

	var prefix string
	if node.IsFolder {
		if node.Expanded {
			prefix = ui.FolderExpandedIcon
		} else {
			prefix = ui.FolderCollapsedIcon
		}
	} else {
		prefix = "  " // Align with folder icons
	}

	// Build the display line
	var line string
	if node.IsFolder {
		line = fmt.Sprintf("%s%s %s", indent, prefix, node.Name)
	} else {
		date := ""
		if node.Note != nil && !node.Note.ModTime.IsZero() {
			date = ui.HelpStyle.Render(node.Note.ModTime.Format("Jan 02"))
		}
		// Pad name for alignment
		name := node.Name
		line = fmt.Sprintf("%s%s%s  %s", indent, prefix, name, date)
	}

	// Apply selection styling
	if selected {
		return ui.SelectedItemStyle.Render("> " + line)
	}
	return "  " + line
}
