package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"

	"diary/internal/store"
)

type readerModel struct {
	store  entryStore
	ctx    context.Context
	entry  *store.Entry
	vp     viewport.Model
	notice notice
	w, h   int
}

type readerLoadedMsg struct {
	entry *store.Entry
	err   error
}

type readerBoundaryMsg struct{ at string }

func newReader(ctx context.Context, s entryStore, date string, w, h int) (readerModel, tea.Cmd) {
	vp := viewport.New(viewportSize(w, h))
	m := readerModel{ctx: ctx, store: s, vp: vp, w: w, h: h}
	return m, loadReader(ctx, s, date)
}

func viewportSize(w, h int) (int, int) {
	if w < 20 {
		w = 80
	}
	if h < 10 {
		h = 24
	}
	return w, h - 6
}

func loadReader(ctx context.Context, s entryStore, date string) tea.Cmd {
	return func() tea.Msg {
		e, err := s.Get(ctx, date)
		return readerLoadedMsg{entry: e, err: err}
	}
}

func (m readerModel) Init() tea.Cmd { return nil }

func (m readerModel) Update(msg tea.Msg) (readerModel, tea.Cmd) {
	switch msg := msg.(type) {
	case readerLoadedMsg:
		if msg.err != nil {
			m.notice = errs(msg.err.Error())
			return m, nil
		}
		m.notice = notice{}
		m.entry = msg.entry
		if msg.entry != nil {
			m.vp.SetContent(msg.entry.Body)
			m.vp.GotoTop()
		} else {
			m.vp.SetContent("(no entry)")
		}
		return m, nil

	case readerBoundaryMsg:
		m.notice = info("no entry " + msg.at)
		return m, nil

	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		w, h := viewportSize(m.w, m.h)
		m.vp.Width, m.vp.Height = w, h
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "h", "left":
			if m.entry != nil {
				return m, m.gotoAdjacent(-1)
			}
			return m, nil
		case "l", "right":
			if m.entry != nil {
				return m, m.gotoAdjacent(+1)
			}
			return m, nil
		case "e":
			if m.entry != nil {
				return m, emit(openEditorMsg{date: m.entry.Date})
			}
			return m, nil
		}
	}
	var cmd tea.Cmd
	m.vp, cmd = m.vp.Update(msg)
	return m, cmd
}

func (m readerModel) gotoAdjacent(dir int) tea.Cmd {
	ctx, s := m.ctx, m.store
	cur := m.entry.Date
	return func() tea.Msg {
		var d string
		var err error
		if dir < 0 {
			d, err = s.PrevDate(ctx, cur)
		} else {
			d, err = s.NextDate(ctx, cur)
		}
		if err != nil {
			return readerLoadedMsg{err: err}
		}
		if d == "" {
			label := "before"
			if dir > 0 {
				label = "after"
			}
			return readerBoundaryMsg{at: label}
		}
		e, gerr := s.Get(ctx, d)
		return readerLoadedMsg{entry: e, err: gerr}
	}
}

func (m readerModel) View() string {
	var header string
	if m.entry == nil {
		header = "(loading)"
	} else {
		parts := []string{m.entry.Date}
		if m.entry.Mood != nil {
			parts = append(parts, fmt.Sprintf("mood %d", *m.entry.Mood))
		}
		if m.entry.Health != nil {
			parts = append(parts, fmt.Sprintf("health %d", *m.entry.Health))
		}
		if len(m.entry.Tags) > 0 {
			parts = append(parts, strings.Join(m.entry.Tags, ", "))
		}
		header = titleStyle.Render(strings.Join(parts, " · "))
	}
	footer := hintStyle.Render("h/l prev/next entry · j/k scroll · e edit · esc back")
	var sb strings.Builder
	sb.WriteString(header + "\n")
	sb.WriteString(m.vp.View() + "\n")
	if !m.notice.empty() {
		sb.WriteString(m.notice.render() + "\n")
	}
	sb.WriteString(footer)
	return sb.String()
}
