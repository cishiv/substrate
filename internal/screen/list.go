package screen

import (
	"fmt"
	"io"
	"strings"

	"notes-mvp/internal/messages"
	"notes-mvp/internal/note"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type ListModel struct {
	list      list.Model
	store     *note.Store
	width     int
	height    int
	creating  bool
	nameInput textinput.Model
	err       error
}

type noteItem struct {
	note *note.Note
}

func (i noteItem) FilterValue() string { return i.note.Name }

type noteItemDelegate struct{}

func (d noteItemDelegate) Height() int                             { return 1 }
func (d noteItemDelegate) Spacing() int                            { return 0 }
func (d noteItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }
func (d noteItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(noteItem)
	if !ok {
		return
	}

	str := i.note.Name
	if i.note.ModTime.IsZero() == false {
		str = fmt.Sprintf("%s  %s", i.note.Name, ui.HelpStyle.Render(i.note.ModTime.Format("Jan 02")))
	}

	fn := lipgloss.NewStyle().Foreground(lipgloss.Color("252")).Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return ui.SelectedItemStyle.Render("> " + strings.Join(s, " "))
		}
	}

	fmt.Fprint(w, fn(str))
}

func NewListModel(store *note.Store) ListModel {
	items := notesToItems(store.List())

	delegate := noteItemDelegate{}
	l := list.New(items, delegate, 0, 0)
	l.Title = "Notes"
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.Styles.Title = ui.TitleStyle

	ti := textinput.New()
	ti.Placeholder = "Note name"
	ti.CharLimit = 100
	ti.Width = 40

	return ListModel{
		list:      l,
		store:     store,
		nameInput: ti,
	}
}

func notesToItems(notes []*note.Note) []list.Item {
	items := make([]list.Item, len(notes))
	for i, n := range notes {
		items[i] = noteItem{note: n}
	}
	return items
}

func (m ListModel) Init() tea.Cmd {
	return nil
}

func (m ListModel) Update(msg tea.Msg) (ListModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.list.SetSize(msg.Width-4, msg.Height-6)

	case messages.RefreshListMsg:
		_ = m.store.Scan()
		m.list.SetItems(notesToItems(m.store.List()))

	case tea.KeyMsg:
		if m.creating {
			return m.handleCreatingInput(msg)
		}

		// Don't handle keys if filtering
		if m.list.FilterState() == list.Filtering {
			break
		}

		switch {
		case key.Matches(msg, ui.Keys.New):
			m.creating = true
			m.nameInput.Reset()
			m.nameInput.Focus()
			return m, textinput.Blink

		case key.Matches(msg, ui.Keys.Enter):
			if i, ok := m.list.SelectedItem().(noteItem); ok {
				// Load the note content
				loadedNote, err := m.store.Get(i.note.Name)
				if err != nil {
					m.err = err
					return m, nil
				}
				return m, func() tea.Msg {
					return messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: loadedNote}
				}
			}
		}
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m ListModel) handleCreatingInput(msg tea.KeyMsg) (ListModel, tea.Cmd) {
	switch msg.Type {
	case tea.KeyEnter:
		name := strings.TrimSpace(m.nameInput.Value())
		if name != "" {
			newNote, err := m.store.Create(name)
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

func (m ListModel) View() string {
	var b strings.Builder

	if m.creating {
		b.WriteString(ui.TitleStyle.Render("New Note"))
		b.WriteString("\n\n")
		b.WriteString(m.nameInput.View())
		b.WriteString("\n\n")
		b.WriteString(ui.HelpStyle.Render("enter: create | esc: cancel"))
	} else {
		b.WriteString(m.list.View())
		b.WriteString("\n")
		b.WriteString(ui.HelpStyle.Render(ui.ListHelp()))
	}

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ui.ErrorStyle.Render(m.err.Error()))
	}

	return b.String()
}
