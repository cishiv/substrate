package screen

import (
	"strings"
	"time"

	"notes-mvp/internal/messages"
	"notes-mvp/internal/note"
	"notes-mvp/internal/parser"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const autoSaveInterval = 3 * time.Second
const savedIndicatorDuration = 2 * time.Second

type EditorModel struct {
	textarea           textarea.Model
	note               *note.Note
	store              *note.Store
	dirty              bool
	width              int
	height             int
	err                error
	showPopup          bool
	popupItems         []string
	popupIndex         int
	partialStart       int
	lastSaved          time.Time
	showSavedIndicator bool
}

func NewEditorModel(n *note.Note, store *note.Store) EditorModel {
	ta := textarea.New()
	ta.SetValue(n.Content)
	ta.Focus()
	ta.ShowLineNumbers = true
	ta.CharLimit = 0 // No limit

	return EditorModel{
		textarea: ta,
		note:     n,
		store:    store,
	}
}

func (m EditorModel) Init() tea.Cmd {
	return tea.Batch(textarea.Blink, autoSaveTickCmd())
}

func autoSaveTickCmd() tea.Cmd {
	return tea.Tick(autoSaveInterval, func(t time.Time) tea.Msg {
		return messages.AutoSaveTickMsg{Time: t}
	})
}

func hideSavedIndicatorCmd() tea.Cmd {
	return tea.Tick(savedIndicatorDuration, func(t time.Time) tea.Msg {
		return messages.HideSavedIndicatorMsg{}
	})
}

func (m EditorModel) Update(msg tea.Msg) (EditorModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textarea.SetWidth(msg.Width - 4)
		m.textarea.SetHeight(msg.Height - 6)

	case messages.AutoSaveTickMsg:
		// Continue the ticker
		cmds = append(cmds, autoSaveTickCmd())
		// Auto-save if dirty
		if m.dirty {
			m.note.Content = m.textarea.Value()
			if err := m.store.Save(m.note); err != nil {
				m.err = err
				return m, tea.Batch(cmds...)
			}
			m.dirty = false
			m.lastSaved = msg.Time
			m.err = nil
			cmds = append(cmds, func() tea.Msg {
				return messages.AutoSaveDoneMsg{}
			})
		}
		return m, tea.Batch(cmds...)

	case messages.AutoSaveDoneMsg:
		m.showSavedIndicator = true
		cmds = append(cmds, hideSavedIndicatorCmd())
		return m, tea.Batch(cmds...)

	case messages.HideSavedIndicatorMsg:
		m.showSavedIndicator = false
		return m, nil

	case tea.KeyMsg:
		// Handle popup navigation
		if m.showPopup {
			switch {
			case key.Matches(msg, ui.Keys.Down), msg.Type == tea.KeyTab:
				m.popupIndex = (m.popupIndex + 1) % len(m.popupItems)
				return m, nil

			case key.Matches(msg, ui.Keys.Up), msg.Type == tea.KeyShiftTab:
				m.popupIndex--
				if m.popupIndex < 0 {
					m.popupIndex = len(m.popupItems) - 1
				}
				return m, nil

			case key.Matches(msg, ui.Keys.Enter):
				// Complete the link
				if len(m.popupItems) > 0 {
					content := m.textarea.Value()
					newContent := parser.CompleteLink(content, m.partialStart, m.popupItems[m.popupIndex])
					m.textarea.SetValue(newContent)
					m.textarea.CursorEnd()
					m.dirty = true
				}
				m.showPopup = false
				m.popupItems = nil
				return m, nil

			case key.Matches(msg, ui.Keys.Back):
				m.showPopup = false
				m.popupItems = nil
				return m, nil
			}
		}

		switch {
		case key.Matches(msg, ui.Keys.Save):
			m.note.Content = m.textarea.Value()
			if err := m.store.Save(m.note); err != nil {
				m.err = err
				return m, nil
			}
			m.dirty = false
			m.lastSaved = time.Now()
			m.err = nil
			m.showSavedIndicator = true
			return m, tea.Batch(
				func() tea.Msg { return messages.NoteSavedMsg{Note: m.note} },
				hideSavedIndicatorCmd(),
			)

		case key.Matches(msg, ui.Keys.Preview):
			// Save first if dirty
			if m.dirty {
				m.note.Content = m.textarea.Value()
				if err := m.store.Save(m.note); err != nil {
					m.err = err
					return m, nil
				}
				m.dirty = false
			}
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenPreview, Note: m.note}
			}

		case key.Matches(msg, ui.Keys.Back):
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
			}

		case key.Matches(msg, ui.Keys.FollowLink):
			// Find link at current cursor position
			content := m.textarea.Value()
			line := m.textarea.Line()
			lineInfo := m.textarea.LineInfo()

			link := parser.FindLinkAtPosition(content, line, lineInfo.CharOffset)
			if link != nil {
				// Save current state first
				if m.dirty {
					m.note.Content = content
					if err := m.store.Save(m.note); err != nil {
						m.err = err
						return m, nil
					}
					m.dirty = false
				}
				target := link.Target
				return m, tea.Batch(
					func() tea.Msg {
						return messages.PushNavStackMsg{Note: m.note}
					},
					func() tea.Msg {
						return messages.NavigateToLinkMsg{Target: target}
					},
				)
			}
		}
	}

	// Update textarea
	var cmd tea.Cmd
	prevValue := m.textarea.Value()
	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	// Check if content changed
	if m.textarea.Value() != prevValue {
		m.dirty = true

		// Check for partial wiki-link for autocomplete
		content := m.textarea.Value()
		partial := parser.DetectPartialLinkAtEnd(content)

		if partial != nil {
			m.partialStart = partial.Start
			matches := parser.FilterNotes(m.store.Names(), partial.Prefix)
			if len(matches) > 0 {
				m.showPopup = true
				m.popupItems = matches
				if m.popupIndex >= len(matches) {
					m.popupIndex = 0
				}
			} else {
				m.showPopup = false
				m.popupItems = nil
			}
		} else {
			m.showPopup = false
			m.popupItems = nil
		}
	}

	return m, tea.Batch(cmds...)
}

