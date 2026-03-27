package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"littleclaw/internal/agent"
	"littleclaw/internal/command"
	"littleclaw/internal/config"
	"littleclaw/internal/provider"
	"littleclaw/internal/session"
	"littleclaw/internal/tools"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type agentEventMsg struct {
	event agent.Event
}

type agentDoneMsg struct{}

type model struct {
	cfg        config.Config
	store      *session.Store
	providers  *provider.Registry
	provider   provider.Provider
	toolReg    *tools.Registry
	runtime    *agent.Runtime
	session    session.Session
	textarea   textarea.Model
	viewport   viewport.Model
	width      int
	height     int
	feed       []string
	activity   []string
	helpOpen   bool
	busy       bool
	eventCh    <-chan agent.Event
	status     string
	statusLine string
}

var (
	appBG         = lipgloss.Color("#111318")
	panelBG       = lipgloss.Color("#161A22")
	panelBorder   = lipgloss.Color("#2A3140")
	accent        = lipgloss.Color("#82CFFF")
	accentWarm    = lipgloss.Color("#F7B267")
	success       = lipgloss.Color("#9DDE8B")
	errorColor    = lipgloss.Color("#FF7A90")
	subtle        = lipgloss.Color("#96A0B5")
	userColor     = lipgloss.Color("#C3F584")
	assistantTone = lipgloss.Color("#F4F7FF")
)

type Options struct {
	ResumeID string
}

