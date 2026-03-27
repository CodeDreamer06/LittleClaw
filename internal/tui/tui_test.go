package tui

import (
	"testing"
	"time"

	"littleclaw/internal/session"
)

func TestModifiedFilesFromEvents(t *testing.T) {
	events := []session.Event{
		{Kind: "tool", Body: `{"ok":true,"output":"wrote /tmp/alpha.txt"}`, Timestamp: time.Now()},
		{Kind: "tool", Body: `{"ok":true,"output":"created /tmp/build"}`, Timestamp: time.Now()},
		{Kind: "tool", Body: `{"ok":true,"output":"appended 12 bytes to /tmp/alpha.txt"}`, Timestamp: time.Now()},
	}

	files := modifiedFilesFromEvents(events)
	if len(files) < 2 {
		t.Fatalf("expected at least two file entries, got %#v", files)
	}
}

func TestMaskedKey(t *testing.T) {
	value := maskedKey("sk-test-secret-1234")
	if value == "" || value == "sk-test-secret-1234" {
		t.Fatalf("expected masked value, got %q", value)
	}
}
