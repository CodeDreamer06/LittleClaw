package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

func Builtins() []Tool {
	return []Tool{
		ShellTool{},
		ReadFileTool{},
		WriteFileTool{},
		ListFilesTool{},
	}
}

type ShellTool struct{}

func (ShellTool) Name() string { return "shell" }
func (ShellTool) Description() string {
	return "Run a shell command in the current working directory and capture stdout, stderr, and exit status."
}
func (ShellTool) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"command":{"type":"string"},"timeout_sec":{"type":"integer"}},"required":["command"]}`)
}
func (ShellTool) Run(ctx context.Context, raw json.RawMessage, rt *Runtime) (ToolResult, error) {
	var args struct {
		Command    string `json:"command"`
		TimeoutSec int    `json:"timeout_sec"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return ToolResult{}, err
	}
	timeout := time.Duration(rt.DefaultTimeout) * time.Second
	if args.TimeoutSec > 0 {
		timeout = time.Duration(args.TimeoutSec) * time.Second
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(cctx, "/bin/zsh", "-lc", args.Command)
	cmd.Dir = rt.CWD
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	output := strings.TrimSpace(stdout.String())
	errOut := strings.TrimSpace(stderr.String())
	combined := strings.TrimSpace(strings.Join([]string{output, errOut}, "\n"))
	if cctx.Err() == context.DeadlineExceeded {
		return ToolResult{OK: false, Output: "command timed out", Command: args.Command}, cctx.Err()
	}
	if err != nil {
		return ToolResult{
			OK:      false,
			Output:  combined,
			Command: args.Command,
			Meta: map[string]any{
				"error": err.Error(),
			},
		}, nil
	}
	return ToolResult{OK: true, Output: combined, Command: args.Command}, nil
}

type ReadFileTool struct{}

func (ReadFileTool) Name() string        { return "read_file" }
func (ReadFileTool) Description() string { return "Read a text file from the current workspace." }
func (ReadFileTool) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}},"required":["path"]}`)
}
func (ReadFileTool) Run(_ context.Context, raw json.RawMessage, rt *Runtime) (ToolResult, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return ToolResult{}, err
	}
	target := clean(rt.CWD, args.Path)
	data, err := os.ReadFile(target)
	if err != nil {
		return ToolResult{OK: false, Output: err.Error()}, nil
	}
	return ToolResult{OK: true, Output: string(data)}, nil
}

type WriteFileTool struct{}

func (WriteFileTool) Name() string { return "write_file" }
func (WriteFileTool) Description() string {
	return "Write or overwrite a text file in the current workspace."
}
func (WriteFileTool) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"},"content":{"type":"string"}},"required":["path","content"]}`)
}
func (WriteFileTool) Run(_ context.Context, raw json.RawMessage, rt *Runtime) (ToolResult, error) {
	var args struct {
		Path    string `json:"path"`
		Content string `json:"content"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return ToolResult{}, err
	}
	target := clean(rt.CWD, args.Path)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return ToolResult{}, err
	}
	if err := os.WriteFile(target, []byte(args.Content), 0o644); err != nil {
		return ToolResult{OK: false, Output: err.Error()}, nil
	}
	return ToolResult{OK: true, Output: fmt.Sprintf("wrote %s", target)}, nil
}

type ListFilesTool struct{}

func (ListFilesTool) Name() string        { return "list_files" }
func (ListFilesTool) Description() string { return "List files in a directory." }
func (ListFilesTool) Schema() json.RawMessage {
	return json.RawMessage(`{"type":"object","properties":{"path":{"type":"string"}}}`)
}
func (ListFilesTool) Run(_ context.Context, raw json.RawMessage, rt *Runtime) (ToolResult, error) {
	var args struct {
		Path string `json:"path"`
	}
	if err := json.Unmarshal(raw, &args); err != nil {
		return ToolResult{}, err
	}
	base := rt.CWD
	if args.Path != "" {
		base = clean(rt.CWD, args.Path)
	}
	items, err := os.ReadDir(base)
	if err != nil {
		return ToolResult{OK: false, Output: err.Error()}, nil
	}
	lines := make([]string, 0, len(items))
	for _, item := range items {
		name := item.Name()
		if item.IsDir() {
			name += "/"
		}
		lines = append(lines, name)
	}
	return ToolResult{OK: true, Output: strings.Join(lines, "\n")}, nil
}

func clean(base, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(base, path)
}
