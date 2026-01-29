package agent

import (
	"context"
	"fmt"

	"notes-mvp/internal/llm"
	"notes-mvp/internal/logger"
)

const plannerSystemPrompt = `You are a helpful assistant for a note-taking application. Your role is to help users manage their notes by understanding their requests and creating clear, actionable plans.

When a user makes a request, analyze it and:
1. Break it down into specific steps
2. Identify which tools you'll need (list_notes, read_note, search_notes, delete_note)
3. If you need more information, ask clarifying questions

Available tools:
- list_notes: List all notes
- read_note: Read a specific note's content
- search_notes: Search for text in notes
- delete_note: Delete a note (requires user confirmation)

Keep your responses concise and focused on helping the user with their notes.`

// Planner creates execution plans from user requests
type Planner struct {
	client *llm.Client
	model  string
}

// NewPlanner creates a new planner
func NewPlanner(client *llm.Client, model string) *Planner {
	return &Planner{
		client: client,
		model:  model,
	}
}

// Plan represents a generated plan
type Plan struct {
	Response   string
	ToolCalls  []llm.ToolCall
	HasQuestions bool
}

// CreatePlan analyzes the user request and creates a plan
func (p *Planner) CreatePlan(ctx context.Context, messages []llm.Message, tools []llm.Tool) (*Plan, error) {
	logger.Info("Planner.CreatePlan: model=%s messages=%d tools=%d", p.model, len(messages), len(tools))

	// Add system prompt if not present
	if len(messages) == 0 || messages[0].Role != llm.RoleSystem {
		messages = append([]llm.Message{{
			Role:    llm.RoleSystem,
			Content: plannerSystemPrompt,
		}}, messages...)
	}

	modelConfig := llm.GetModelConfig(p.model)
	if modelConfig == nil {
		logger.Debug("No model config found for %s, using defaults", p.model)
		modelConfig = &llm.ModelConfig{
			MaxTokens:   4096,
			Temperature: 0.3,
		}
	}

	req := llm.CompletionRequest{
		Model:       p.model,
		Messages:    messages,
		Tools:       tools,
		MaxTokens:   modelConfig.MaxTokens,
		Temperature: modelConfig.Temperature,
	}

	resp, err := p.client.Complete(ctx, req)
	if err != nil {
		logger.Error("Planner.CreatePlan failed: %v", err)
		return nil, fmt.Errorf("planning failed: %w", err)
	}

	logger.Debug("Planner response: toolCalls=%d hasContent=%t", len(resp.Message.ToolCalls), resp.Message.Content != "")

	return &Plan{
		Response:     resp.Message.Content,
		ToolCalls:    resp.Message.ToolCalls,
		HasQuestions: len(resp.Message.ToolCalls) == 0 && containsQuestion(resp.Message.Content),
	}, nil
}

func containsQuestion(content string) bool {
	for i := len(content) - 1; i >= 0; i-- {
		if content[i] == '?' {
			return true
		}
		if content[i] == '.' || content[i] == '!' {
			return false
		}
	}
	return false
}
