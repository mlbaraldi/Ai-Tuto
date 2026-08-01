// Package ui implements the Bubble Tea TUI that renders Tuto's tips.
package ui

import (
	"context"
	"fmt"
	"time"

	"tuto/internal/config"
	"tuto/internal/llm"
	"tuto/internal/tutofile"
	"tuto/internal/types"
	"tuto/internal/watcher"

	tea "charm.land/bubbletea/v2"
)

// status describes what Tuto is currently doing.
type status int

const (
	statusIdle status = iota
	statusAnalyzing
	statusPaused
	statusError
)

func (s status) String() string {
	switch s {
	case statusAnalyzing:
		return "analisando…"
	case statusPaused:
		return "pausado"
	case statusError:
		return "erro"
	case statusIdle:
		return "observando"
	default:
		return "observando"
	}
}

// Model is the root Bubble Tea model.
type Model struct {
	cfg    config.Config
	client *llm.Client
	// changes is the watcher's change channel; nil disables auto-analysis.
	changes <-chan types.Change
	// tuto maintains the tuto.md tips file; nil when disabled by config.
	tuto *tutofile.Store

	width  int
	height int

	status status
	tips   []types.Tip
	cursor int
	// lastPath is the most recently changed file, used for manual requests.
	lastPath string
	// nextID assigns monotonically increasing tip ids.
	nextID int
	// paused stops auto-triggered analysis while still rendering.
	paused bool
	// helpVisible toggles the help overlay.
	helpVisible bool
	// err is the most recent error, shown in the status line.
	err error

	// ctx is cancelled when the UI quits, stopping the LLM worker.
	ctx    context.Context
	cancel context.CancelFunc
}

// New builds the root model. w may be nil for one-shot mode.
func New(cfg config.Config, client *llm.Client, w *watcher.Watcher) *Model {
	ctx, cancel := context.WithCancel(context.Background())
	m := &Model{
		cfg:    cfg,
		client: client,
		ctx:    ctx,
		cancel: cancel,
	}
	if cfg.TutoFile != "" {
		m.tuto = tutofile.New(cfg.Repo, client, cfg.Language)
	}
	if w != nil {
		m.changes = w.Changes()
	}
	return m
}

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	if m.changes == nil {
		return nil
	}
	return subscribeChanges(m.changes)
}

// subscribeChanges pumps watcher changes into the program as changeMsg. The
// program re-issues it after every event via Update, so it never terminates
// on its own.
func subscribeChanges(ch <-chan types.Change) tea.Cmd {
	return func() tea.Msg {
		select {
		case c, ok := <-ch:
			if !ok {
				return nil
			}
			return changeMsg{change: c}
		case <-time.After(30 * time.Second):
			return resubscribeMsg{}
		}
	}
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		return m, nil

	case tea.KeyPressMsg:
		return m.handleKey(msg)

	case changeMsg:
		m.lastPath = msg.change.Path
		var cmds []tea.Cmd
		if m.changes != nil {
			cmds = append(cmds, subscribeChanges(m.changes))
		}
		if m.paused {
			return m, tea.Batch(cmds...)
		}
		if msg.change.Kind == types.ChangeRemove && m.tuto != nil {
			cmds = append(cmds, tutoRefreshCmd(m.ctx, m.tuto, nil, msg.change.Path))
			return m, tea.Batch(cmds...)
		}
		cmds = append(cmds, analyzeCmd(m.ctx, m.cfg, m.client, msg.change.Path, m.cfg.TipTypes))
		return m, tea.Batch(cmds...)

	case resubscribeMsg:
		if m.changes != nil {
			return m, subscribeChanges(m.changes)
		}
		return m, nil

	case requestManualMsg:
		if m.lastPath == "" {
			m.err = fmt.Errorf("nenhum arquivo modificado ainda — edite um arquivo primeiro")
			m.status = statusError
			return m, nil
		}
		return m, analyzeCmd(m.ctx, m.cfg, m.client, m.lastPath, m.cfg.TipTypes)

	case tipMsg:
		m.nextID++
		msg.tip.ID = m.nextID
		m.tips = append(m.tips, msg.tip)
		m.cursor = len(m.tips) - 1
		m.status = statusIdle
		m.err = nil
		if m.tuto != nil {
			return m, tutoRefreshCmd(m.ctx, m.tuto, &msg.tip, "")
		}
		return m, nil

	case tutoFileErrMsg:
		// tuto.md maintenance is best-effort; show the error but do not
		// interrupt the tip flow.
		if m.err == nil {
			m.err = msg.err
		}
		return m, nil

	case analysisErrMsg:
		m.err = msg.err
		m.status = statusError
		return m, nil

	case clearMsg:
		m.tips = nil
		m.cursor = 0
		m.err = nil
		return m, nil

	case WatcherErrMsg:
		m.err = msg.Err
		m.status = statusError
		return m, nil
	}
	return m, nil
}

func (m *Model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch {
	case isQuit(msg):
		m.cancel()
		return m, func() tea.Msg { return tea.QuitMsg{} }

	case isRequest(msg):
		m.status = statusAnalyzing
		return m, func() tea.Msg { return requestManualMsg{} }

	case isPause(msg):
		m.paused = !m.paused
		if m.paused {
			m.status = statusPaused
		} else {
			m.status = statusIdle
		}
		return m, nil

	case isHelp(msg):
		m.helpVisible = !m.helpVisible
		return m, nil

	case isClear(msg):
		return m, func() tea.Msg { return clearMsg{} }

	case isOpenDiff(msg):
		if len(m.tips) > 0 {
			return m, analyzeCmd(m.ctx, m.cfg, m.client, m.tips[m.cursor].File, m.cfg.TipTypes)
		}
		return m, nil

	case isUp(msg):
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil

	case isDown(msg):
		if m.cursor < len(m.tips)-1 {
			m.cursor++
		}
		return m, nil
	}
	return m, nil
}
