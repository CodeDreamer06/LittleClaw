package command

import "testing"

func TestParsePrompt(t *testing.T) {
	parsed, err := Parse("build the thing")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if parsed.Kind != KindPrompt {
		t.Fatalf("expected prompt, got %s", parsed.Kind)
	}
	if parsed.Arg != "build the thing" {
		t.Fatalf("unexpected arg: %q", parsed.Arg)
	}
}

func TestParseCommand(t *testing.T) {
	parsed, err := Parse("/switch session-123")
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	if parsed.Kind != KindSwitch {
		t.Fatalf("expected switch, got %s", parsed.Kind)
	}
	if parsed.Arg != "session-123" {
		t.Fatalf("unexpected arg: %q", parsed.Arg)
	}
}

func TestParseUnknown(t *testing.T) {
	if _, err := Parse("/mystery"); err == nil {
		t.Fatal("expected error for unknown command")
	}
}
