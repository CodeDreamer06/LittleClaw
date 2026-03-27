package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const openAIBaseURL = "https://api.openai.com/v1/chat/completions"

type OpenAIProvider struct {
	apiKey string
	model  string
	base   string
	client *http.Client
}

func NewOpenAIProvider(cfg Config) (Provider, error) {
	if cfg.APIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY is required")
	}
	model := cfg.Model
	if model == "" {
		model = "gpt-4.1-mini"
	}
	return &OpenAIProvider{
		apiKey: cfg.APIKey,
		model:  model,
		base:   firstNonEmpty(cfg.APIBase, openAIBaseURL),
		client: &http.Client{Timeout: 2 * time.Minute},
	}, nil
}

func (p *OpenAIProvider) Name() string {
	return "openai"
}

func (p *OpenAIProvider) DefaultModel() string {
	return p.model
}

type openAIRequest struct {
	Model       string              `json:"model"`
	Messages    []openAIMessage     `json:"messages"`
	Tools       []openAIToolWrapper `json:"tools,omitempty"`
	Temperature float64             `json:"temperature,omitempty"`
}

type openAIMessage struct {
	Role       string               `json:"role"`
	Content    string               `json:"content,omitempty"`
	Name       string               `json:"name,omitempty"`
	ToolCallID string               `json:"tool_call_id,omitempty"`
	ToolCalls  []openAIResponseCall `json:"tool_calls,omitempty"`
}

type openAIToolWrapper struct {
	Type     string       `json:"type"`
	Function openAIToolFn `json:"function"`
}

type openAIToolFn struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Parameters  json.RawMessage `json:"parameters"`
}

type openAIResponse struct {
	Choices []struct {
		Message struct {
			Content   string               `json:"content"`
			ToolCalls []openAIResponseCall `json:"tool_calls"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		TotalTokens      int `json:"total_tokens"`
	} `json:"usage"`
}

type openAIResponseCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

func (p *OpenAIProvider) Stream(ctx context.Context, req CompletionRequest) (<-chan StreamEvent, <-chan error) {
	events := make(chan StreamEvent)
	errs := make(chan error, 1)

	go func() {
		defer close(events)
		defer close(errs)

		payload := openAIRequest{
			Model:       firstNonEmpty(req.Model, p.model),
			Messages:    toOpenAIMessages(req.System, req.Messages),
			Temperature: req.Temperature,
		}
		for _, tool := range req.Tools {
			payload.Tools = append(payload.Tools, openAIToolWrapper{
				Type: "function",
				Function: openAIToolFn{
					Name:        tool.Name,
					Description: tool.Description,
					Parameters:  tool.InputSchema,
				},
			})
		}

		body, err := json.Marshal(payload)
		if err != nil {
			errs <- err
			return
		}

		httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, p.base, bytes.NewReader(body))
		if err != nil {
			errs <- err
			return
		}
		httpReq.Header.Set("Authorization", "Bearer "+p.apiKey)
		httpReq.Header.Set("Content-Type", "application/json")

		resp, err := p.client.Do(httpReq)
		if err != nil {
			errs <- err
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 300 {
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 8*1024))
			errs <- fmt.Errorf("openai request failed: %s", strings.TrimSpace(string(b)))
			return
		}

		var decoded openAIResponse
		if err := json.NewDecoder(resp.Body).Decode(&decoded); err != nil {
			errs <- err
			return
		}
		if len(decoded.Choices) == 0 {
			errs <- fmt.Errorf("openai returned no choices")
			return
		}

		msg := decoded.Choices[0].Message
		if msg.Content != "" {
			for _, chunk := range chunkText(msg.Content, 32) {
				select {
				case <-ctx.Done():
					errs <- ctx.Err()
					return
				case events <- StreamEvent{Kind: EventText, Text: chunk}:
				}
			}
		}
		for _, tc := range msg.ToolCalls {
			call := &ToolCall{
				ID:   tc.ID,
				Name: tc.Function.Name,
			}
			call.Arguments = json.RawMessage(tc.Function.Arguments)
			select {
			case <-ctx.Done():
				errs <- ctx.Err()
				return
			case events <- StreamEvent{Kind: EventToolCall, ToolCall: call}:
			}
		}

		events <- StreamEvent{
			Kind: EventDone,
			Usage: Usage{
				InputTokens:  decoded.Usage.PromptTokens,
				OutputTokens: decoded.Usage.CompletionTokens,
				TotalTokens:  decoded.Usage.TotalTokens,
			},
		}
	}()

	return events, errs
}

func toOpenAIMessages(system string, messages []Message) []openAIMessage {
	out := make([]openAIMessage, 0, len(messages)+1)
	if system != "" {
		out = append(out, openAIMessage{Role: "system", Content: system})
	}
	for _, msg := range messages {
		item := openAIMessage{
			Role:       string(msg.Role),
			Content:    msg.Content,
			Name:       msg.Name,
			ToolCallID: msg.ToolCallID,
		}
		for _, call := range msg.ToolCalls {
			toolCall := openAIResponseCall{ID: call.ID, Type: "function"}
			toolCall.Function.Name = call.Name
			toolCall.Function.Arguments = string(call.Arguments)
			item.ToolCalls = append(item.ToolCalls, toolCall)
		}
		out = append(out, item)
	}
	return out
}

func chunkText(s string, n int) []string {
	if len(s) <= n {
		return []string{s}
	}
	var out []string
	for len(s) > n {
		out = append(out, s[:n])
		s = s[n:]
	}
	if s != "" {
		out = append(out, s)
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
