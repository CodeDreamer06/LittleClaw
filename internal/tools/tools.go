package tools

import (
	"context"
	"encoding/json"
	"fmt"
)

type ToolResult struct {
	OK      bool   `json:"ok"`
	Output  string `json:"output"`
	Meta    any    `json:"meta,omitempty"`
	Command string `json:"command,omitempty"`
}

type Tool interface {
	Name() string
	Description() string
	Schema() json.RawMessage
	Run(context.Context, json.RawMessage, *Runtime) (ToolResult, error)
}

type Runtime struct {
	CWD            string
	DefaultTimeout int
}

type Registry struct {
	tools map[string]Tool
}

func NewRegistry(items ...Tool) *Registry {
	r := &Registry{tools: map[string]Tool{}}
	for _, item := range items {
		r.Register(item)
	}
	return r
}

func (r *Registry) Register(tool Tool) {
	r.tools[tool.Name()] = tool
}

func (r *Registry) Get(name string) (Tool, bool) {
	tool, ok := r.tools[name]
	return tool, ok
}

func (r *Registry) Definitions() []ToolDefinition {
	out := make([]ToolDefinition, 0, len(r.tools))
	for _, tool := range r.tools {
		out = append(out, ToolDefinition{
			Name:        tool.Name(),
			Description: tool.Description(),
			InputSchema: tool.Schema(),
		})
	}
	return out
}

type ToolDefinition struct {
	Name        string
	Description string
	InputSchema json.RawMessage
}

func MarshalResult(result ToolResult) string {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"ok":false,"output":"%s"}`, err.Error())
	}
	return string(data)
}
