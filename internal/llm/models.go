package llm

// ModelConfig holds configuration for a specific model
type ModelConfig struct {
	ID          string
	Name        string
	Provider    string
	MaxTokens   int
	Temperature float64
}

// Planner models - faster, cheaper for task decomposition
var PlannerModels = []ModelConfig{
	{
		ID:          "anthropic/claude-3-haiku",
		Name:        "Claude 3 Haiku",
		Provider:    "Anthropic",
		MaxTokens:   4096,
		Temperature: 0.3,
	},
	{
		ID:          "openai/gpt-4o-mini",
		Name:        "GPT-4o Mini",
		Provider:    "OpenAI",
		MaxTokens:   4096,
		Temperature: 0.3,
	},
	{
		ID:          "google/gemini-flash-1.5",
		Name:        "Gemini Flash 1.5",
		Provider:    "Google",
		MaxTokens:   4096,
		Temperature: 0.3,
	},
}

// Executor models - more capable for complex responses
var ExecutorModels = []ModelConfig{
	{
		ID:          "anthropic/claude-sonnet-4",
		Name:        "Claude Sonnet 4",
		Provider:    "Anthropic",
		MaxTokens:   8192,
		Temperature: 0.7,
	},
	{
		ID:          "openai/gpt-4o",
		Name:        "GPT-4o",
		Provider:    "OpenAI",
		MaxTokens:   8192,
		Temperature: 0.7,
	},
	{
		ID:          "google/gemini-pro-1.5",
		Name:        "Gemini Pro 1.5",
		Provider:    "Google",
		MaxTokens:   8192,
		Temperature: 0.7,
	},
	{
		ID:          "anthropic/claude-3-haiku",
		Name:        "Claude 3 Haiku (Fast)",
		Provider:    "Anthropic",
		MaxTokens:   4096,
		Temperature: 0.7,
	},
}

// DefaultPlannerModel returns the default planner model ID
func DefaultPlannerModel() string {
	return "anthropic/claude-3-haiku"
}

// DefaultExecutorModel returns the default executor model ID
func DefaultExecutorModel() string {
	return "anthropic/claude-sonnet-4"
}

// GetModelConfig returns the config for a model ID
func GetModelConfig(modelID string) *ModelConfig {
	for _, m := range PlannerModels {
		if m.ID == modelID {
			return &m
		}
	}
	for _, m := range ExecutorModels {
		if m.ID == modelID {
			return &m
		}
	}
	return nil
}

// AllModels returns all available models
func AllModels() []ModelConfig {
	seen := make(map[string]bool)
	var all []ModelConfig

	for _, m := range PlannerModels {
		if !seen[m.ID] {
			seen[m.ID] = true
			all = append(all, m)
		}
	}
	for _, m := range ExecutorModels {
		if !seen[m.ID] {
			seen[m.ID] = true
			all = append(all, m)
		}
	}

	return all
}
