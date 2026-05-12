// Package ui is the Bubble Tea root application: passphrase, the merged
// calendar + reader screen, and search.
package ui

import (
	"context"
	"errors"
	"io/fs"
	"os"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"diary/internal/config"
	"diary/internal/store"
)

func dbExists(path string) bool {
	_, err := os.Stat(path)
	return !errors.Is(err, fs.ErrNotExist)
}

type screen int

const (
	screenPassphrase screen = iota
	screenCalendar
	screenSearch
	screenRekey
)

// Model is the root Bubble Tea model.
type Model struct {
	cfg    *config.Config
	ctx    context.Context
	store  *store.Store
	screen screen
	err    string
	w, h   int

	pass passphraseModel
	cal  calendarModel
	srch searchModel
	rk   rekeyModel
}

// New constructs the root model. The context bounds every DB call dispatched
// by Bubble Tea commands; cancelling it lets in-flight queries abort.
func New(ctx context.Context, cfg *config.Config) Model {
	return Model{
		cfg:    cfg,
		ctx:    ctx,
		screen: screenPassphrase,
		pass:   newPassphrase(!dbExists(cfg.DBPath)),
	}
}

// Close releases the database. Safe to call before the store has been opened.
func (m Model) Close() error {
	if m.store == nil {
		return nil
	}
	return m.store.Close()
}

func (m Model) Init() tea.Cmd { return m.pass.Init() }

type storeOpenedMsg struct {
	s   *store.Store
	err error
}

func openStore(ctx context.Context, cfg *config.Config, pass string) tea.Cmd {
	return func() tea.Msg {
		s, err := store.Open(ctx, cfg.DBPath, pass)
		return storeOpenedMsg{s: s, err: err}
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && k.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if w, ok := msg.(tea.WindowSizeMsg); ok {
		m.w, m.h = w.Width, w.Height
	}

	switch msg := msg.(type) {
	case storeOpenedMsg:
		if msg.err != nil {
			m.err = msg.err.Error()
			m.pass = newPassphrase(!dbExists(m.cfg.DBPath))
			return m, m.pass.Init()
		}
		m.store = msg.s
		m.err = ""
		m.cal = newCalendar(m.ctx, m.cfg, m.store, m.w, m.h)
		m.screen = screenCalendar
		return m, m.cal.Init()

	case openDateMsg:
		m.cal = m.cal.selectDate(msg.date)
		m.screen = screenCalendar
		return m, tea.Batch(m.cal.loadMonth(), m.cal.loadEntry())

	case passphraseSubmittedMsg:
		m.pass.pending = true
		return m, openStore(m.ctx, m.cfg, msg.value)

	case verifyCurrentMsg:
		return m, verifyCurrent(m.ctx, m.store, msg.pass)

	case rekeySubmittedMsg:
		return m, doRekey(m.ctx, m.store, msg.pass)

	case rekeyDoneMsg:
		if msg.err != nil {
			m.rk.pending = false
			m.rk.notice = errs(msg.err.Error())
			m.rk.step = rekeyStepNew
			m.rk.input = rekeyInput("new passphrase")
			return m, textinput.Blink
		}
		m.cal.notice = info("passphrase changed")
		m.screen = screenCalendar
		return m, nil
	}

	switch m.screen {
	case screenPassphrase:
		var cmd tea.Cmd
		m.pass, cmd = m.pass.Update(msg)
		return m, cmd

	case screenCalendar:
		if k, ok := msg.(tea.KeyMsg); ok {
			switch k.String() {
			case "/":
				m.srch = newSearch(m.ctx, m.store)
				m.screen = screenSearch
				return m, m.srch.Init()
			case "R":
				m.rk = newRekey()
				m.screen = screenRekey
				return m, m.rk.Init()
			}
		}
		var cmd tea.Cmd
		m.cal, cmd = m.cal.Update(msg)
		return m, cmd

	case screenSearch:
		if k, ok := msg.(tea.KeyMsg); ok && k.String() == "esc" {
			m.screen = screenCalendar
			return m, nil
		}
		var cmd tea.Cmd
		m.srch, cmd = m.srch.Update(msg)
		return m, cmd

	case screenRekey:
		if k, ok := msg.(tea.KeyMsg); ok && k.String() == "esc" {
			m.screen = screenCalendar
			return m, nil
		}
		var cmd tea.Cmd
		m.rk, cmd = m.rk.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m Model) View() string {
	switch m.screen {
	case screenPassphrase:
		v := m.pass.View()
		if m.err != "" {
			v += "\n\n" + errorStyle.Render(m.err)
		}
		return v
	case screenCalendar:
		return m.cal.View()
	case screenSearch:
		return m.srch.View()
	case screenRekey:
		return m.rk.View()
	}
	return ""
}
