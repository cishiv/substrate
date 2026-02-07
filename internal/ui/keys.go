package ui

import "github.com/charmbracelet/bubbles/key"

type KeyMap struct {
	Quit       key.Binding
	Help       key.Binding
	Up         key.Binding
	Down       key.Binding
	Enter      key.Binding
	Back       key.Binding
	Search     key.Binding
	New        key.Binding
	Save       key.Binding
	Preview    key.Binding
	Edit       key.Binding
	Tab        key.Binding
	ShiftTab   key.Binding
	FollowLink key.Binding
	Graph      key.Binding
	Agent      key.Binding
	Settings   key.Binding
}

var Keys = KeyMap{
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("k/up", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("j/down", "down"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Back: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "back"),
	),
	Search: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "search"),
	),
	New: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "new note"),
	),
	Save: key.NewBinding(
		key.WithKeys("ctrl+s"),
		key.WithHelp("ctrl+s", "save"),
	),
	Preview: key.NewBinding(
		key.WithKeys("ctrl+p"),
		key.WithHelp("ctrl+p", "preview"),
	),
	Edit: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", "edit"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "next"),
	),
	ShiftTab: key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("shift+tab", "prev"),
	),
	FollowLink: key.NewBinding(
		key.WithKeys("ctrl+o"),
		key.WithHelp("ctrl+o", "follow link"),
	),
	Graph: key.NewBinding(
		key.WithKeys("g"),
		key.WithHelp("g", "graph"),
	),
	Agent: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "agent"),
	),
	Settings: key.NewBinding(
		key.WithKeys("s"),
		key.WithHelp("s", "settings"),
	),
}

func ListHelp() string {
	return "j/k: navigate | enter: open | /: search | n: new | g: graph | q: quit"
}

func TreeListHelp() string {
	return "j/k: navigate | enter: open/toggle | /: search | n: new note | g: graph | a: agent | s: settings | q: quit"
}

func EditorHelp() string {
	return "ctrl+s: save | ctrl+z: undo | ctrl+p: preview | ctrl+o: follow link | esc: back"
}

func PreviewHelp() string {
	return "j/k: scroll | e: edit | esc: back"
}

func GraphHelp() string {
	return "j/k: navigate | enter: open | esc: back"
}
