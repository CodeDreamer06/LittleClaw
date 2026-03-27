# LittleClaw

LittleClaw is a fast, terminal-native AI agent for macOS power users. It runs as an interactive full-screen TUI, keeps resumable conversations on disk, can execute shell and filesystem actions, and is structured so the runtime can later evolve into a true background daemon.

The current implementation is a strong v1 foundation:
- Bubble Tea + Lip Gloss TUI with a split chat/activity layout
- slash commands like `/new`, `/compact`, `/sessions`, `/switch`, `/model`, `/provider`, `/cwd`, `/tools`, `/help`, `/clear`, and `/exit`
- provider abstraction with an OpenAI implementation and offline fallback mode
- autonomous tool execution for shell, file reads, file writes, and directory listing
- persisted sessions with summaries/compaction
- resumable chat history and CLI session listing
- test coverage for command parsing, session persistence/compaction, tool execution, and runtime tool loops

## Why LittleClaw

LittleClaw is meant to feel faster and more alive than the usual “chat wrapped in a terminal” experience:
- terminal-first instead of browser-first
- keyboard-driven, streaming, and low-friction
- easy to extend with new providers and tools
- optimized for a solo operator working directly in their local machine context

## Current Status

Implemented now:
- local-first runtime process
- session persistence under the user config directory
- OpenAI provider wiring
- TUI shell with activity log and shortcuts
- tool execution loop
- compaction flow
- CLI modes for `chat`, `resume`, and `sessions`

Planned next:
- true background daemon and attach/detach client
- richer long-term memory
- diff-aware edit previews
- more providers like Anthropic and Ollama
- recurring automation/jobs
- plugin SDK for tools/providers

## Project Structure

```text
cmd/littleclaw        CLI entrypoint
internal/agent        Agent runtime and tool loop
internal/command      Slash command parsing
internal/config       Config loading and defaults
internal/provider     Provider interfaces and OpenAI implementation
internal/session      Session persistence and compaction
internal/tools        Shell/filesystem tools
internal/tui          Bubble Tea interface
```

## Requirements

- macOS or another Unix-like terminal environment
- Go `1.26.1` toolchain available
- `OPENAI_API_KEY` set to use the OpenAI provider

The module is configured with:
- `go 1.25.0`
- `toolchain go1.26.1`

That matches the currently installed toolchain on this machine and the latest stable patch release listed by the official Go release history as of March 27, 2026.

## Setup

```bash
git clone <your-repo-url> littleclaw
cd littleclaw
export OPENAI_API_KEY=your_key_here
go run ./cmd/littleclaw
```

Build a binary:

```bash
go build -o littleclaw ./cmd/littleclaw
```

## Commands

CLI modes:

```bash
littleclaw
littleclaw chat
littleclaw resume <session-id>
littleclaw sessions
```

Slash commands inside the TUI:

```text
/new
/compact
/sessions
/switch <id>
/model <name>
/provider <name>
/cwd <path>
/tools
/help
/clear
/exit
```

Keyboard shortcuts:

```text
ctrl+n   new conversation
ctrl+l   compact conversation
ctrl+c   interrupt current work, or quit if idle
tab      toggle help panel
enter    submit prompt
```

## How It Works

1. The TUI accepts a prompt or slash command.
2. Normal prompts are appended to the active session.
3. The agent runtime sends the current conversation and tool schemas to the selected provider.
4. If the model emits tool calls, LittleClaw executes them sequentially.
5. Tool outputs are written back into the conversation as tool messages.
6. The provider is called again until the turn completes.
7. Sessions are saved to disk so they can be resumed later.

Compaction behavior:
- `/compact` summarizes older turns into a summary block
- full history remains in the session file on disk
- the live context becomes smaller and cheaper for later turns

## Storage

By default LittleClaw stores config and sessions under the user config directory:

```text
~/Library/Application Support/littleclaw/
```

With the current implementation:
- `config.json` stores the app config
- `sessions/*.json` stores session transcripts, events, usage, and summaries

## Providers

Current provider support:
- `openai`
- `fallback` (automatic offline fallback when OpenAI credentials are missing)

The provider layer is intentionally pluggable. To add another provider, implement the `Provider` interface in `internal/provider`.

## Tools

Built-in tools today:
- `shell`
- `read_file`
- `write_file`
- `list_files`

These tools run with full autonomy by default. There is no approval gate in v1. The safety model right now is visibility plus interruption:
- tool executions are shown in the activity panel
- long-running work can be interrupted with `ctrl+c`

## Testing

Run the full test suite:

```bash
go test ./...
```

The current tests cover:
- command parsing
- session save/load/compact
- shell tool success and timeout
- agent runtime tool-call loop with a mocked provider

## Design Notes

Why Bubble Tea:
- mature Go-native TUI stack
- good layout primitives
- reliable terminal rendering model

Why process-local v1 instead of daemon-first:
- simpler initial runtime
- easier debugging
- stable architecture still preserved for a later service split

Why OpenAI first:
- one strong reference provider keeps the abstraction honest
- avoids overbuilding for provider-specific differences too early

## Progress Log

Completed in this iteration:
- initialized Git and project module
- aligned the module toolchain to Go `1.26.1`
- built the core runtime, provider layer, session store, and TUI
- added CLI resume/list flows
- added baseline tests

Recommended next milestones:
- add true streaming Responses API integration
- add patch/diff-aware edit tools
- add searchable session picker in the TUI
- add daemon mode with background jobs
- add macOS notifications and richer theme customization

## Notes For Future Work

If you come back to this later, the highest-leverage next changes are:
- split the runtime behind a transport so a daemon and client can share logic
- enrich tool metadata and error surfaces
- add session title generation and project memory
- replace the fallback provider with more explicit onboarding UI
- improve command palette and session switching UX

## License

No license has been added yet.
