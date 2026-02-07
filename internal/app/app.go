package app

import (
	"notes-mvp/internal/agent"
	"notes-mvp/internal/config"
	"notes-mvp/internal/db"
	"notes-mvp/internal/graph"
	"notes-mvp/internal/llm"
	"notes-mvp/internal/logger"
	"notes-mvp/internal/messages"
	"notes-mvp/internal/note"
	"notes-mvp/internal/screen"
	"notes-mvp/internal/ui"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Model struct {
	config         config.Config
	store          *note.Store
	screen         messages.Screen
	welcomeScreen  screen.WelcomeModel
	treeList       screen.TreeListModel
	editor         screen.EditorModel
	preview        screen.PreviewModel
	graphView      screen.GraphModel
	agentScreen    screen.AgentModel
	settingsScreen screen.SettingsModel
	navStack       []*note.Note
	linkGraph      *graph.LinkGraph
	graphBuilding  bool
	width          int
	height         int
	err            error

	// Agent components
	agentDB       *db.DB
	agentInstance *agent.Agent
	llmClient     *llm.Client
}

func New(cfg config.Config) (Model, error) {
	store := note.NewStore(cfg.NotesDir)
	if err := store.Scan(); err != nil {
		return Model{}, err
	}

	m := Model{
		config:        cfg,
		store:         store,
		screen:        messages.ScreenWelcome,
		welcomeScreen: screen.NewWelcomeModel(),
		treeList:      screen.NewTreeListModel(store),
	}

	// Initialize agent components if API key is available
	if cfg.Agent.OpenRouterAPIKey != "" {
		if err := m.initAgent(); err != nil {
			// Non-fatal: agent just won't be available
			m.err = err
		}
	}

	return m, nil
}

// Cleanup releases resources (e.g., database connections)
func (m *Model) Cleanup() error {
	if m.agentDB != nil {
		logger.Debug("Closing agent database")
		if err := m.agentDB.Close(); err != nil {
			logger.Error("Failed to close database: %v", err)
			return err
		}
	}
	return nil
}

func (m *Model) initAgent() error {
	logger.Info("Initializing agent...")
	logger.Debug("Agent config: dataDir=%s plannerModel=%s executorModel=%s apiKey=%s",
		m.config.Agent.DataDir,
		m.config.Agent.PlannerModel,
		m.config.Agent.ExecutorModel,
		logger.MaskAPIKey(m.config.Agent.OpenRouterAPIKey))

	// Open database
	logger.Debug("Opening database at %s", m.config.Agent.DataDir)
	agentDB, err := db.Open(m.config.Agent.DataDir)
	if err != nil {
		logger.Error("Failed to open database: %v", err)
		return err
	}
	m.agentDB = agentDB
	logger.Debug("Database opened successfully")

	// Create LLM client
	logger.Debug("Creating LLM client...")
	client, err := llm.NewClient(m.config.Agent.OpenRouterAPIKey)
	if err != nil {
		logger.Error("Failed to create LLM client: %v", err)
		return err
	}
	m.llmClient = client
	logger.Debug("LLM client created successfully")

	// Create agent
	logger.Debug("Creating agent instance...")
	convStore := db.NewConversationStore(agentDB)
	m.agentInstance = agent.NewAgent(client, m.store, convStore, agent.Config{
		PlannerModel:  m.config.Agent.PlannerModel,
		ExecutorModel: m.config.Agent.ExecutorModel,
	})

	// Initialize screens
	m.agentScreen = screen.NewAgentModel(m.agentInstance)
	m.settingsScreen = screen.NewSettingsModel(m.config.Agent)

	logger.Info("Agent initialized with planner=%s executor=%s",
		m.config.Agent.PlannerModel,
		m.config.Agent.ExecutorModel)

	return nil
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.treeList.Init(),
		tea.EnterAltScreen,
		buildGraphCmd(m.store),
	)
}