func Run(cfg config.Config, opts Options) error {
	app, err := newModel(cfg, opts)
	if err != nil {
		return err
	}
	p := tea.NewProgram(app, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

func newModel(cfg config.Config, opts Options) (model, error) {
	store, err := session.NewStore(cfg.SessionDir)
	if err != nil {
		return model{}, err
	}

	providers := provider.NewRegistry()
	providers.Register("openai", provider.NewOpenAIProvider)

	llm, statusLine := buildProvider(providers, cfg)

	toolReg := tools.NewRegistry(tools.Builtins()...)
	cwd, _ := os.Getwd()

	sessions, _ := store.List()
	var sess session.Session
	if opts.ResumeID != "" {
		loaded, err := store.Load(opts.ResumeID)
		if err != nil {
			return model{}, err
		}
		sess = loaded
	} else if len(sessions) > 0 {
		sess = sessions[0]
	} else {
		sess = session.New(cwd, llm.Name(), cfg.Model)
		_ = store.Save(sess)
	}

	rt := agent.NewRuntime(llm, toolReg, store, sess.CWD, cfg.ToolsTimeoutSecs)

	ta := textarea.New()
	ta.Placeholder = "Ask LittleClaw anything…"
	ta.Focus()
	ta.SetWidth(80)
	ta.SetHeight(4)
	ta.Prompt = "❯ "

	vp := viewport.New(80, 20)

	m := model{
		cfg:        cfg,
		store:      store,
		providers:  providers,
		provider:   llm,
		toolReg:    toolReg,
		runtime:    rt,
		session:    sess,
		textarea:   ta,
		viewport:   vp,
		status:     "idle",
		statusLine: statusLine,
	}
	m.rebuildFeed()
	return m, nil
}

func buildProvider(registry *provider.Registry, cfg config.Config) (provider.Provider, string) {
	llm, err := registry.Create(cfg.Provider, provider.Config{
		APIKey: os.Getenv("OPENAI_API_KEY"),
		Model:  cfg.Model,
	})
	if err == nil {
		return llm, "✨ OpenAI ready"
	}
	return provider.NewFallbackProvider("LittleClaw is running in offline fallback mode. Set OPENAI_API_KEY to enable the OpenAI provider."), "⚠️ fallback provider active"
}

func (m model) Init() tea.Cmd {
	return textarea.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.textarea.SetWidth(max(30, msg.Width-8))
		m.textarea.SetHeight(4)
		m.viewport.Width = max(30, (msg.Width*2/3)-4)
		m.viewport.Height = max(10, msg.Height-11)
		m.rebuildViewport()
		return m, nil
	case tea.KeyMsg:
		switch {
		case msg.Type == tea.KeyCtrlC && m.busy:
			m.runtime.Interrupt()
			m.pushActivity("🛑 interrupt requested")
			return m, nil
		case msg.Type == tea.KeyCtrlC || msg.Type == tea.KeyEsc:
			return m, tea.Quit
		case msg.Type == tea.KeyCtrlN:
			return m.handleParsed(command.Parsed{Kind: command.KindNew})
		case msg.Type == tea.KeyCtrlL:
			return m.handleParsed(command.Parsed{Kind: command.KindCompact})
		case msg.String() == "tab":
			m.helpOpen = !m.helpOpen
			return m, nil
		case msg.Type == tea.KeyEnter && !msg.Alt:
			input := strings.TrimSpace(m.textarea.Value())
			if input == "" {
				return m, nil
			}
			m.textarea.Reset()
			parsed, err := command.Parse(input)
			if err != nil {
				m.pushActivity("⚠️ " + err.Error())
				return m, nil
			}
			return m.handleParsed(parsed)
		}
	}

	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	switch msg := msg.(type) {
	case agentEventMsg:
		switch msg.event.Type {
		case agent.EventAssistantChunk:
			m.appendAssistantChunk(msg.event.Body)
		case agent.EventToolStarted:
			m.pushActivity(fmt.Sprintf("🧰 %s started", msg.event.Tool))
			m.status = "working"
		case agent.EventToolFinished:
			m.pushActivity(fmt.Sprintf("✅ %s finished", msg.event.Tool))
			m.pushFeed(renderToolResult(msg.event.Tool, msg.event.Body))
		case agent.EventSessionUpdated:
			m.status = "idle"
			if msg.event.Usage.TotalTokens > 0 {
				m.statusLine = fmt.Sprintf("✨ tokens %d in / %d out / %d total", msg.event.Usage.InputTokens, msg.event.Usage.OutputTokens, msg.event.Usage.TotalTokens)
			}
			m.rebuildFeed()
		case agent.EventError:
			m.busy = false
			m.status = "error"
			m.pushActivity("⚠️ " + msg.event.Message)
			return m, nil
		}
		if m.eventCh != nil {
			return m, waitForAgent(m.eventCh)
		}
	case agentDoneMsg:
		m.busy = false
		m.status = "idle"
		return m, nil
	}

	return m, cmd
}

func (m model) View() string {
	if m.width == 0 {
		return "loading…"
	}

	header := lipgloss.NewStyle().
		Foreground(accent).
		Bold(true).
		Render(fmt.Sprintf("🐾 LittleClaw  •  %s  •  %s", m.session.ID, m.statusLine))

	status := lipgloss.NewStyle().
		Foreground(subtle).
		Render(fmt.Sprintf("cwd %s   provider %s   model %s   state %s   compacted %t", m.session.CWD, m.provider.Name(), m.session.Model, m.status, m.session.Compacted))

	chat := panelStyle().
		Width(max(30, (m.width*2/3)-2)).
		Height(max(10, m.height-6)).
		Render(m.viewport.View())

	side := panelStyle().
		Width(max(22, (m.width/3)-3)).
		Height(max(10, m.height-6)).
		Render(strings.Join(m.activityView(), "\n"))

	composer := panelStyle().
		Width(m.width - 2).
		Render(m.textarea.View())

	body := lipgloss.JoinHorizontal(lipgloss.Top, chat, side)
	out := lipgloss.JoinVertical(lipgloss.Left, header, status, body, composer)
	if m.helpOpen {
		out += "\n" + panelStyle().Width(m.width-2).Render("⌘ shortcuts: ctrl+n new • ctrl+l compact • ctrl+c interrupt/quit • tab toggle help\n"+command.HelpText())
	}
	return lipgloss.NewStyle().Background(appBG).Padding(1, 1).Render(out)
}

func (m model) handleParsed(parsed command.Parsed) (tea.Model, tea.Cmd) {
	switch parsed.Kind {
	case command.KindPrompt:
		if m.busy {
			m.pushActivity("⏳ agent is already working")
			return m, nil
		}
		m.pushFeed(renderUser(parsed.Arg))
		m.busy = true
		m.status = "thinking"
		m.eventCh = m.runtime.RunTurn(context.Background(), &m.session, parsed.Arg)
		return m, waitForAgent(m.eventCh)
	case command.KindNew:
		cwd := m.session.CWD
		if cwd == "" {
			cwd, _ = os.Getwd()
		}
		m.session = session.New(cwd, m.provider.Name(), m.session.Model)
		m.runtime.SetCWD(cwd)
		_ = m.store.Save(m.session)
		m.rebuildFeed()
		m.pushActivity("🌱 started new conversation")
	case command.KindCompact:
		if err := m.runtime.Compact(&m.session); err != nil {
			m.pushActivity("⚠️ compact failed: " + err.Error())
		} else {
			m.rebuildFeed()
			m.pushActivity("🪶 conversation compacted")
		}
	case command.KindSessions:
		items, err := m.store.List()
		if err != nil {
			m.pushActivity("⚠️ " + err.Error())
			break
		}
		lines := []string{"📚 sessions"}
		for _, sess := range items {
			lines = append(lines, fmt.Sprintf("%s  %s  %s", sess.ID, sess.Title, sess.UpdatedAt.Format("2006-01-02 15:04")))
		}
		m.pushActivity(strings.Join(lines, "\n"))
	case command.KindSwitch:
		sess, err := m.store.Load(parsed.Arg)
		if err != nil {
			m.pushActivity("⚠️ " + err.Error())
			break
		}
		m.session = sess
		m.runtime.SetCWD(sess.CWD)
		m.rebuildFeed()
		m.pushActivity("🧭 switched session to " + sess.ID)
	case command.KindModel:
		if parsed.Arg == "" {
			m.pushActivity("🧠 current model: " + m.session.Model)
			break
		}
		m.session.Model = parsed.Arg
		m.cfg.Model = parsed.Arg
		_ = config.Save(m.cfg)
		_ = m.store.Save(m.session)
		m.pushActivity("🧠 model set to " + parsed.Arg)
	case command.KindProvider:
		if parsed.Arg == "" {
			m.pushActivity("providers: " + strings.Join(m.providers.Names(), ", "))
			break
		}
		llm, err := m.providers.Create(parsed.Arg, provider.Config{
			APIKey: os.Getenv("OPENAI_API_KEY"),
			Model:  m.session.Model,
		})
		if err != nil {
			m.pushActivity("⚠️ " + err.Error())
			break
		}
		m.provider = llm
		m.runtime = agent.NewRuntime(llm, m.toolReg, m.store, m.session.CWD, m.cfg.ToolsTimeoutSecs)
		m.session.Provider = parsed.Arg
		m.cfg.Provider = parsed.Arg
		_ = config.Save(m.cfg)
		_ = m.store.Save(m.session)
		m.pushActivity("🔌 provider set to " + parsed.Arg)
	case command.KindCWD:
		if parsed.Arg == "" {
			m.pushActivity("cwd " + m.session.CWD)
			break
		}
		target, err := filepath.Abs(parsed.Arg)
		if err != nil {
			m.pushActivity("⚠️ " + err.Error())
			break
		}
		if info, err := os.Stat(target); err != nil || !info.IsDir() {
			m.pushActivity("⚠️ invalid directory")
			break
		}
		m.session.CWD = target
		m.runtime.SetCWD(target)
		_ = m.store.Save(m.session)
		m.pushActivity("📁 cwd set to " + target)
	case command.KindTools:
		defs := m.toolReg.Definitions()
		lines := []string{"🧰 enabled tools"}
		for _, def := range defs {
			lines = append(lines, fmt.Sprintf("%s - %s", def.Name, def.Description))
		}
		m.pushActivity(strings.Join(lines, "\n"))
	case command.KindHelp:
		m.helpOpen = true
	case command.KindClear:
		m.feed = nil
		m.rebuildViewport()
	case command.KindExit:
		return m, tea.Quit
	}
	return m, nil
}

func waitForAgent(ch <-chan agent.Event) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-ch
		if !ok {
			return agentDoneMsg{}
		}
		return agentEventMsg{event: event}
	}
}

