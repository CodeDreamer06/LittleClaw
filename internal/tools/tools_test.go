package tools

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestShellTool(t *testing.T) {
	tool := ShellTool{}
	args := json.RawMessage(`{"command":"printf 'hello'"}`)
	result, err := tool.Run(context.Background(), args, &Runtime{CWD: t.TempDir(), DefaultTimeout: 5})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if !result.OK {
		t.Fatalf("expected success, got %#v", result)
	}
	if strings.TrimSpace(result.Output) != "hello" {
		t.Fatalf("unexpected output: %q", result.Output)
	}
}

func TestShellToolTimeout(t *testing.T) {
	tool := ShellTool{}
	args := json.RawMessage(`{"command":"sleep 2","timeout_sec":1}`)
	result, err := tool.Run(context.Background(), args, &Runtime{CWD: t.TempDir(), DefaultTimeout: 5})
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if result.OK {
		t.Fatalf("expected failure result, got %#v", result)
	}
}
