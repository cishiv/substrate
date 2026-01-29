package agent

import (
	"context"
	"fmt"

	"notes-mvp/internal/db"
	"notes-mvp/internal/llm"
	"notes-mvp/internal/logger"
	"notes-mvp/internal/note"
)

// State represents the agent's current state
type State int

const (
	StateIdle State = iota
	StateThinking
	StateAwaitingInput
	StateAwaitingConfirm
)

// Agent coordinates planning, execution, and tool use
type Agent struct {
	planner  *Planner
	executor *Executor
	tools    *ToolRegistry
	store    *db.ConversationStore

	state           State
	conversationID  int64
	messages        []llm.Message
	pendingConfirm  *ToolResult
	streamHandler   llm.StreamHandler
}

// Config holds agent configuration
type Config struct {
	PlannerModel  string
	ExecutorModel string
}

// NewAgent creates a new agent
func NewAgent(client *llm.Client, noteStore *note.Store, dbStore *db.ConversationStore, cfg Config) *Agent {
	return &Agent{
		planner:  NewPlanner(client, cfg.PlannerModel),
		executor: NewExecutor(client, cfg.ExecutorModel),
		tools:    NewToolRegistry(noteStore),
		store:    dbStore,
		state:    StateIdle,
		messages: []llm.Message{},
	}
}

// Response represents the agent's response to user input
type Response struct {
	Content        string
	State          State
	RequireConfirm bool
	ConfirmPrompt  string
}

// SetStreamHandler sets the handler for streaming responses
func (a *Agent) SetStreamHandler(handler llm.StreamHandler) {
	a.streamHandler = handler
}

// StartConversation starts a new conversation
func (a *Agent) StartConversation(ctx context.Context) error {
	logger.Debug("Creating new conversation...")
	conv, err := a.store.Create("New conversation")
	if err != nil {
		logger.Error("Failed to create conversation: %v", err)
		return fmt.Errorf("failed to create conversation: %w", err)
	}
	a.conversationID = conv.ID
	a.messages = []llm.Message{}
	a.state = StateIdle
	a.pendingConfirm = nil
	logger.Info("Conversation created: id=%d", conv.ID)
	return nil
}

// LoadConversation loads an existing conversation
func (a *Agent) LoadConversation(ctx context.Context, id int64) error {
	conv, err := a.store.GetByID(id)
	if err != nil {
		return fmt.Errorf("failed to load conversation: %w", err)
	}

	storedMsgs, err := a.store.GetMessages(conv.ID)
	if err != nil {
		return fmt.Errorf("failed to load messages: %w", err)
	}

	a.conversationID = conv.ID
	a.messages = convertStoredMessages(storedMsgs)
	a.state = StateIdle
	a.pendingConfirm = nil
	return nil
}

