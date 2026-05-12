package ui

import (
	"context"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"diary/internal/store"
)

type searchModel struct {
	store   entryStore
	ctx     context.Context
	input   textinput.Model
	results []store.SearchHit
	cursor  int
	notice  notice
}

func newSearch(ctx context.Context, s entryStore) searchModel {
	ti := textinput.New()
	ti.Placeholder = "FTS5 query"
	ti.Focus()
	return searchModel{ctx: ctx, store: s, input: ti}
}

func (m searchModel) Init() tea.Cmd { return textinput.Blink }

type searchResultMsg struct {
	hits []store.SearchHit
	err  error
}

func (m searchModel) runQuery() tea.Cmd {
	ctx, s := m.ctx, m.store
	q := m.input.Value()
	return func() tea.Msg {
		if strings.TrimSpace(q) == "" {
			return searchResultMsg{}
		}
		hits, err := s.Search(ctx, q, 50)
		return searchResultMsg{hits: hits, err: err}
	}
}

func (m searchModel) Update(msg tea.Msg) (searchModel, tea.Cmd) {
	switch msg := msg.(type) {
	case searchResultMsg:
		if msg.err != nil {
			m.notice = errs(msg.err.Error())
		} else {
			m.notice = notice{}
			m.results = msg.hits
			if m.cursor >= len(m.results) {
				m.cursor = 0
			}
		}
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			if m.input.Focused() {
				m.input.Blur()
				return m, m.runQuery()
			}
			if len(m.results) > 0 {
				return m, emit(openReaderMsg{date: m.results[m.cursor].Date})
			}
			return m, nil
		case "j", "down":
			if !m.input.Focused() && m.cursor < len(m.results)-1 {
				m.cursor++
			}
			return m, nil
		case "k", "up":
			if !m.input.Focused() && m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "i":
			if !m.input.Focused() {
				m.input.Focus()
				return m, textinput.Blink
			}
		}
	}
	if m.input.Focused() {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m searchModel) View() string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render("search") + "\n\n")
	sb.WriteString(m.input.View() + "\n\n")
	if !m.notice.empty() {
		sb.WriteString(m.notice.render() + "\n\n")
	}
	if len(m.results) == 0 && !m.input.Focused() {
		sb.WriteString(dimStyle.Render("no matches") + "\n")
	}
	for i, h := range m.results {
		line := fmt.Sprintf("%s  %s", h.Date, h.Snippet)
		if i == m.cursor && !m.input.Focused() {
			line = selectedStyle.Render(line)
		}
		sb.WriteString(line + "\n")
	}
	sb.WriteString("\n" + hintStyle.Render("enter run/open · j/k navigate · i edit query · esc back"))
	return sb.String()
}
