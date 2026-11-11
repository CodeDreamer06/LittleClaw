# LittleClaw 🐾

> *A fast, terminal-native AI companion that feels like it's right there with you in the shell*

When you spend hours in the terminal, you deserve an AI that feels like a natural extension of your workflow—not some clunky web interface fighting for your attention. LittleClaw is built for macOS power users who want their AI close, fast, and resumable. 💻✨

This is **v1**—a strong foundation that's already useful, with architecture designed to evolve into a true background daemon someday. Think of it as your terminal companion growing up alongside you. 🌱

---

## ✨ What Makes LittleClaw Feel Different

Most AI tools feel like *chatbots in a browser window*. LittleClaw feels like *thinking with your terminal*:

- **🖥️ Terminal-first, not browser-first** — It lives where you already are
- **⌨️ Keyboard-driven & streaming** — No mouse gymnastics required  
- **⚡ Low-friction** — Jump back into any conversation instantly
- **🔧 Built to extend** — New providers and tools feel natural to add
- **🎯 Solo operator optimized** — Works directly in your local machine context

---

## 🎬 Current State: What You Can Do Today

LittleClaw is already very capable! Here's what's waiting for you:

### The Experience 💫
- **🫧 Bubble Tea + Lip Gloss TUI** — Warmer pastel UI, stronger panels, cute status surfaces, and an in-app settings drawer
- **💬 Slash commands** — `/new`, `/compact`, `/sessions`, `/switch`, `/model`, `/provider`, `/settings`, `/apikey`, `/baseurl`, `/cwd`, `/tools`, `/help`, `/clear`, `/exit`
- **🔄 Resumable conversations** — Pick up exactly where you left off
- **🗂️ Persisted sessions** — Everything saved to disk, never lost
- **🧠 Session summaries** — Compact long conversations automatically

### Smart Execution 🛠️
- **🤖 Autonomous tools** — Shell, search, file reads/writes/appends, mkdir, cwd, directory listing
- **🔌 Provider abstraction** — OpenAI implementation with configurable API key and base URL saved from inside the TUI
- **⏸️ Interrupt anytime** — `ctrl+c` when you need to pause or pivot

### Developer Happiness 🧑‍💻
- **✅ Solid test coverage** — Commands, sessions, tools, and runtime loops all tested
- **📦 CLI modes** — `chat`, `resume`, `sessions` for different workflows

---

## 🔮 What's Coming Next

The future is exciting:

- **👻 True background daemon** — Detach and attach, like a friendly ghost
- **🧠 Richer long-term memory** — Your context, amplified
- **📝 Diff-aware edit previews** — See changes before they happen
- **🌐 More providers** — Anthropic, Ollama, and beyond
- **⏰ Recurring automation/jobs** — Set it and trust it
- **🔌 Plugin SDK** — Build your own tools and providers

---

## 🏗️ Project Structure

For coding agents and curious humans, here's where everything lives:

```
littleclaw/
├── cmd/claw/             # 🚪 Primary CLI entrypoint
├── cmd/littleclaw/       # ↩️ Compatibility alias
├── internal/
│   ├── agent/             # 🧠 Agent runtime and tool loop (the brain)
│   ├── command/           # ⌨️ Slash command parsing (interpreter)
│   ├── config/            # ⚙️ Config loading and defaults (settings)
│   ├── provider/          # 🔌 Provider interfaces and OpenAI impl (communication)
│   ├── session/           # 💾 Session persistence and compaction (memory)
│   ├── tools/             # 🛠️ Shell/filesystem tools (hands)
│   └── tui/               # 🎨 Bubble Tea interface (face)
```

---

## 🚀 Getting Started

### Requirements 📋

- **🍎 macOS** (or another Unix-like terminal environment)
- **🐹 Go `1.26.1`** toolchain
- **🔑 Provider credentials configured inside the TUI** or via config JSON

The module uses:
- `go 1.25.0`
- `toolchain go1.26.1`

(These match the latest stable as of March 27, 2026)

### Install 🚀

Homebrew — macOS and Linux:

```bash
brew install Abhinav-Prabhakar/tap/littleclaw
```

Windows:

```powershell
winget install AbhinavPrabhakar.LittleClaw
```

Or with Scoop:

```powershell
scoop bucket add abhinav https://github.com/Abhinav-Prabhakar/ScoopBucket
scoop install littleclaw
```