func buildGraphCmd(store *note.Store) tea.Cmd {
	return func() tea.Msg {
		g := graph.Build(store)
		return messages.GraphBuiltMsg{Graph: g}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

	case tea.KeyMsg:
		// Global quit - welcome screen handles its own quit via 'q' key
		if key.Matches(msg, ui.Keys.Quit) {
			// Only quit from list screen (when not in input mode) or with ctrl+c
			if (m.screen == messages.ScreenList && !m.treeList.InInputMode()) || msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
		}

		// Global shortcuts (only from list screen when not in input mode)
		if m.screen == messages.ScreenList && !m.treeList.InInputMode() {
			if key.Matches(msg, ui.Keys.Graph) {
				return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenGraph, Note: nil})
			}
			if key.Matches(msg, ui.Keys.Agent) {
				if m.agentInstance == nil {
					m.err = nil // Clear any previous error
					return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenSettings, Note: nil})
				}
				return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenAgent, Note: nil})
			}
			if key.Matches(msg, ui.Keys.Settings) {
				return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenSettings, Note: nil})
			}
		}

	case messages.SwitchScreenMsg:
		return m.switchScreen(msg)

	case messages.NavigateToLinkMsg:
		return m.navigateToLink(msg.Target)

	case messages.PushNavStackMsg:
		m.navStack = append(m.navStack, msg.Note)
		return m, nil

	case messages.PopNavStackMsg:
		if len(m.navStack) > 0 {
			prevNote := m.navStack[len(m.navStack)-1]
			m.navStack = m.navStack[:len(m.navStack)-1]
			return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: prevNote})
		}
		return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenList, Note: nil})

	case messages.NoteSavedMsg:
		// Trigger graph rebuild on save
		if !m.graphBuilding {
			m.graphBuilding = true
			return m, buildGraphCmd(m.store)
		}
		return m, nil

	case messages.GraphBuiltMsg:
		m.linkGraph = msg.Graph
		m.graphBuilding = false
		return m, nil

	case messages.ErrorMsg:
		m.err = msg.Err
		return m, nil

	case screen.SettingsSavedMsg:
		// Update config with new agent settings
		m.config.Agent = msg.Config

		// Reinitialize agent with new settings
		if m.agentDB != nil {
			if err := m.agentDB.Close(); err != nil {
				logger.Error("Failed to close database during settings update: %v", err)
				m.err = err
				return m, nil
			}
		}
		m.agentDB = nil
		m.llmClient = nil
		m.agentInstance = nil

		if msg.Config.OpenRouterAPIKey != "" {
			if err := m.initAgent(); err != nil {
				m.err = err
			}
		}
		return m, nil
	}

	// Route to active screen
	switch m.screen {
	case messages.ScreenWelcome:
		var cmd tea.Cmd
		m.welcomeScreen, cmd = m.welcomeScreen.Update(msg)
		cmds = append(cmds, cmd)

	case messages.ScreenList:
		var cmd tea.Cmd
		m.treeList, cmd = m.treeList.Update(msg)
		cmds = append(cmds, cmd)

	case messages.ScreenEditor:
		var cmd tea.Cmd
		m.editor, cmd = m.editor.Update(msg)
		cmds = append(cmds, cmd)

	case messages.ScreenPreview:
		var cmd tea.Cmd
		m.preview, cmd = m.preview.Update(msg)
		cmds = append(cmds, cmd)

	case messages.ScreenGraph:
		var cmd tea.Cmd
		m.graphView, cmd = m.graphView.Update(msg)
		cmds = append(cmds, cmd)

	case messages.ScreenAgent:
		var cmd tea.Cmd
		m.agentScreen, cmd = m.agentScreen.Update(msg)
		cmds = append(cmds, cmd)

	case messages.ScreenSettings:
		var cmd tea.Cmd
		m.settingsScreen, cmd = m.settingsScreen.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) switchScreen(msg messages.SwitchScreenMsg) (Model, tea.Cmd) {
	m.screen = msg.Screen
	m.err = nil

	switch msg.Screen {
	case messages.ScreenWelcome:
		m.welcomeScreen = screen.NewWelcomeModel()
		return m, tea.WindowSize()

	case messages.ScreenList:
		// Refresh tree list
		if err := m.store.Scan(); err != nil {
			logger.Error("Failed to scan notes directory: %v", err)
			m.err = err
		}
		m.treeList = screen.NewTreeListModel(m.store)
		return m, tea.WindowSize()

	case messages.ScreenEditor:
		if msg.Note != nil {
			m.editor = screen.NewEditorModel(msg.Note, m.store)
			return m, tea.Batch(m.editor.Init(), tea.WindowSize())
		}

	case messages.ScreenPreview:
		if msg.Note != nil {
			m.preview = screen.NewPreviewModel(msg.Note, m.store)
			return m, tea.WindowSize()
		}

	case messages.ScreenGraph:
		m.graphView = screen.NewGraphModel(m.store, m.linkGraph)
		return m, tea.WindowSize()

	case messages.ScreenAgent:
		if m.agentInstance != nil {
			m.agentScreen = screen.NewAgentModel(m.agentInstance)
			return m, tea.Batch(m.agentScreen.Init(), tea.WindowSize())
		}
		// If no agent, go to settings
		m.screen = messages.ScreenSettings
		m.settingsScreen = screen.NewSettingsModel(m.config.Agent)
		return m, tea.Batch(m.settingsScreen.Init(), tea.WindowSize())

	case messages.ScreenSettings:
		m.settingsScreen = screen.NewSettingsModel(m.config.Agent)
		return m, tea.Batch(m.settingsScreen.Init(), tea.WindowSize())
	}

	return m, nil
}

func (m Model) navigateToLink(target string) (Model, tea.Cmd) {
	// Try to resolve existing note (checks relPath first, then flat name)
	targetNote, err := m.store.Resolve(target)
	if err != nil {
		// Note doesn't exist, create it
		targetNote, err = m.store.Create(target)
		if err != nil {
			m.err = err
			return m, nil
		}
	}

	return m.switchScreen(messages.SwitchScreenMsg{Screen: messages.ScreenEditor, Note: targetNote})
}

func (m Model) View() string {
	var content string

	switch m.screen {
	case messages.ScreenWelcome:
		content = m.welcomeScreen.View()
	case messages.ScreenList:
		content = m.treeList.View()
	case messages.ScreenEditor:
		content = m.editor.View()
	case messages.ScreenPreview:
		content = m.preview.View()
	case messages.ScreenGraph:
		content = m.graphView.View()
	case messages.ScreenAgent:
		content = m.agentScreen.View()
	case messages.ScreenSettings:
		content = m.settingsScreen.View()
	}

	// Apply app-level styling
	return lipgloss.NewStyle().
		Padding(1, 2).
		Width(m.width).
		Height(m.height).
		Render(content)
}
