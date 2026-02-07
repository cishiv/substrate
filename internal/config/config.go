package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Default model constants
const (
	DefaultPlannerModel  = "anthropic/claude-3-haiku"
	DefaultExecutorModel = "anthropic/claude-sonnet-4"
)

type Config struct {
	NotesDir string      `mapstructure:"notes_dir"`
	Agent    AgentConfig `mapstructure:"agent"`
}

type AgentConfig struct {
	OpenRouterAPIKey string `mapstructure:"openrouter_api_key"`
	PlannerModel     string `mapstructure:"planner_model"`
	ExecutorModel    string `mapstructure:"executor_model"`
	DataDir          string `mapstructure:"data_dir"`
	Debug            bool   `mapstructure:"debug"`
}

func Load(dirOverride string) (Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")

	// Search paths
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.config/notes-mvp")
	viper.AddConfigPath("$HOME/.notes-mvp")

	// Environment variables
	viper.SetEnvPrefix("NOTES")
	viper.AutomaticEnv()

	// Defaults
	homeDir, _ := os.UserHomeDir()
	defaultNotesDir := filepath.Join(homeDir, "notes")
	defaultDataDir := filepath.Join(homeDir, ".notes-mvp", "data")
	viper.SetDefault("notes_dir", defaultNotesDir)
	viper.SetDefault("agent.planner_model", DefaultPlannerModel)
	viper.SetDefault("agent.executor_model", DefaultExecutorModel)
	viper.SetDefault("agent.data_dir", defaultDataDir)

	// Bind environment variables (errors are non-fatal for environment binding)
	if err := viper.BindEnv("agent.openrouter_api_key", "OPENROUTER_API_KEY"); err != nil {
		// Continue - environment binding failure is non-fatal
	}
	if err := viper.BindEnv("agent.debug", "NOTES_DEBUG"); err != nil {
		// Continue - environment binding failure is non-fatal
	}

	// Read config file (not finding a config file is non-fatal)
	if err := viper.ReadInConfig(); err != nil {
		// Continue - missing config file just means using defaults
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, err
	}

	// CLI flag override takes precedence
	if dirOverride != "" {
		cfg.NotesDir = dirOverride
	}

	// Expand ~ in paths
	if len(cfg.NotesDir) >= 2 && cfg.NotesDir[:2] == "~/" {
		cfg.NotesDir = filepath.Join(homeDir, cfg.NotesDir[2:])
	}
	if len(cfg.Agent.DataDir) >= 2 && cfg.Agent.DataDir[:2] == "~/" {
		cfg.Agent.DataDir = filepath.Join(homeDir, cfg.Agent.DataDir[2:])
	}

	// Ensure notes directory exists
	if err := os.MkdirAll(cfg.NotesDir, 0755); err != nil {
		return Config{}, err
	}

	return cfg, nil
}
