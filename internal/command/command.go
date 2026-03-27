package command

import (
	"fmt"
	"strings"
)

type Kind string

const (
	KindPrompt   Kind = "prompt"
	KindNew      Kind = "new"
	KindCompact  Kind = "compact"
	KindSessions Kind = "sessions"
	KindSwitch   Kind = "switch"
	KindModel    Kind = "model"
	KindProvider Kind = "provider"
	KindCWD      Kind = "cwd"
	KindTools    Kind = "tools"
	KindHelp     Kind = "help"
	KindClear    Kind = "clear"
	KindExit     Kind = "exit"
)

type Parsed struct {
	Kind Kind
	Arg  string
	Raw  string
}

func Parse(input string) (Parsed, error) {
	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return Parsed{}, fmt.Errorf("empty input")
	}
	if !strings.HasPrefix(trimmed, "/") {
		return Parsed{Kind: KindPrompt, Arg: trimmed, Raw: input}, nil
	}
	parts := strings.Fields(trimmed)
	name := strings.TrimPrefix(parts[0], "/")
	arg := ""
	if len(parts) > 1 {
		arg = strings.TrimSpace(strings.Join(parts[1:], " "))
	}
	switch Kind(name) {
	case KindNew, KindCompact, KindSessions, KindSwitch, KindModel, KindProvider, KindCWD, KindTools, KindHelp, KindClear, KindExit:
		return Parsed{Kind: Kind(name), Arg: arg, Raw: input}, nil
	default:
		return Parsed{}, fmt.Errorf("unknown command: %s", name)
	}
}

func HelpText() string {
	return strings.Join([]string{
		"/new - start a fresh conversation",
		"/compact - summarize older context",
		"/sessions - list saved sessions",
		"/switch <id> - switch to another session",
		"/model <name> - change model for current session",
		"/provider <name> - switch provider (restart required if credentials differ)",
		"/cwd <path> - change working directory",
		"/tools - list enabled tools",
		"/clear - clear the visible transcript",
		"/exit - quit",
	}, "\n")
}
