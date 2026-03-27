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

func TestAppendAndSearchTools(t *testing.T) {
	rt := &Runtime{CWD: t.TempDir(), DefaultTimeout: 5}

	write := WriteFileTool{}
	_, err := write.Run(context.Background(), json.RawMessage(`{"path":"notes.txt","content":"alpha\n"}`), rt)
	if err != nil {
		t.Fatalf("write.Run returned error: %v", err)
	}

	appendTool := AppendFileTool{}
	_, err = appendTool.Run(context.Background(), json.RawMessage(`{"path":"notes.txt","content":"beta keyword\n"}`), rt)
	if err != nil {
		t.Fatalf("append.Run returned error: %v", err)
	}

	search := SearchFilesTool{}
	result, err := search.Run(context.Background(), json.RawMessage(`{"pattern":"keyword"}`), rt)
	if err != nil {
		t.Fatalf("search.Run returned error: %v", err)
	}
	if !strings.Contains(result.Output, "notes.txt") {
		t.Fatalf("expected search result to mention notes.txt, got %q", result.Output)
	}
}
