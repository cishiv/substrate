package llm

import (
	"context"
	"errors"
	"io"

	"notes-mvp/internal/logger"

	"github.com/openai/openai-go"
	"github.com/openai/openai-go/option"
	"github.com/openai/openai-go/packages/param"
	"github.com/openai/openai-go/shared"
)

const (
	openRouterBaseURL = "https://openrouter.ai/api/v1"
	appReferer        = "https://github.com/notes-mvp"
	appTitle          = "notes-mvp"
)

// Client wraps the OpenAI SDK for OpenRouter
type Client struct {
	client *openai.Client
	apiKey string
}

// NewClient creates a new OpenRouter client
func NewClient(apiKey string) (*Client, error) {
	if apiKey == "" {
		return nil, errors.New("API key is required")
	}

	client := openai.NewClient(
		option.WithBaseURL(openRouterBaseURL),
		option.WithAPIKey(apiKey),
		option.WithHeader("HTTP-Referer", appReferer),
		option.WithHeader("X-Title", appTitle),
	)

	return &Client{
		client: &client,
		apiKey: apiKey,
	}, nil
}

// Complete sends a chat completion request and returns the response
func (c *Client) Complete(ctx context.Context, req CompletionRequest) (*CompletionResponse, error) {
	logger.Info("LLM Complete: model=%s messages=%d tools=%d", req.Model, len(req.Messages), len(req.Tools))
	logger.Debug("LLM request params: maxTokens=%d temperature=%.2f", req.MaxTokens, req.Temperature)

	params := c.buildParams(req)

	completion, err := c.client.Chat.Completions.New(ctx, params)
	if err != nil {
		logger.Error("LLM Complete failed: %v", err)
		return nil, err
	}

	resp := c.parseResponse(completion)
	logger.Info("LLM Complete response: toolCalls=%d contentLen=%d usage=%d/%d/%d",
		len(resp.Message.ToolCalls),
		len(resp.Message.Content),
		resp.Usage.PromptTokens,
		resp.Usage.CompletionTokens,
		resp.Usage.TotalTokens)

	return resp, nil
}

// StreamHandler is called for each chunk in a streaming response
type StreamHandler func(delta StreamDelta) error

// CompleteStream sends a streaming chat completion request
func (c *Client) CompleteStream(ctx context.Context, req CompletionRequest, handler StreamHandler) (*CompletionResponse, error) {
	logger.Info("LLM CompleteStream: model=%s messages=%d tools=%d", req.Model, len(req.Messages), len(req.Tools))
	logger.Debug("LLM stream request params: maxTokens=%d temperature=%.2f", req.MaxTokens, req.Temperature)

	params := c.buildParams(req)

	stream := c.client.Chat.Completions.NewStreaming(ctx, params)

	var fullContent string
	var toolCalls []ToolCall
	var usage Usage
	chunkCount := 0

	for stream.Next() {
		chunkCount++
		chunk := stream.Current()

		if len(chunk.Choices) > 0 {
			delta := chunk.Choices[0].Delta

			// Handle content
			if delta.Content != "" {
				fullContent += delta.Content
				if err := handler(StreamDelta{Content: delta.Content}); err != nil {
					return nil, err
				}
			}

			// Handle tool calls
			for _, tc := range delta.ToolCalls {
				// Find or create tool call entry
				for len(toolCalls) <= int(tc.Index) {
					toolCalls = append(toolCalls, ToolCall{Type: "function"})
				}

				if tc.ID != "" {
					toolCalls[tc.Index].ID = tc.ID
				}
				if tc.Function.Name != "" {
					toolCalls[tc.Index].Function.Name = tc.Function.Name
				}
				if tc.Function.Arguments != "" {
					toolCalls[tc.Index].Function.Arguments += tc.Function.Arguments
				}
			}
		}

		// Capture usage if present
		if chunk.Usage.TotalTokens > 0 {
			usage = Usage{
				PromptTokens:     int(chunk.Usage.PromptTokens),
				CompletionTokens: int(chunk.Usage.CompletionTokens),
				TotalTokens:      int(chunk.Usage.TotalTokens),
			}
		}
	}

	if err := stream.Err(); err != nil {
		if !errors.Is(err, io.EOF) {
			logger.Error("LLM CompleteStream failed: %v", err)
			return nil, err
		}
	}

	logger.Info("LLM CompleteStream completed: chunks=%d toolCalls=%d contentLen=%d",
		chunkCount, len(toolCalls), len(fullContent))

	// Notify handler of tool calls if present
	if len(toolCalls) > 0 {
		if err := handler(StreamDelta{ToolCalls: toolCalls}); err != nil {
			return nil, err
		}
	}

	return &CompletionResponse{
		Message: Message{
			Role:      RoleAssistant,
			Content:   fullContent,
			ToolCalls: toolCalls,
		},
		Usage: usage,
	}, nil
}