func (m *model) rebuildFeed() {
	m.feed = []string{
		lipgloss.NewStyle().Foreground(accentWarm).Bold(true).Render("🦀 Mission Control"),
		lipgloss.NewStyle().Foreground(subtle).Render("Slash commands: /new /compact /sessions /switch /model /provider /cwd /tools /help /clear /exit"),
	}
	for _, msg := range m.session.Messages {
		switch msg.Role {
		case provider.RoleUser:
			m.feed = append(m.feed, renderUser(msg.Content))
		case provider.RoleAssistant:
			if msg.Content != "" {
				m.feed = append(m.feed, renderAssistant(msg.Content))
			}
		case provider.RoleTool:
			name := msg.Name
			if name == "" {
				name = "tool"
			}
			m.feed = append(m.feed, renderToolResult(name, msg.Content))
		}
	}
	m.rebuildViewport()
}

func (m *model) rebuildViewport() {
	m.viewport.SetContent(strings.Join(m.feed, "\n\n"))
	m.viewport.GotoBottom()
}

func (m *model) pushFeed(value string) {
	m.feed = append(m.feed, value)
	m.rebuildViewport()
}

func (m *model) pushActivity(value string) {
	m.activity = append([]string{value}, m.activity...)
	if len(m.activity) > 18 {
		m.activity = m.activity[:18]
	}
}

