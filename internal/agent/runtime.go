package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"littleclaw/internal/provider"
	"littleclaw/internal/session"
	"littleclaw/internal/tools"
)

const systemPrompt = `You are LittleClaw, a fast terminal-native AI agent for macOS power users.
Be concise, competent, and action-oriented.
Use available tools whenever they help complete the user's request.
When you use tools, explain what you learned or changed after results come back.
`

type EventType string

const (
	EventAssistantChunk EventType = "assistant_chunk"
	EventToolStarted    EventType = "tool_started"
	EventToolFinished   EventType = "tool_finished"
	EventSessionUpdated EventType = "session_updated"
	EventCompactDone    EventType = "compact_done"
	EventError          EventType = "error"
	EventStatus         EventType = "status"
)

type Event struct {
	Type    EventType
	Message string
	Tool    string
	Body    string
	Usage   provider.Usage
}

type Runtime struct {
	provider provider.Provider
	tools    *tools.Registry
	store    *session.Store
	rt       *tools.Runtime

	mu     sync.Mutex
	cancel context.CancelFunc
}

func NewRuntime(p provider.Provider, registry *tools.Registry, store *session.Store, cwd string, timeout int) *Runtime {
	return &Runtime{
		provider: p,
		tools:    registry,
		store:    store,
		rt: &tools.Runtime{
			CWD:            cwd,
			DefaultTimeout: timeout,
		},
	}
}

func (r *Runtime) SetCWD(cwd string) {
	r.rt.CWD = cwd
}

func (r *Runtime) Interrupt() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.cancel != nil {
		r.cancel()
	}
}

func (r *Runtime) RunTurn(ctx context.Context, sess *session.Session, input string) <-chan Event {
	ch := make(chan Event, 32)
	go func() {
		defer close(ch)

		sess.Messages = append(sess.Messages, provider.Message{Role: provider.RoleUser, Content: input})
		if sess.Title == "New mission" {
			title := strings.TrimSpace(input)
			if len(title) > 48 {
				title = strings.TrimSpace(title[:48]) + "…"
			}
			if title != "" {
				sess.Title = title
			}
		}
		sess.Events = append(sess.Events, session.Event{
			Kind:      "user",
			Label:     "User prompt",
			Body:      input,
			Timestamp: time.Now(),
		})
		ch <- Event{Type: EventSessionUpdated, Message: "prompt saved"}

		for step := 0; step < 6; step++ {
			runCtx, cancel := context.WithCancel(ctx)
			r.mu.Lock()
			r.cancel = cancel
			r.mu.Unlock()

			events, errs := r.provider.Stream(runCtx, CompletionRequest(sess, r.tools))
			var assistant strings.Builder
			var calls []*provider.ToolCall
			done := false

			for !done {
				select {
				case <-runCtx.Done():
					ch <- Event{Type: EventError, Message: runCtx.Err().Error()}
					cancel()
					return
				case err, ok := <-errs:
					if ok && err != nil {
						ch <- Event{Type: EventError, Message: err.Error()}
						cancel()
						return
					}
				case event, ok := <-events:
					if !ok {
						done = true
						continue
					}
					switch event.Kind {
					case provider.EventText:
						assistant.WriteString(event.Text)
						ch <- Event{Type: EventAssistantChunk, Body: event.Text}
					case provider.EventToolCall:
						calls = append(calls, event.ToolCall)
					case provider.EventDone:
						sess.TokenUsage.InputTokens += event.Usage.InputTokens
						sess.TokenUsage.OutputTokens += event.Usage.OutputTokens
						sess.TokenUsage.TotalTokens += event.Usage.TotalTokens
					}
				}
			}

			cancel()
			text := strings.TrimSpace(assistant.String())
			if text != "" || len(calls) > 0 {
				message := provider.Message{Role: provider.RoleAssistant, Content: text}
				for _, call := range calls {
					message.ToolCalls = append(message.ToolCalls, *call)
				}
				sess.Messages = append(sess.Messages, message)
				sess.Events = append(sess.Events, session.Event{
					Kind:      "assistant",
					Label:     "Assistant response",
					Body:      text,
					Timestamp: time.Now(),
				})
			}

			if len(calls) == 0 {
				_ = r.store.Save(*sess)
				ch <- Event{Type: EventSessionUpdated, Message: "session saved", Usage: sess.TokenUsage}
				return
			}

			for _, call := range calls {
				ch <- Event{Type: EventToolStarted, Tool: call.Name, Message: "running"}
				result, err := r.runTool(ctx, call)
				if err != nil {
					ch <- Event{Type: EventError, Tool: call.Name, Message: err.Error()}
					return
				}
				body := tools.MarshalResult(result)
				sess.Messages = append(sess.Messages, provider.Message{
					Role:       provider.RoleTool,
					Content:    body,
					Name:       call.Name,
					ToolCallID: call.ID,
				})
				sess.Events = append(sess.Events, session.Event{
					Kind:      "tool",
					Label:     call.Name,
					Body:      body,
					Timestamp: time.Now(),
				})
				ch <- Event{Type: EventToolFinished, Tool: call.Name, Body: body}
			}
		}

		ch <- Event{Type: EventError, Message: "max tool loop depth reached"}
	}()
	return ch
}

func (r *Runtime) Compact(sess *session.Session) error {
	return r.store.Compact(sess, func(messages []provider.Message) string {
		var b strings.Builder
		for _, msg := range messages {
			line := fmt.Sprintf("[%s] %s\n", msg.Role, strings.TrimSpace(msg.Content))
			if b.Len()+len(line) > 1500 {
				break
			}
			b.WriteString(line)
		}
		return strings.TrimSpace(b.String())
	})
}

func (r *Runtime) runTool(ctx context.Context, call *provider.ToolCall) (tools.ToolResult, error) {
	tool, ok := r.tools.Get(call.Name)
	if !ok {
		return tools.ToolResult{}, fmt.Errorf("unknown tool: %s", call.Name)
	}
	return tool.Run(ctx, call.Arguments, r.rt)
}

func CompletionRequest(sess *session.Session, registry *tools.Registry) provider.CompletionRequest {
	toolDefs := registry.Definitions()
	toolsOut := make([]provider.ToolDefinition, 0, len(toolDefs))
	for _, def := range toolDefs {
		toolsOut = append(toolsOut, provider.ToolDefinition{
			Name:        def.Name,
			Description: def.Description,
			InputSchema: def.InputSchema,
		})
	}
	return provider.CompletionRequest{
		Model:       sess.Model,
		System:      systemPrompt,
		Messages:    append([]provider.Message(nil), sess.Messages...),
		Tools:       toolsOut,
		Temperature: 0.2,
	}
}

func ToolPayload(name string, args any) json.RawMessage {
	data, _ := json.Marshal(args)
	return data
}