func (c *Client) buildParams(req CompletionRequest) openai.ChatCompletionNewParams {
	messages := make([]openai.ChatCompletionMessageParamUnion, 0, len(req.Messages))

	for _, msg := range req.Messages {
		switch msg.Role {
		case RoleSystem:
			messages = append(messages, openai.SystemMessage(msg.Content))
		case RoleUser:
			messages = append(messages, openai.UserMessage(msg.Content))
		case RoleAssistant:
			if len(msg.ToolCalls) > 0 {
				toolCalls := make([]openai.ChatCompletionMessageToolCallParam, 0, len(msg.ToolCalls))
				for _, tc := range msg.ToolCalls {
					toolCalls = append(toolCalls, openai.ChatCompletionMessageToolCallParam{
						ID: tc.ID,
						Function: openai.ChatCompletionMessageToolCallFunctionParam{
							Name:      tc.Function.Name,
							Arguments: tc.Function.Arguments,
						},
					})
				}
				assistantMsg := &openai.ChatCompletionAssistantMessageParam{
					ToolCalls: toolCalls,
				}
				if msg.Content != "" {
					assistantMsg.Content = openai.ChatCompletionAssistantMessageParamContentUnion{
						OfString: param.NewOpt(msg.Content),
					}
				}
				messages = append(messages, openai.ChatCompletionMessageParamUnion{
					OfAssistant: assistantMsg,
				})
			} else {
				messages = append(messages, openai.AssistantMessage(msg.Content))
			}
		case RoleTool:
			messages = append(messages, openai.ToolMessage(msg.Content, msg.ToolCallID))
		}
	}

	params := openai.ChatCompletionNewParams{
		Model:    req.Model,
		Messages: messages,
	}

	if req.MaxTokens > 0 {
		params.MaxTokens = openai.Int(int64(req.MaxTokens))
	}

	if req.Temperature > 0 {
		params.Temperature = openai.Float(req.Temperature)
	}

	if len(req.Tools) > 0 {
		tools := make([]openai.ChatCompletionToolParam, 0, len(req.Tools))
		for _, t := range req.Tools {
			tools = append(tools, openai.ChatCompletionToolParam{
				Function: shared.FunctionDefinitionParam{
					Name:        t.Function.Name,
					Description: param.NewOpt(t.Function.Description),
					Parameters:  shared.FunctionParameters(t.Function.Parameters),
				},
			})
		}
		params.Tools = tools
	}

	return params
}

func (c *Client) parseResponse(completion *openai.ChatCompletion) *CompletionResponse {
	resp := &CompletionResponse{
		ID:    completion.ID,
		Model: completion.Model,
		Usage: Usage{
			PromptTokens:     int(completion.Usage.PromptTokens),
			CompletionTokens: int(completion.Usage.CompletionTokens),
			TotalTokens:      int(completion.Usage.TotalTokens),
		},
	}

	if len(completion.Choices) > 0 {
		choice := completion.Choices[0]
		resp.Message = Message{
			Role:    RoleAssistant,
			Content: choice.Message.Content,
		}

		if len(choice.Message.ToolCalls) > 0 {
			for _, tc := range choice.Message.ToolCalls {
				resp.Message.ToolCalls = append(resp.Message.ToolCalls, ToolCall{
					ID:   tc.ID,
					Type: string(tc.Type),
					Function: FunctionCall{
						Name:      tc.Function.Name,
						Arguments: tc.Function.Arguments,
					},
				})
			}
		}
	}

	return resp
}
