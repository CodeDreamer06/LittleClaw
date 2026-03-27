package agent

import (
	"context"
	"testing"

	"littleclaw/internal/provider"
	"littleclaw/internal/session"
	"littleclaw/internal/tools"
)

type mockProvider struct {
	turn int
}

func (m *mockProvider) Name() string         { return "mock" }
func (m *mockProvider) DefaultModel() string { return "mock-1" }

func (m *mockProvider) Stream(_ context.Context, req provider.CompletionRequest) (<-chan provider.StreamEvent, <-chan error) {
	events := make(chan provider.StreamEvent, 4)
	errs := make(chan error, 1)
	switch m.turn {
	case 0:
		events <- provider.StreamEvent{
			Kind: provider.EventToolCall,
			ToolCall: &provider.ToolCall{
				ID:        "tool-1",
				Name:      "shell",
				Arguments: ToolPayload("shell", map[string]any{"command": "printf 'done'"}),
			},
		}
		events <- provider.StreamEvent{Kind: provider.EventDone}
	default:
		if len(req.Messages) == 0 {
			panic("expected messages")
		}
		events <- provider.StreamEvent{Kind: provider.EventText, Text: "Finished successfully."}
		events <- provider.StreamEvent{Kind: provider.EventDone}
	}
	m.turn++
	close(events)
	close(errs)
	return events, errs
}

func TestRuntimeRunTurn(t *testing.T) {
	store, err := session.NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore returned error: %v", err)
	}
	registry := tools.NewRegistry(tools.Builtins()...)
	rt := NewRuntime(&mockProvider{}, registry, store, t.TempDir(), 5)

	sess := session.New(t.TempDir(), "mock", "mock-1")
	var all []Event
	for event := range rt.RunTurn(context.Background(), &sess, "run a command") {
		all = append(all, event)
	}

	if len(all) == 0 {
		t.Fatal("expected runtime events")
	}
	if len(sess.Messages) < 4 {
		t.Fatalf("expected tool loop messages, got %d", len(sess.Messages))
	}
	if sess.Messages[len(sess.Messages)-1].Role != provider.RoleAssistant {
		t.Fatalf("expected final assistant message, got %s", sess.Messages[len(sess.Messages)-1].Role)
	}
}