Prebuilt archives for macOS, Linux, and Windows are on the [Releases page](https://github.com/Abhinav-Prabhakar/LittleClaw/releases). They include `claw` and the `littleclaw` compatibility alias.

### Quick Start ⚡

From source:

```bash
git clone https://github.com/Abhinav-Prabhakar/LittleClaw.git
cd LittleClaw

# Launch! 🚀
go run ./cmd/claw
```

Then inside the TUI:

```text
/provider openai
/apikey <your-key>
/baseurl https://api.openai.com/v1/chat/completions
```

### Build Binary 🏗️

```bash
go build -o claw ./cmd/claw
```

Compatibility alias:

```bash
go build -o littleclaw ./cmd/littleclaw
```

---

## 🎮 Commands Reference

### CLI Modes 🌟

```bash
claw                      # Start fresh ✨
claw chat                 # Same as above 💬
claw resume <id>          # Continue previous 🔄
claw sessions             # See all conversations 📋
```

`littleclaw` still works as a compatibility command, but `claw` is now the primary one.

### Slash Commands (Inside TUI) ⚡

```text
/new           🆕  Fresh conversation
/compact      🗜️  Summarize older turns
/sessions     📋  List all sessions
/switch <id>  🔄  Jump to session
/model <name> 🧠  Change AI model
/provider <n> 🔌  Switch provider
/settings     ⚙️  Toggle provider studio
/apikey <k>   🔑  Save API key for current provider
/baseurl <u>  🌐  Save API base URL for current provider
/cwd <path>   📁  Change working dir
/tools        🛠️  See available tools
/help         ❓  Get help
/clear        🧹  Clear screen
/exit         👋  Say goodbye
```

### Keyboard Shortcuts 🎹

```text
ctrl+n    🆕  New conversation
ctrl+l    🗜️  Compact conversation
ctrl+p    ⚙️  Toggle settings studio
ctrl+c    ⏹️  Interrupt work (or quit)
tab       ❓  Toggle help panel
enter     ⬆️  Submit prompt
```

---

## 🧩 How It Works

1. **💬 You speak** — TUI accepts your prompt or slash command
2. **📝 We remember** — Normal prompts append to active session
3. **🚀 AI thinks** — Agent sends conversation + tool schemas to provider
4. **🛠️ Action time** — Model emits tool calls → LittleClaw executes
5. **📊 Results return** — Tool outputs feed back into conversation
6. **🔄 Continue** — Provider called again until turn completes
7. **💾 Save state** — Sessions written to disk for resumption

### 🗜️ Compaction Magic
- `/compact` creates a summary of older turns
- **Full history preserved** on disk
- **Live context shrinks** — cheaper, faster future turns!

---

## 💾 Storage

LittleClaw lives in your user config directory:

```
~/Library/Application Support/littleclaw/
```

**What's inside:**
- `config.json` — Your app settings ⚙️
- `sessions/*.json` — Every conversation, transcript, events, usage, summaries 💭

---

## 🔌 Providers

**Currently supported:**
- `openai` — The smart one 🧠
- `fallback` — Offline mode when you need it 🌙

Each provider profile can now carry:
- API key
- custom API base URL
- default model

**Adding more:** Implement the `Provider` interface in `internal/provider`, then give it a config profile entry and a TUI-facing command path.

---

## 🛠️ Tools

LittleClaw comes with built-in capabilities:

- `shell` — Run commands in your environment ⚡
- `pwd` — Show the session working directory 📍
- `read_file` — Peek at files 👁️
- `write_file` — Create or overwrite ✍️
- `append_file` — Add content to existing files 🧵
- `list_files` — Browse directories 📂
- `search_files` — Search project contents quickly 🔎
- `make_dir` — Create directory trees 🗃️

**Safety model:** These run autonomously by default (v1). But you're never flying blind:
- ✅ Executions show in activity panel
- ⏸️ `ctrl+c` interrupts anytime

---

## ✅ Testing

```bash
go test ./...
```

**What's covered:**
- ✅ Command parsing
- ✅ Session save/load/compact
- ✅ Shell tool (success + timeout)
- ✅ Agent runtime tool-call loop
- ✅ Mocked provider interactions

---

## 🎨 Design Philosophy

### Why Bubble Tea? 🫧
- Mature Go-native TUI stack
- Beautiful layout primitives
- Reliable terminal rendering

### Why Process-Local v1? 🌱
- Simpler initial runtime
- Easier to debug and iterate
- Architecture still supports future service split

### Why OpenAI First? 🎯
- One strong reference keeps abstraction honest
- Avoids overbuilding for hypothetical differences

---

## 📈 Progress Log

### ✨ Recently Completed
- ✅ Git initialized and module created
- ✅ Go `1.26.1` toolchain aligned
- ✅ Core runtime built
- ✅ Provider layer + OpenAI implementation
- ✅ `claw` promoted as the primary binary
- ✅ richer built-in tools added
- ✅ provider API key/base URL now configurable from inside the TUI
- ✅ TUI visual pass with a more playful, pastel layout
- ✅ tests added for config defaults and custom provider base URLs
- ✅ TUI reworked again with a darker opencode-inspired operator layout and denser right rail
- ✅ helper tests added for sidebar-derived file state and key masking

### 🔜 Highest-Value Remaining Work
- daemon mode for true 24/7 background execution
- more provider implementations
- long-term memory across sessions
- diff-aware edit review before writes
- plugin/automation system
- ✅ Session store with persistence
- ✅ TUI with Bubble Tea
- ✅ CLI resume/list flows
- ✅ Baseline test coverage

### 🎯 Next Milestones
- [ ] True streaming Responses API integration
- [ ] Patch/diff-aware edit tools
- [ ] Searchable session picker in TUI
- [ ] Daemon mode with background jobs
- [ ] macOS notifications
- [ ] Richer theme customization

---

## 🔮 Future Work Notes

For future contributors (or future you!):

**High-leverage changes:**
- Split runtime behind transport → daemon/client shared logic
- Enrich tool metadata and error surfaces
- Session title generation and project memory
- Replace fallback with explicit onboarding UI
- Improve command palette and session switching UX

---

## 📜 License

No license yet — figure out how you want to share LittleClaw with the world! 🌍

---

<p align="center">
  <i>Made with 💻 and 🧡 for terminal dwellers everywhere</i>
</p>
