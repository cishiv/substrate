package screen

import (
	"strings"

	"notes-mvp/internal/graph"
	"notes-mvp/internal/messages"
	"notes-mvp/internal/note"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

const sidebarWidth = 15

type GraphModel struct {
	store    *note.Store
	graph    *graph.LinkGraph
	notes    []string
	selected int
	width    int
	height   int
}

func NewGraphModel(store *note.Store, g *graph.LinkGraph) GraphModel {
	notes := make([]string, 0)
	for _, n := range store.List() {
		notes = append(notes, n.RelPath)
	}

	return GraphModel{
		store:    store,
		graph:    g,
		notes:    notes,
		selected: 0,
	}
}

func (m GraphModel) Init() tea.Cmd {
	return nil
}

func (m GraphModel) Update(msg tea.Msg) (GraphModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, ui.Keys.Down):
			if m.selected < len(m.notes)-1 {
				m.selected++
			}

		case key.Matches(msg, ui.Keys.Up):
			if m.selected > 0 {
				m.selected--
			}

		case key.Matches(msg, ui.Keys.Enter):
			if len(m.notes) > 0 && m.selected < len(m.notes) {
				noteRelPath := m.notes[m.selected]
				loadedNote, err := m.store.GetByRelPath(noteRelPath)
				if err != nil {
					return m, nil
				}
				return m, func() tea.Msg {
					return messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: loadedNote}
				}
			}

		case key.Matches(msg, ui.Keys.Back):
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
			}
		}

	case messages.GraphBuiltMsg:
		m.graph = msg.Graph
	}

	return m, nil
}

func (m GraphModel) View() string {
	if m.width == 0 || m.height == 0 {
		return "Loading..."
	}

	var b strings.Builder

	// Title
	title := ui.TitleStyle.Render("Graph View")
	b.WriteString(title)
	b.WriteString("\n\n")

	// Calculate dimensions
	contentHeight := max(m.height-8, 5) // Account for title, help, padding

	// Render sidebar and graph side by side
	sidebar := m.renderSidebar(contentHeight)
	graphView := m.renderGraph(m.width-sidebarWidth-6, contentHeight)

	// Join sidebar and graph horizontally
	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		sidebar,
		"  ",
		graphView,
	)
	b.WriteString(content)

	// Help text
	b.WriteString("\n\n")
	b.WriteString(ui.HelpStyle.Render(ui.GraphHelp()))

	return b.String()
}

func (m GraphModel) renderSidebar(height int) string {
	var b strings.Builder

	sidebarStyle := lipgloss.NewStyle().
		Width(sidebarWidth).
		Height(height).
		BorderStyle(lipgloss.NormalBorder()).
		BorderRight(true).
		BorderForeground(ui.Secondary)

	b.WriteString("Notes\n")
	b.WriteString(strings.Repeat("─", sidebarWidth-2))
	b.WriteString("\n")

	visibleNotes := max(height-3, 1)

	// Calculate scroll window
	start := 0
	if m.selected >= visibleNotes {
		start = m.selected - visibleNotes + 1
	}

	for i := start; i < len(m.notes) && i < start+visibleNotes; i++ {
		name := m.notes[i]
		if len(name) > sidebarWidth-4 {
			name = name[:sidebarWidth-4]
		}

		if i == m.selected {
			b.WriteString(ui.SelectedItemStyle.Render("> " + name))
		} else {
			b.WriteString("  " + name)
		}
		b.WriteString("\n")
	}

	return sidebarStyle.Render(b.String())
}

func (m GraphModel) renderGraph(width, height int) string {
	if width < 10 || height < 5 {
		return ""
	}

	selectedNote := ""
	if len(m.notes) > 0 && m.selected < len(m.notes) {
		selectedNote = m.notes[m.selected]
	}

	layout := graph.ComputeLayout(m.graph, selectedNote, width, height)
	canvas := graph.NewCanvas(width, height)

	// Draw edges first (so nodes are on top)
	m.drawEdges(canvas, layout, selectedNote)

	// Draw nodes
	for _, node := range layout.Nodes {
		canvas.DrawBox(node.X, node.Y, node.Width, node.Height, node.Name)
	}

	graphStyle := lipgloss.NewStyle().
		Width(width).
		Height(height)

	return graphStyle.Render(canvas.Render())
}

func (m GraphModel) drawEdges(canvas *graph.Canvas, layout *graph.Layout, centerNote string) {
	if m.graph == nil || len(layout.Nodes) == 0 {
		return
	}

	// Find center node position
	var centerNode *graph.NodePosition
	for i := range layout.Nodes {
		if layout.Nodes[i].Name == centerNote {
			centerNode = &layout.Nodes[i]
			break
		}
	}

	if centerNode == nil {
		return
	}

	centerX := centerNode.X + centerNode.Width/2
	centerTopY := centerNode.Y
	centerBottomY := centerNode.Y + centerNode.Height

	// Draw edges from backlinks (above) pointing down to center
	backlinks := m.graph.GetBacklinks(centerNote)
	for _, bl := range backlinks {
		for i := range layout.Nodes {
			if layout.Nodes[i].Name == bl {
				node := &layout.Nodes[i]
				nodeX := node.X + node.Width/2
				nodeBottomY := node.Y + node.Height

				// Draw vertical line from backlink down
				canvas.DrawVLine(nodeX, nodeBottomY, centerTopY-1)
				// Arrow pointing down at center
				canvas.DrawArrow(nodeX, centerTopY-1, graph.ArrowDown)
				break
			}
		}
	}

	// Draw edges to outlinks (below) with arrows pointing down
	outlinks := m.graph.GetOutlinks(centerNote)
	for _, ol := range outlinks {
		for i := range layout.Nodes {
			if layout.Nodes[i].Name == ol {
				node := &layout.Nodes[i]
				nodeX := node.X + node.Width/2
				nodeTopY := node.Y

				// Draw vertical line from center down to outlink
				midX := centerX
				if nodeX != centerX {
					// Use center's X for the line
					canvas.DrawVLine(midX, centerBottomY, nodeTopY-1)
				} else {
					canvas.DrawVLine(nodeX, centerBottomY, nodeTopY-1)
				}
				// Arrow pointing down at outlink
				canvas.DrawArrow(midX, nodeTopY-1, graph.ArrowDown)
				break
			}
		}
	}
}

func (m GraphModel) SetGraph(g *graph.LinkGraph) GraphModel {
	m.graph = g
	return m
}
