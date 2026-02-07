package messages

import (
	"time"

	"notes-mvp/internal/graph"
	"notes-mvp/internal/note"
)

// Screen identifiers
type Screen int

const (
	ScreenWelcome Screen = iota
	ScreenList
	ScreenEditor
	ScreenPreview
	ScreenGraph
	ScreenAgent
	ScreenSettings
)

// StartCreatingMsg triggers the tree list to enter note creation mode
type StartCreatingMsg struct{}

// Messages for screen navigation
type SwitchScreenMsg struct {
	Screen Screen
	Note   *note.Note
}

type NoteCreatedMsg struct {
	Note *note.Note
}

type NoteSavedMsg struct {
	Note *note.Note
}

type ErrorMsg struct {
	Err error
}

type RefreshListMsg struct{}

// NavigateToLink is sent when user wants to follow a wiki-link
type NavigateToLinkMsg struct {
	Target string
}

// PushNavStack pushes current note to navigation stack
type PushNavStackMsg struct {
	Note *note.Note
}

// PopNavStack goes back to previous note
type PopNavStackMsg struct{}

// TickMsg triggers periodic graph rebuilds
type TickMsg struct {
	Time time.Time
}

// GraphBuiltMsg is sent when graph building completes
type GraphBuiltMsg struct {
	Graph *graph.LinkGraph
}

// AutoSaveTickMsg triggers periodic auto-save check
type AutoSaveTickMsg struct {
	Time time.Time
}

// AutoSaveDoneMsg signals save completed (for indicator timing)
type AutoSaveDoneMsg struct{}

// HideSavedIndicatorMsg hides the "Saved" indicator
type HideSavedIndicatorMsg struct{}
