package agent

import (
	"context"
	"fmt"

	"notes-mvp/internal/llm"
	"notes-mvp/internal/logger"
)

const executorSystemPrompt = `You are a helpful assistant for a note-taking application. You help users manage their notes by executing tasks and providing clear responses.

When you have tool results, analyze them and provide a helpful response to the user.
Be concise but thorough. If something went wrong, explain what happened and suggest alternatives.

For delete operations: Always confirm with the user before deleting anything.`

// Executor handles tool execution and response generation
type Executor struct {
	client *llm.Client
	model  string
}

// NewExecutor creates a new executor
func NewExecutor(client *llm.Client, model string) *Executor {
	return &Executor{
		client: client,
		model:  model,
	}
}

// ExecutionResult contains the result of executing tools and generating a response
type ExecutionResult struct {
	Response       string
	ToolCalls      []llm.ToolCall
	RequireConfirm bool
	ConfirmAction  string
	ConfirmArgs    map[string]any
}

// ExecuteAndRespond processes tool results and generates a response
func (e *Executor) ExecuteAndRespond(ctx context.Context, messages []llm.Message, tools []llm.Tool, streamHandler llm.StreamHandler) (*ExecutionResult, error) {
	streaming := streamHandler != nil
	logger.Info("Executor.ExecuteAndRespond: model=%s messages=%d tools=%d streaming=%t",
		e.model, len(messages), len(tools), streaming)

	// Add system prompt if not present
	if len(messages) == 0 || messages[0].Role != llm.RoleSystem {
		messages = append([]llm.Message{{
			Role:    llm.RoleSystem,
			Content: executorSystemPrompt,
		}}, messages...)
	}

	modelConfig := llm.GetModelConfig(e.model)
	if modelConfig == nil {
		logger.Debug("No model config found for %s, using defaults", e.model)
		modelConfig = &llm.ModelConfig{
			MaxTokens:   8192,
			Temperature: 0.7,
		}
	}

	req := llm.CompletionRequest{
		Model:       e.model,
		Messages:    messages,
		Tools:       tools,
		MaxTokens:   modelConfig.MaxTokens,
		Temperature: modelConfig.Temperature,
	}

	var resp *llm.CompletionResponse
	var err error

	if streaming {
		resp, err = e.client.CompleteStream(ctx, req, streamHandler)
	} else {
		resp, err = e.client.Complete(ctx, req)
	}

	if err != nil {
		logger.Error("Executor.ExecuteAndRespond failed: %v", err)
		return nil, fmt.Errorf("execution failed: %w", err)
	}

	logger.Debug("Executor response: toolCalls=%d contentLen=%d", len(resp.Message.ToolCalls), len(resp.Message.Content))

	return &ExecutionResult{
		Response:  resp.Message.Content,
		ToolCalls: resp.Message.ToolCalls,
	}, nil
}
