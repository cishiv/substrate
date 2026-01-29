package screen

import (
	"strings"

	"notes-mvp/internal/config"
	"notes-mvp/internal/llm"
	"notes-mvp/internal/messages"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// SettingsSavedMsg is sent when settings are saved
type SettingsSavedMsg struct {
	Config config.AgentConfig
}

type SettingsModel struct {
	cfg             config.AgentConfig
	apiKeyInput     textinput.Model
	plannerModels   []llm.ModelConfig
	executorModels  []llm.ModelConfig
	plannerIndex    int
	executorIndex   int
	focused         int // 0=api key, 1=planner, 2=executor
	width           int
	height          int
	err             error
}

func NewSettingsModel(cfg config.AgentConfig) SettingsModel {
	ti := textinput.New()
	ti.Placeholder = "sk-or-..."
	ti.Width = 50
	ti.EchoMode = textinput.EchoPassword
	ti.EchoCharacter = '*'
	if cfg.OpenRouterAPIKey != "" {
		ti.SetValue(cfg.OpenRouterAPIKey)
	}

	// Get model lists
	plannerModels := llm.PlannerModels
	executorModels := llm.ExecutorModels

	// Find current selections
	plannerIndex := 0
	for i, m := range plannerModels {
		if m.ID == cfg.PlannerModel {
			plannerIndex = i
			break
		}
	}

	executorIndex := 0
	for i, m := range executorModels {
		if m.ID == cfg.ExecutorModel {
			executorIndex = i
			break
		}
	}

	return SettingsModel{
		cfg:            cfg,
		apiKeyInput:    ti,
		plannerModels:  plannerModels,
		executorModels: executorModels,
		plannerIndex:   plannerIndex,
		executorIndex:  executorIndex,
		focused:        0,
	}
}

func (m SettingsModel) Init() tea.Cmd {
	return textinput.Blink
}

func (m SettingsModel) Update(msg tea.Msg) (SettingsModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		switch {
		case key.Matches(msg, ui.Keys.Back):
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
			}

		case msg.Type == tea.KeyTab || msg.Type == tea.KeyDown:
			m.focused = (m.focused + 1) % 3
			m.updateFocus()

		case msg.Type == tea.KeyShiftTab || msg.Type == tea.KeyUp:
			m.focused = (m.focused + 2) % 3
			m.updateFocus()

		case msg.Type == tea.KeyLeft:
			if m.focused == 1 && m.plannerIndex > 0 {
				m.plannerIndex--
			} else if m.focused == 2 && m.executorIndex > 0 {
				m.executorIndex--
			}

		case msg.Type == tea.KeyRight:
			if m.focused == 1 && m.plannerIndex < len(m.plannerModels)-1 {
				m.plannerIndex++
			} else if m.focused == 2 && m.executorIndex < len(m.executorModels)-1 {
				m.executorIndex++
			}

		case msg.Type == tea.KeyEnter:
			// Save settings
			m.cfg.OpenRouterAPIKey = m.apiKeyInput.Value()
			m.cfg.PlannerModel = m.plannerModels[m.plannerIndex].ID
			m.cfg.ExecutorModel = m.executorModels[m.executorIndex].ID

			return m, tea.Batch(
				func() tea.Msg {
					return SettingsSavedMsg{Config: m.cfg}
				},
				func() tea.Msg {
					return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
				},
			)
		}
	}

	// Update text input when focused
	if m.focused == 0 {
		var cmd tea.Cmd
		m.apiKeyInput, cmd = m.apiKeyInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m *SettingsModel) updateFocus() {
	if m.focused == 0 {
		m.apiKeyInput.Focus()
	} else {
		m.apiKeyInput.Blur()
	}
}

func (m SettingsModel) View() string {
	var b strings.Builder

	// Title
	b.WriteString(ui.TitleStyle.Render("Agent Settings"))
	b.WriteString("\n\n")

	// API Key
	selectedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("62")).Bold(true)
	normalStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

	apiKeyLabel := "OpenRouter API Key:"
	if m.focused == 0 {
		apiKeyLabel = selectedStyle.Render("> " + apiKeyLabel)
	} else {
		apiKeyLabel = normalStyle.Render("  " + apiKeyLabel)
	}
	b.WriteString(apiKeyLabel)
	b.WriteString("\n")
	b.WriteString("  ")
	b.WriteString(m.apiKeyInput.View())
	b.WriteString("\n\n")

	// Planner Model
	plannerLabel := "Planner Model:"
	if m.focused == 1 {
		plannerLabel = selectedStyle.Render("> " + plannerLabel)
	} else {
		plannerLabel = normalStyle.Render("  " + plannerLabel)
	}
	b.WriteString(plannerLabel)
	b.WriteString("\n")
	b.WriteString("  ")
	b.WriteString(m.renderModelSelector(m.plannerModels, m.plannerIndex, m.focused == 1))
	b.WriteString("\n\n")

	// Executor Model
	executorLabel := "Executor Model:"
	if m.focused == 2 {
		executorLabel = selectedStyle.Render("> " + executorLabel)
	} else {
		executorLabel = normalStyle.Render("  " + executorLabel)
	}
	b.WriteString(executorLabel)
	b.WriteString("\n")
	b.WriteString("  ")
	b.WriteString(m.renderModelSelector(m.executorModels, m.executorIndex, m.focused == 2))
	b.WriteString("\n\n")

	// Current data directory
	b.WriteString(normalStyle.Render("  Data Dir: " + m.cfg.DataDir))
	b.WriteString("\n\n")

	// Help
	b.WriteString(ui.HelpStyle.Render(SettingsHelp()))

	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ui.ErrorStyle.Render(m.err.Error()))
	}

	return b.String()
}

func (m SettingsModel) renderModelSelector(models []llm.ModelConfig, selected int, focused bool) string {
	var parts []string

	for i, model := range models {
		style := lipgloss.NewStyle()
		if i == selected {
			if focused {
				style = style.Foreground(lipgloss.Color("62")).Bold(true)
			} else {
				style = style.Foreground(lipgloss.Color("255"))
			}
			parts = append(parts, style.Render("["+model.Name+"]"))
		} else {
			style = style.Foreground(lipgloss.Color("241"))
			parts = append(parts, style.Render(" "+model.Name+" "))
		}
	}

	arrow := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	if focused {
		return arrow.Render("<") + " " + strings.Join(parts, " ") + " " + arrow.Render(">")
	}
	return "  " + strings.Join(parts, " ") + "  "
}

func SettingsHelp() string {
	return "tab/j/k: navigate | </>: select model | enter: save | esc: cancel"
}

// Config returns the current config
func (m SettingsModel) Config() config.AgentConfig {
	return m.cfg
}
