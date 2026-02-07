package screen

import (
	"context"
	"strings"

	"notes-mvp/internal/agent"
	"notes-mvp/internal/llm"
	"notes-mvp/internal/logger"
	"notes-mvp/internal/messages"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// AgentResponseMsg contains the agent's response
type AgentResponseMsg struct {
	Response *agent.Response
	Err      error
}

// AgentStreamMsg contains streamed content
type AgentStreamMsg struct {
	Content string
}

type AgentModel struct {
	agent         *agent.Agent
	viewport      viewport.Model
	textarea      textarea.Model
	chatHistory   []chatMessage
	streamContent string
	streamCh      chan AgentStreamMsg
	doneCh        chan AgentResponseMsg
	width         int
	height        int
	ready         bool
	thinking      bool
	awaitConfirm  bool
	confirmPrompt string
	err           error
}

type chatMessage struct {
	role    string
	content string
}

func NewAgentModel(a *agent.Agent) AgentModel {
	ta := textarea.New()
	ta.Placeholder = "Ask about your notes..."
	ta.Focus()
	ta.SetHeight(3)
	ta.ShowLineNumbers = false

	return AgentModel{
		agent:    a,
		textarea: ta,
	}
}

func (m AgentModel) Init() tea.Cmd {
	return textarea.Blink
}

func (m AgentModel) Update(msg tea.Msg) (AgentModel, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		headerHeight := 3
		inputHeight := 5
		footerHeight := 2

		wasReady := m.ready
		if !m.ready {
			m.viewport = viewport.New(msg.Width-4, msg.Height-headerHeight-inputHeight-footerHeight)
			m.viewport.YPosition = headerHeight
			m.ready = true
			logger.Debug("[UI] Viewport initialized, ready=true, size=%dx%d", msg.Width, msg.Height)
		} else {
			m.viewport.Width = msg.Width - 4
			m.viewport.Height = msg.Height - headerHeight - inputHeight - footerHeight
		}

		m.textarea.SetWidth(msg.Width - 4)

		// Re-render chat if viewport just became ready and there's existing history
		if !wasReady && m.ready && len(m.chatHistory) > 0 {
			logger.Debug("[UI] Viewport now ready, re-rendering %d messages", len(m.chatHistory))
		}
		m.renderChat()

	case tea.KeyMsg:
		// Handle confirmation mode
		if m.awaitConfirm {
			switch msg.String() {
			case "y", "Y":
				m.awaitConfirm = false
				m.thinking = true
				return m, m.confirmAction(true)
			case "n", "N", "esc":
				m.awaitConfirm = false
				m.thinking = true
				return m, m.confirmAction(false)
			}
			return m, nil
		}

		// Handle thinking state - block input
		if m.thinking {
			if key.Matches(msg, ui.Keys.Back) {
				// Allow escape even while thinking
				return m, func() tea.Msg {
					return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
				}
			}
			return m, nil
		}

		switch {
		case key.Matches(msg, ui.Keys.Back):
			return m, func() tea.Msg {
				return messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil}
			}

		case msg.Type == tea.KeyEnter && !msg.Alt:
			input := strings.TrimSpace(m.textarea.Value())
			if input == "" {
				return m, nil
			}

			// Add user message to history
			m.chatHistory = append(m.chatHistory, chatMessage{role: "user", content: input})
			logger.Debug("[UI] User message added to chatHistory, total=%d, ready=%v", len(m.chatHistory), m.ready)
			m.textarea.Reset()
			m.thinking = true
			m.streamContent = ""
			m.renderChat()

			return m, m.sendMessage(input)
		}

	case AgentResponseMsg:
		m.thinking = false
		logger.Debug("[UI] AgentResponseMsg received, err=%v", msg.Err)
		if msg.Err != nil {
			m.err = msg.Err
			m.renderChat()
			return m, nil
		}

		if msg.Response.RequireConfirm {
			m.awaitConfirm = true
			m.confirmPrompt = msg.Response.ConfirmPrompt
			m.chatHistory = append(m.chatHistory, chatMessage{role: "assistant", content: msg.Response.Content})
			logger.Debug("[UI] Confirmation required, added assistant message, total=%d", len(m.chatHistory))
		} else {
			// Use streamed content if available, otherwise use response content
			content := m.streamContent
			if content == "" {
				content = msg.Response.Content
			}
			m.chatHistory = append(m.chatHistory, chatMessage{role: "assistant", content: content})
			logger.Debug("[UI] Added assistant response, total=%d, contentLen=%d", len(m.chatHistory), len(content))
		}

		m.streamContent = ""
		m.renderChat()

	case AgentStreamMsg:
		m.streamContent += msg.Content
		m.renderChat()
		return m, waitForStream(m.streamCh, m.doneCh)
	}

	// Update textarea
	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	// Update viewport
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func waitForStream(streamCh <-chan AgentStreamMsg, doneCh <-chan AgentResponseMsg) tea.Cmd {
	return func() tea.Msg {
		select {
		case chunk := <-streamCh:
			return chunk
		case done := <-doneCh:
			return done
		}
	}
}