func (m EditorModel) View() string {
	var b strings.Builder

	// Title bar with dirty/saved indicator (show full path)
	title := m.note.RelPath
	if m.dirty {
		title = ui.DirtyIndicator.Render("● ") + title
	} else if m.showSavedIndicator {
		title = title + ui.SavedIndicator.Render(" (Saved)")
	}
	b.WriteString(ui.EditorTitleStyle.Render(title))
	b.WriteString("\n")

	// Textarea
	b.WriteString(m.textarea.View())

	// Autocomplete popup
	if m.showPopup && len(m.popupItems) > 0 {
		popup := m.renderPopup()
		b.WriteString("\n")
		b.WriteString(popup)
	}

	// Help line
	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render(ui.EditorHelp()))

	// Error message
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ui.ErrorStyle.Render(m.err.Error()))
	}

	return b.String()
}

func (m EditorModel) renderPopup() string {
	var items []string
	maxItems := 5
	if len(m.popupItems) < maxItems {
		maxItems = len(m.popupItems)
	}

	for i := 0; i < maxItems; i++ {
		item := m.popupItems[i]
		if i == m.popupIndex {
			items = append(items, ui.PopupSelectedStyle.Render("> "+item))
		} else {
			items = append(items, ui.PopupItemStyle.Render("  "+item))
		}
	}

	content := strings.Join(items, "\n")
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ui.Primary).
		Padding(0, 1).
		Render(content)
}

func (m EditorModel) IsDirty() bool {
	return m.dirty
}

func (m *EditorModel) SetNote(n *note.Note) {
	m.note = n
	m.textarea.SetValue(n.Content)
	m.dirty = false
	m.err = nil
	m.showPopup = false
	m.popupItems = nil
	m.showSavedIndicator = false
}