// ProcessInput handles user input and returns a response
func (a *Agent) ProcessInput(ctx context.Context, input string) (*Response, error) {
	logger.Info("ProcessInput: %q conversationID=%d", truncateForLog(input, 100), a.conversationID)

	if a.conversationID == 0 {
		if err := a.StartConversation(ctx); err != nil {
			return nil, err
		}
	}

	// Add user message
	userMsg := llm.Message{Role: llm.RoleUser, Content: input}
	a.messages = append(a.messages, userMsg)

	// Save user message to DB
	if _, err := a.store.AddMessage(a.conversationID, string(llm.RoleUser), input, nil, nil, nil); err != nil {
		logger.Error("Failed to save user message: %v", err)
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	return a.process(ctx)
}

// Confirm handles user confirmation for destructive actions
func (a *Agent) Confirm(ctx context.Context, confirmed bool) (*Response, error) {
	if a.pendingConfirm == nil {
		return &Response{
			Content: "No pending action to confirm.",
			State:   StateIdle,
		}, nil
	}

	pending := a.pendingConfirm
	a.pendingConfirm = nil

	if !confirmed {
		a.state = StateIdle
		return &Response{
			Content: "Action cancelled.",
			State:   StateIdle,
		}, nil
	}

	// Execute the confirmed action
	result, err := a.tools.ExecuteConfirmed(pending.ConfirmAction, pending.ConfirmArgs)
	if err != nil {
		return &Response{
			Content: fmt.Sprintf("Error executing action: %v", err),
			State:   StateIdle,
		}, nil
	}

	a.state = StateIdle
	return &Response{
		Content: result.Output,
		State:   StateIdle,
	}, nil
}

// State returns the current agent state
func (a *Agent) GetState() State {
	return a.state
}

// ConversationID returns the current conversation ID
func (a *Agent) ConversationID() int64 {
	return a.conversationID
}

// Messages returns the current messages
func (a *Agent) Messages() []llm.Message {
	return a.messages
}

func (a *Agent) process(ctx context.Context) (*Response, error) {
	logger.Debug("Agent state transitioning to Thinking")
	a.state = StateThinking
	toolDefs := a.tools.Definitions()

	// Planning phase - decide what to do
	logger.Info("Calling planner with %d messages, %d tools", len(a.messages), len(toolDefs))
	plan, err := a.planner.CreatePlan(ctx, a.messages, toolDefs)
	if err != nil {
		logger.Error("Planner failed: %v", err)
		a.state = StateIdle
		return nil, err
	}

	logger.Debug("Planner response: toolCalls=%d content=%q", len(plan.ToolCalls), truncateForLog(plan.Response, 100))

	// If no tool calls, return the response directly
	if len(plan.ToolCalls) == 0 {
		logger.Debug("No tool calls, returning direct response")
		a.state = StateIdle

		// Save assistant message
		if _, err := a.store.AddMessage(a.conversationID, string(llm.RoleAssistant), plan.Response, nil, nil, nil); err != nil {
			logger.Error("Failed to save assistant message: %v", err)
			return nil, fmt.Errorf("failed to save message: %w", err)
		}

		a.messages = append(a.messages, llm.Message{
			Role:    llm.RoleAssistant,
			Content: plan.Response,
		})

		return &Response{
			Content: plan.Response,
			State:   StateIdle,
		}, nil
	}

	// Execute tool calls
	logger.Info("Executing %d tool calls", len(plan.ToolCalls))
	return a.executeToolCalls(ctx, plan.ToolCalls, plan.Response, toolDefs)
}

func (a *Agent) executeToolCalls(ctx context.Context, toolCalls []llm.ToolCall, assistantContent string, toolDefs []llm.Tool) (*Response, error) {
	// Add assistant message with tool calls
	assistantMsg := llm.Message{
		Role:      llm.RoleAssistant,
		Content:   assistantContent,
		ToolCalls: toolCalls,
	}
	a.messages = append(a.messages, assistantMsg)

	// Save assistant message with tool calls
	savedMsg, err := a.store.AddMessage(a.conversationID, string(llm.RoleAssistant), assistantContent, nil, nil, nil)
	if err != nil {
		logger.Error("Failed to save assistant message: %v", err)
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	for _, tc := range toolCalls {
		if err := a.store.AddToolCall(savedMsg.ID, tc.ID, tc.Function.Name, tc.Function.Arguments); err != nil {
			logger.Error("Failed to save tool call: %v", err)
			return nil, fmt.Errorf("failed to save tool call: %w", err)
		}
	}

	// Execute each tool
	for _, tc := range toolCalls {
		logger.Info("Executing tool: %s args=%s", tc.Function.Name, truncateForLog(tc.Function.Arguments, 200))
		result, err := a.tools.Execute(tc.Function.Name, tc.Function.Arguments)
		if err != nil {
			logger.Error("Tool %s failed: %v", tc.Function.Name, err)
			result = &ToolResult{Output: fmt.Sprintf("Error: %v", err)}
		}
		logger.Debug("Tool %s result: %s", tc.Function.Name, truncateForLog(result.Output, 200))

		// Check if confirmation is required
		if result.RequireConfirm {
			a.pendingConfirm = result
			a.state = StateAwaitingConfirm

			// Add tool result message
			toolResultMsg := llm.Message{
				Role:       llm.RoleTool,
				Content:    result.Output,
				ToolCallID: tc.ID,
			}
			a.messages = append(a.messages, toolResultMsg)

			// Save tool result
			toolCallID := tc.ID
			toolName := tc.Function.Name
			if _, err := a.store.AddMessage(a.conversationID, string(llm.RoleTool), result.Output, &toolCallID, &toolName, nil); err != nil {
				return nil, fmt.Errorf("failed to save tool result: %w", err)
			}

			return &Response{
				Content:        result.Output,
				State:          StateAwaitingConfirm,
				RequireConfirm: true,
				ConfirmPrompt:  fmt.Sprintf("Delete note '%s'? (y/n)", result.ConfirmArgs["name"]),
			}, nil
		}

		// Add tool result message
		toolResultMsg := llm.Message{
			Role:       llm.RoleTool,
			Content:    result.Output,
			ToolCallID: tc.ID,
		}
		a.messages = append(a.messages, toolResultMsg)

		// Save tool result
		toolCallID := tc.ID
		toolName := tc.Function.Name
		if _, err := a.store.AddMessage(a.conversationID, string(llm.RoleTool), result.Output, &toolCallID, &toolName, nil); err != nil {
			return nil, fmt.Errorf("failed to save tool result: %w", err)
		}
	}

	// Generate final response using executor
	logger.Info("Calling executor with %d messages", len(a.messages))
	execResult, err := a.executor.ExecuteAndRespond(ctx, a.messages, toolDefs, a.streamHandler)
	if err != nil {
		logger.Error("Executor failed: %v", err)
		a.state = StateIdle
		return nil, err
	}

	logger.Debug("Executor response: toolCalls=%d content=%q", len(execResult.ToolCalls), truncateForLog(execResult.Response, 100))

	// If executor wants more tool calls, recurse
	if len(execResult.ToolCalls) > 0 {
		logger.Info("Executor requested %d more tool calls, recursing", len(execResult.ToolCalls))
		return a.executeToolCalls(ctx, execResult.ToolCalls, execResult.Response, toolDefs)
	}

	// Save final response
	if _, err := a.store.AddMessage(a.conversationID, string(llm.RoleAssistant), execResult.Response, nil, nil, nil); err != nil {
		logger.Error("Failed to save final response: %v", err)
		return nil, fmt.Errorf("failed to save message: %w", err)
	}

	a.messages = append(a.messages, llm.Message{
		Role:    llm.RoleAssistant,
		Content: execResult.Response,
	})

	a.state = StateIdle
	return &Response{
		Content: execResult.Response,
		State:   StateIdle,
	}, nil
}

func convertStoredMessages(stored []db.StoredMessage) []llm.Message {
	messages := make([]llm.Message, 0, len(stored))
	for _, sm := range stored {
		msg := llm.Message{
			Role:    llm.Role(sm.Role),
			Content: sm.Content,
		}

		if sm.ToolCallID.Valid {
			msg.ToolCallID = sm.ToolCallID.String
		}

		// Convert stored tool calls
		for _, tc := range sm.ToolCalls {
			msg.ToolCalls = append(msg.ToolCalls, llm.ToolCall{
				ID:   tc.CallID,
				Type: "function",
				Function: llm.FunctionCall{
					Name:      tc.Name,
					Arguments: tc.Arguments,
				},
			})
		}

		messages = append(messages, msg)
	}
	return messages
}

// truncateForLog truncates a string for logging purposes
func truncateForLog(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}
