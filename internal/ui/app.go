// Package ui is the Bubble Tea root application: passphrase, calendar, reader,
// and search screens, plus the inter-screen message protocol.
package ui

import (
	"context"
	"errors"
	"io/fs"
	"os"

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
	screenReader
)

// Model is the root Bubble Tea model: holds the long-lived context, the open
// store (after passphrase unlock), the current screen, and each sub-model.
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
	rd   readerModel
}

// New constructs the root model. The context bounds every DB call dispatched
// by Bubble Tea commands; cancelling it (e.g. via main's defer cancel) lets
// in-flight queries abort on shutdown.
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
		m.cal = newCalendar(m.ctx, m.cfg, m.store)
		m.screen = screenCalendar
		return m, m.cal.Init()

	case openReaderMsg:
		m.cal = m.cal.selectDate(msg.date)
		rd, cmd := newReader(m.ctx, m.store, msg.date, m.w, m.h)
		m.rd = rd
		m.screen = screenReader
		return m, cmd

	case openEditorMsg:
		m.cal = m.cal.selectDate(msg.date)
		m.screen = screenCalendar
		return m, m.cal.editSelected()
	}

	switch m.screen {
	case screenPassphrase:
		var cmd tea.Cmd
		m.pass, cmd = m.pass.Update(msg)
		if m.pass.submitted {
			p := m.pass.value
			m.pass.submitted = false
			m.pass.value = ""
			m.pass.pending = true
			return m, openStore(m.ctx, m.cfg, p)
		}
		return m, cmd

	case screenCalendar:
		if k, ok := msg.(tea.KeyMsg); ok && k.String() == "/" {
			m.srch = newSearch(m.ctx, m.store)
			m.screen = screenSearch
			return m, m.srch.Init()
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

	case screenReader:
		if k, ok := msg.(tea.KeyMsg); ok {
			if s := k.String(); s == "esc" || s == "q" {
				if m.rd.entry != nil {
					m.cal = m.cal.selectDate(m.rd.entry.Date)
				}
				m.screen = screenCalendar
				return m, m.cal.loadMonth()
			}
		}
		var cmd tea.Cmd
		m.rd, cmd = m.rd.Update(msg)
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
	case screenReader:
		return m.rd.View()
	}
	return ""
}
