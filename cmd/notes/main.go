package main

import (
	"flag"
	"fmt"
	"os"

	"notes-mvp/internal/app"
	"notes-mvp/internal/config"
	"notes-mvp/internal/logger"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	dir := flag.String("dir", "", "Notes directory path")
	flag.Parse()

	cfg, err := config.Load(*dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger
	if err := logger.Init(cfg.Agent.DataDir, cfg.Agent.Debug); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to initialize logger: %v\n", err)
	}
	defer logger.Close()

	logger.Info("Application starting, notesDir=%s", cfg.NotesDir)

	model, err := app.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing app: %v\n", err)
		os.Exit(1)
	}

	p := tea.NewProgram(model, tea.WithAltScreen())
	finalModel, err := p.Run()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error running app: %v\n", err)
		os.Exit(1)
	}

	// Cleanup resources
	if m, ok := finalModel.(app.Model); ok {
		if err := m.Cleanup(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: cleanup failed: %v\n", err)
		}
	}
}