func (m *AgentModel) sendMessage(input string) tea.Cmd {
	streamCh := make(chan AgentStreamMsg, 100)
	doneCh := make(chan AgentResponseMsg, 1)
	m.streamCh = streamCh
	m.doneCh = doneCh

	go func() {
		m.agent.SetStreamHandler(func(delta llm.StreamDelta) error {
			if delta.Content != "" {
				streamCh <- AgentStreamMsg{Content: delta.Content}
			}
			return nil
		})

		resp, err := m.agent.ProcessInput(context.Background(), input)
		doneCh <- AgentResponseMsg{Response: resp, Err: err}
	}()

	return waitForStream(streamCh, doneCh)
}

func (m *AgentModel) confirmAction(confirmed bool) tea.Cmd {
	return func() tea.Msg {
		resp, err := m.agent.Confirm(context.Background(), confirmed)
		return AgentResponseMsg{Response: resp, Err: err}
	}
}

func (m *AgentModel) renderChat() {
	// Don't render if viewport is not ready
	if !m.ready {
		logger.Debug("[UI] renderChat called but viewport not ready, skipping")
		return
	}

	var sb strings.Builder

	// Render chat history
	for _, msg := range m.chatHistory {
		if msg.role == "user" {
			sb.WriteString(ui.UserMsgStyle.Render("You: "))
			sb.WriteString(msg.content)
		} else {
			sb.WriteString(ui.AssistantMsgStyle.Render("Agent: "))
			sb.WriteString(msg.content)
		}
		sb.WriteString("\n\n")
	}

	// Show streaming content
	if m.streamContent != "" && m.thinking {
		sb.WriteString(ui.AssistantMsgStyle.Render("Agent: "))
		sb.WriteString(m.streamContent)
		sb.WriteString(ui.ThinkingStyle.Render("..."))
		sb.WriteString("\n")
	}

	// Show thinking indicator
	if m.thinking && m.streamContent == "" {
		sb.WriteString(ui.ThinkingStyle.Render("Thinking..."))
		sb.WriteString("\n")
	}

	logger.Debug("[UI] renderChat: setting viewport content, historyLen=%d, contentLen=%d", len(m.chatHistory), sb.Len())
	m.viewport.SetContent(sb.String())
	m.viewport.GotoBottom()
}

func (m AgentModel) View() string {
	if !m.ready {
		logger.Debug("[UI] View called but not ready, showing Loading...")
		return "Loading..."
	}

	var b strings.Builder

	// Title
	b.WriteString(ui.TitleStyle.Render("Agent Chat"))
	b.WriteString("\n\n")

	// Chat viewport
	chatStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("62")).
		Padding(0, 1)

	b.WriteString(chatStyle.Render(m.viewport.View()))
	b.WriteString("\n")

	// Confirmation prompt
	if m.awaitConfirm {
		b.WriteString(ui.WarningStyle.Render(m.confirmPrompt))
		b.WriteString("\n")
	}

	// Input area
	if !m.awaitConfirm {
		b.WriteString(m.textarea.View())
	}

	// Help line
	b.WriteString("\n")
	if m.awaitConfirm {
		b.WriteString(ui.HelpStyle.Render("y: confirm | n: cancel"))
	} else {
		b.WriteString(ui.HelpStyle.Render(AgentHelp()))
	}

	// Error display
	if m.err != nil {
		b.WriteString("\n")
		b.WriteString(ui.ErrorStyle.Render(m.err.Error()))
	}

	return b.String()
}

func AgentHelp() string {
	return "enter: send | esc: back"
}

// SetAgent sets the agent instance
func (m *AgentModel) SetAgent(a *agent.Agent) {
	m.agent = a
	m.chatHistory = nil
	m.streamContent = ""
	m.thinking = false
	m.awaitConfirm = false
	m.err = nil
}
