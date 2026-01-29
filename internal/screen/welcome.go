package screen

import (
	"strings"

	"notes-mvp/internal/messages"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var asciiArt = `
  ____        _         _             _
 / ___| _   _| |__  ___| |_ _ __ __ _| |_ ___
 \___ \| | | | '_ \/ __| __| '__/ _' | __/ _ \
  ___) | |_| | |_) \__ \ |_| | | (_| | ||  __/
 |____/ \__,_|_.__/|___/\__|_|  \__,_|\__\___|

              Note Taking
`

type WelcomeModel struct {
	width  int
	height int
}

func NewWelcomeModel() WelcomeModel {
	return WelcomeModel{}
}

func (m WelcomeModel) Init() tea.Cmd {
	return nil
}

func (m WelcomeModel) Update(msg tea.Msg) (WelcomeModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch msg.String() {
		case "l":
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenList}
			}
		case "n":
			return m, tea.Batch(
				func() tea.Msg { return messages.SwitchScreenMsg{Screen: messages.ScreenList} },
				func() tea.Msg { return messages.StartCreatingMsg{} },
			)
		case "q":
			return m, tea.Quit
		}
	}

	return m, nil
}

func (m WelcomeModel) View() string {
	titleStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("212")).
		Bold(true)

	helpStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	var b strings.Builder

	b.WriteString(titleStyle.Render(asciiArt))
	b.WriteString("\n\n")
	b.WriteString(helpStyle.Render("l: open notes    n: new note    q: quit"))

	return b.String()
}