func (m *model) appendAssistantChunk(chunk string) {
	if len(m.feed) > 0 && strings.HasPrefix(stripANSI(m.feed[len(m.feed)-1]), "🤖 ") {
		plain := stripANSI(m.feed[len(m.feed)-1])
		plain += chunk
		m.feed[len(m.feed)-1] = lipgloss.NewStyle().Foreground(assistantTone).Render(plain)
	} else {
		m.feed = append(m.feed, lipgloss.NewStyle().Foreground(assistantTone).Render("🤖 "+chunk))
	}
	m.rebuildViewport()
}

func (m model) activityView() []string {
	lines := []string{
		lipgloss.NewStyle().Foreground(accent).Bold(true).Render("⚙️ Activity"),
		lipgloss.NewStyle().Foreground(subtle).Render("tab toggles help"),
	}
	if len(m.activity) == 0 {
		lines = append(lines, lipgloss.NewStyle().Foreground(subtle).Render("No activity yet"))
		return lines
	}
	for _, item := range m.activity {
		lines = append(lines, lipgloss.NewStyle().Foreground(subtle).Render(item))
	}
	return lines
}

func renderUser(text string) string {
	return lipgloss.NewStyle().Foreground(userColor).Bold(true).Render("🧑 " + text)
}

func renderAssistant(text string) string {
	return lipgloss.NewStyle().Foreground(assistantTone).Render("🤖 " + text)
}

func renderToolResult(toolName, body string) string {
	title := lipgloss.NewStyle().Foreground(success).Bold(true).Render("🛠 " + toolName)
	return title + "\n" + lipgloss.NewStyle().Foreground(subtle).Render(body)
}

func panelStyle() lipgloss.Style {
	return lipgloss.NewStyle().
		Background(panelBG).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(panelBorder).
		Padding(1, 2)
}

func stripANSI(s string) string {
	replacer := strings.NewReplacer(
		"\x1b[0m", "",
		"\x1b[1m", "",
		"\x1b[22m", "",
		"\x1b[39m", "",
	)
	return replacer.Replace(s)
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
