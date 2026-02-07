package screen

import (
	"strings"

	"notes-mvp/internal/messages"
	"notes-mvp/internal/note"
	"notes-mvp/internal/parser"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
)

type PreviewModel struct {
	viewport viewport.Model
	note     *note.Note
	store    *note.Store
	width    int
	height   int
	ready    bool
	err      error
	links    []parser.WikiLink
}

func NewPreviewModel(n *note.Note, store *note.Store) PreviewModel {
	links := parser.ParseWikiLinks(n.Content)
	return PreviewModel{
		note:  n,
		store: store,
		links: links,
	}
}

func (m PreviewModel) Init() tea.Cmd {
	return nil
}

func (m PreviewModel) Update(msg tea.Msg) (PreviewModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerHeight := 3
		footerHeight := 2

		if !m.ready {
			m.viewport = viewport.New(msg.Width-4, msg.Height-headerHeight-footerHeight)
			m.viewport.YPosition = headerHeight
			m.ready = true
		} else {
			m.viewport.Width = msg.Width - 4
			m.viewport.Height = msg.Height - headerHeight - footerHeight
		}

		// Render markdown content
		m.renderContent()

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, ui.Keys.Edit):
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: m.note}
			}

		case key.Matches(msg, ui.Keys.Back):
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
			}

		case key.Matches(msg, ui.Keys.Enter):
			// If there are links, cycle through them and follow
			if len(m.links) > 0 {
				return m, tea.Batch(
					func() tea.Msg {
						return messages.PushNavStackMsg{Note: m.note}
					},
					func() tea.Msg {
						return messages.NavigateToLinkMsg{Target: m.links[0].Target}
					},
				)
			}
		}
	}

	var cmd tea.Cmd
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m *PreviewModel) renderContent() {
	renderer, err := glamour.NewTermRenderer(
		glamour.WithAutoStyle(),
		glamour.WithWordWrap(m.viewport.Width),
	)
	if err != nil {
		m.err = err
		m.viewport.SetContent(m.note.Content)
		return
	}

	// Render wiki-links as markdown links for display
	content := m.note.Content
	for i := len(m.links) - 1; i >= 0; i-- {
		link := m.links[i]
		display := link.Target
		if link.Display != "" {
			display = link.Display
		}
		old := content[link.Start:link.End]
		// Replace with styled text (just the display name in bold for now)
		content = strings.Replace(content, old, "**[["+display+"]]**", 1)
	}

	rendered, err := renderer.Render(content)
	if err != nil {
		m.err = err
		m.viewport.SetContent(m.note.Content)
		return
	}

	m.viewport.SetContent(rendered)
}

func (m PreviewModel) View() string {
	if !m.ready {
		return "Loading..."
	}

	var b strings.Builder

	// Title
	b.WriteString(ui.TitleStyle.Render(m.note.Name))
	b.WriteString("\n\n")

	// Viewport content
	b.WriteString(m.viewport.View())

	// Help line
	b.WriteString("\n")
	b.WriteString(ui.HelpStyle.Render(ui.PreviewHelp()))

	// Link count hint
	if len(m.links) > 0 {
		b.WriteString(" | ")
		b.WriteString(ui.HelpStyle.Render(strings.Join(linkNames(m.links), ", ")))
	}

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ui.ErrorStyle.Render(m.err.Error()))
	}

	return b.String()
}

func linkNames(links []parser.WikiLink) []string {
	names := make([]string, len(links))
	for i, link := range links {
		names[i] = "[[" + link.Target + "]]"
	}
	return names
}

func (m *PreviewModel) SetNote(n *note.Note) {
	m.note = n
	m.links = parser.ParseWikiLinks(n.Content)
	m.renderContent()
}
