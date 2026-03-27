package session

import (
	"testing"

	"littleclaw/internal/provider"
)

func TestSaveLoadAndCompact(t *testing.T) {
	store, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore returned error: %v", err)
	}

	sess := New("/tmp", "openai", "gpt-4.1-mini")
	sess.Messages = []provider.Message{
		{Role: provider.RoleUser, Content: "hello"},
		{Role: provider.RoleAssistant, Content: "hi"},
		{Role: provider.RoleUser, Content: "build something"},
		{Role: provider.RoleAssistant, Content: "done"},
	}

	if err := store.Save(sess); err != nil {
		t.Fatalf("Save returned error: %v", err)
	}

	loaded, err := store.Load(sess.ID)
	if err != nil {
		t.Fatalf("Load returned error: %v", err)
	}
	if len(loaded.Messages) != 4 {
		t.Fatalf("expected 4 messages, got %d", len(loaded.Messages))
	}

	if err := store.Compact(&loaded, func(messages []provider.Message) string {
		return "summary block"
	}); err != nil {
		t.Fatalf("Compact returned error: %v", err)
	}
	if !loaded.Compacted {
		t.Fatal("expected session to be compacted")
	}
	if len(loaded.Summaries) != 1 {
		t.Fatalf("expected 1 summary, got %d", len(loaded.Summaries))
	}
	if len(loaded.Messages) != 3 {
		t.Fatalf("expected compacted messages to be 3, got %d", len(loaded.Messages))
	}
}
