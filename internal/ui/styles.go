package ui

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	Primary   = lipgloss.Color("62")  // Purple
	Secondary = lipgloss.Color("241") // Gray
	Success   = lipgloss.Color("42")  // Green
	Warning   = lipgloss.Color("214") // Orange
	Danger    = lipgloss.Color("196") // Red

	// App styles
	AppStyle = lipgloss.NewStyle().Padding(1, 2)

	// Title bar
	TitleStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("230")).
			Background(Primary).
			Padding(0, 1).
			Bold(true)

	// Status bar
	StatusBarStyle = lipgloss.NewStyle().
			Foreground(Secondary).
			Padding(0, 1)

	// Help text
	HelpStyle = lipgloss.NewStyle().
			Foreground(Secondary).
			Italic(true)

	// Editor styles
	EditorTitleStyle = lipgloss.NewStyle().
				Foreground(Primary).
				Bold(true).
				Padding(0, 0, 1, 0)

	DirtyIndicator = lipgloss.NewStyle().
			Foreground(Warning).
			Bold(true)

	// List styles
	SelectedItemStyle = lipgloss.NewStyle().
				Foreground(Primary).
				Bold(true)

	// Error style
	ErrorStyle = lipgloss.NewStyle().
			Foreground(Danger).
			Bold(true)

	// Autocomplete popup
	PopupStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(Primary).
			Padding(0, 1)

	PopupItemStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("252"))

	PopupSelectedStyle = lipgloss.NewStyle().
				Foreground(Primary).
				Bold(true)

	// Tree icons
	FolderExpandedIcon  = "\u25BC" // ▼
	FolderCollapsedIcon = "\u25B6" // ▶

	// Agent chat styles
	UserMsgStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("39")).
			Bold(true)

	AssistantMsgStyle = lipgloss.NewStyle().
				Foreground(Primary).
				Bold(true)

	ThinkingStyle = lipgloss.NewStyle().
			Foreground(Secondary).
			Italic(true)

	WarningStyle = lipgloss.NewStyle().
			Foreground(Warning).
			Bold(true)

	// Saved indicator
	SavedIndicator = lipgloss.NewStyle().
			Foreground(Success).
			Italic(true)
)
