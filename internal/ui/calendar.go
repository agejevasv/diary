package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"

	"diary/internal/config"
	"diary/internal/editor"
	"diary/internal/frontmatter"
	"diary/internal/store"
)

type focusMode int

const (
	focusCalendar focusMode = iota
	focusEntry
)

type calendarModel struct {
	cfg      *config.Config
	store    entryStore
	ctx      context.Context
	cursor   time.Time
	entries  map[string]store.EntrySummary
	entry    *store.Entry
	vp       viewport.Model
	renderer *glamour.TermRenderer
	focus    focusMode
	notice   notice
	w, h     int
}

func newCalendar(ctx context.Context, cfg *config.Config, s entryStore, w, h int) calendarModel {
	m := calendarModel{
		ctx:    ctx,
		cfg:    cfg,
		store:  s,
		cursor: startOfDay(time.Now()),
		w:      w,
		h:      h,
	}
	vw, vh := m.entryPanelSize()
	m.vp = viewport.New(vw, vh)
	m.renderer = newMarkdownRenderer(vw)
	return m
}

func startOfDay(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

type monthLoadedMsg struct {
	year    int
	month   time.Month
	entries map[string]store.EntrySummary
	err     error
}

type entryLoadedMsg struct {
	date  string
	entry *store.Entry
	err   error
}

type editorBufferReadyMsg struct {
	date string
	buf  string
	err  error
}

type entrySavedMsg struct {
	date string
	err  error
}

func (m calendarModel) Init() tea.Cmd {
	return tea.Batch(m.loadMonth(), m.loadEntry())
}

func (m calendarModel) loadMonth() tea.Cmd {
	ctx, s := m.ctx, m.store
	y, mo := m.cursor.Year(), m.cursor.Month()
	return func() tea.Msg {
		e, err := s.DatesInMonth(ctx, y, mo)
		return monthLoadedMsg{year: y, month: mo, entries: e, err: err}
	}
}

func (m calendarModel) loadEntry() tea.Cmd {
	ctx, s := m.ctx, m.store
	date := m.cursor.Format(dayFormat)
	return func() tea.Msg {
		e, err := s.Get(ctx, date)
		return entryLoadedMsg{date: date, entry: e, err: err}
	}
}

func (m calendarModel) selectDate(date string) calendarModel {
	if t, err := time.ParseInLocation(dayFormat, date, time.Local); err == nil {
		m.cursor = t
	}
	return m
}

func (m calendarModel) editSelected() tea.Cmd {
	ctx, s := m.ctx, m.store
	date := m.cursor.Format(dayFormat)
	return func() tea.Msg {
		e, err := s.Get(ctx, date)
		if err != nil {
			return editorBufferReadyMsg{date: date, err: err}
		}
		var meta frontmatter.Meta
		var body string
		if e != nil {
			meta = frontmatter.Meta{Mood: e.Mood, Health: e.Health, Tags: e.Tags}
			body = e.Body
		}
		return editorBufferReadyMsg{date: date, buf: frontmatter.Render(meta, body)}
	}
}

func saveEntry(ctx context.Context, s entryStore, e *store.Entry) tea.Cmd {
	return func() tea.Msg {
		return entrySavedMsg{date: e.Date, err: s.Upsert(ctx, e)}
	}
}

func newMarkdownRenderer(width int) *glamour.TermRenderer {
	if width < 20 {
		width = 80
	}
	r, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(width),
	)
	if err != nil {
		return nil
	}
	return r
}

func (m calendarModel) renderBody(body string) string {
	if m.renderer == nil {
		return body
	}
	out, err := m.renderer.Render(body)
	if err != nil {
		return body
	}
	return out
}

func (m calendarModel) Update(msg tea.Msg) (calendarModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		vw, vh := m.entryPanelSize()
		m.vp.Width, m.vp.Height = vw, vh
		m.renderer = newMarkdownRenderer(vw)
		if m.entry != nil {
			m.vp.SetContent(m.renderBody(m.entry.Body))
		}
		return m, nil

	case monthLoadedMsg:
		if msg.err != nil {
			m.notice = errs(msg.err.Error())
			return m, nil
		}
		if msg.year == m.cursor.Year() && msg.month == m.cursor.Month() {
			m.entries = msg.entries
			m.notice = notice{}
		}
		return m, nil

	case entryLoadedMsg:
		if msg.date != m.cursor.Format(dayFormat) {
			return m, nil // stale: cursor moved on
		}
		if msg.err != nil {
			m.notice = errs(msg.err.Error())
			return m, nil
		}
		m.entry = msg.entry
		if msg.entry != nil {
			m.vp.SetContent(m.renderBody(msg.entry.Body))
		} else {
			m.vp.SetContent(dimStyle.Render("(no entry — press e to write)"))
		}
		m.vp.GotoTop()
		return m, nil

	case editorBufferReadyMsg:
		if msg.err != nil {
			m.notice = errs(msg.err.Error())
			return m, nil
		}
		return m, editor.Open(m.cfg.Editor, msg.buf)

	case editor.FinishedMsg:
		if msg.Err != nil {
			m.notice = errs(msg.Err.Error())
			return m, nil
		}
		meta, body := frontmatter.Parse(msg.Content)
		date := m.cursor.Format(dayFormat)
		if strings.TrimSpace(body) == "" {
			m.notice = info("empty buffer; entry not saved")
			return m, nil
		}
		entry := &store.Entry{Date: date, Body: body, Mood: meta.Mood, Health: meta.Health, Tags: meta.Tags}
		return m, saveEntry(m.ctx, m.store, entry)

	case entrySavedMsg:
		if msg.err != nil {
			m.notice = errs(msg.err.Error())
			return m, nil
		}
		m.notice = info("saved " + msg.date)
		return m, tea.Batch(m.loadMonth(), m.loadEntry())

	case tea.KeyMsg:
		return m.handleKey(msg)
	}
	return m, nil
}

func (m calendarModel) handleKey(msg tea.KeyMsg) (calendarModel, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		return m, tea.Quit
	case "tab":
		if m.focus == focusCalendar {
			m.focus = focusEntry
		} else {
			m.focus = focusCalendar
		}
		return m, nil
	case "e":
		return m, m.editSelected()
	}

	if m.focus == focusEntry {
		// Body scrolling, no day navigation while focus is on entry.
		switch msg.String() {
		case "esc":
			m.focus = focusCalendar
			return m, nil
		}
		var cmd tea.Cmd
		m.vp, cmd = m.vp.Update(msg)
		return m, cmd
	}

	prevMonth := m.cursor.Month()
	prevYear := m.cursor.Year()
	prevDate := m.cursor.Format(dayFormat)
	switch msg.String() {
	case "h", "left":
		m.cursor = m.cursor.AddDate(0, 0, -1)
	case "l", "right":
		m.cursor = m.cursor.AddDate(0, 0, 1)
	case "k", "up":
		m.cursor = m.cursor.AddDate(0, 0, -7)
	case "j", "down":
		m.cursor = m.cursor.AddDate(0, 0, 7)
	case "<", "[":
		m.cursor = m.cursor.AddDate(0, -1, 0)
	case ">", "]":
		m.cursor = m.cursor.AddDate(0, 1, 0)
	case "t":
		m.cursor = startOfDay(time.Now())
	case "enter":
		m.focus = focusEntry
		return m, nil
	default:
		return m, nil
	}
	if m.cursor.Format(dayFormat) == prevDate {
		return m, nil
	}
	cmds := []tea.Cmd{m.loadEntry()}
	if m.cursor.Month() != prevMonth || m.cursor.Year() != prevYear {
		cmds = append(cmds, m.loadMonth())
	}
	return m, tea.Batch(cmds...)
}

// entryPanelSize returns the dimensions of the entry body viewport. The
// calendar grid plus the header rules and the hint take a fixed slice; the
// viewport gets whatever's left.
func (m calendarModel) entryPanelSize() (int, int) {
	w := m.w
	if w < 20 {
		w = 80
	}
	h := max(m.h-calendarChromeHeight, 3)
	return w, h
}

// calendarChromeHeight is the worst-case non-viewport line count:
//
//	1 month title + 1 week-day header + 6 grid rows + 1 blank
//	+ 1 rule + 1 entry header + 1 rule + 1 hint = 13
//
// Months that render in fewer than 6 grid rows simply leave more padding
// before the hint (which is pinned to the last row).
const calendarChromeHeight = 13

func (m calendarModel) View() string {
	var sb strings.Builder
	sb.WriteString(m.renderGrid())
	sb.WriteString("\n")
	sb.WriteString(m.renderEntryPanel())

	if m.h > 0 {
		used := strings.Count(sb.String(), "\n") + 1
		if pad := m.h - used - 1; pad > 0 {
			sb.WriteString(strings.Repeat("\n", pad))
		}
	}
	sb.WriteString("\n" + m.renderHint())
	return sb.String()
}

func (m calendarModel) renderGrid() string {
	var sb strings.Builder
	title := m.cursor.Format("January 2006")
	if m.focus == focusCalendar {
		sb.WriteString(boldStyle.Render("▸ "+title) + "\n")
	} else {
		sb.WriteString(boldStyle.Render("  "+title) + "\n")
	}

	for _, d := range []string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"} {
		fmt.Fprintf(&sb, "%s ", dimStyle.Render(fmt.Sprintf("%2s", d)))
	}
	sb.WriteString("\n")

	year, month, _ := m.cursor.Date()
	first := time.Date(year, month, 1, 0, 0, 0, 0, time.UTC)
	offset := (int(first.Weekday()) + 6) % 7 // Monday-first
	daysInMonth := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()

	todayStr := startOfDay(time.Now()).Format(dayFormat)
	selDate := m.cursor.Format(dayFormat)

	col := 0
	for range offset {
		sb.WriteString("   ")
		col++
	}
	for d := 1; d <= daysInMonth; d++ {
		dStr := dateStr(year, month, d)
		cell := fmt.Sprintf("%2d", d)
		styled := cell
		if meta, ok := m.entries[dStr]; ok {
			styled = scaleStyle(meta.Mood).Render(cell)
		}
		if dStr == todayStr {
			if _, ok := m.entries[dStr]; !ok {
				styled = todayStyle.Render(cell)
			}
		}
		if dStr == selDate {
			styled = selectedStyle.Render(cell)
		}
		sb.WriteString(styled + " ")
		col++
		if col%7 == 0 {
			sb.WriteString("\n")
		}
	}
	if col%7 != 0 {
		sb.WriteString("\n")
	}
	return sb.String()
}

func (m calendarModel) renderEntryPanel() string {
	rule := strings.Repeat("─", max(m.w, 1))
	header := m.renderEntryHeader()

	var sb strings.Builder
	sb.WriteString(rule + "\n")
	sb.WriteString(header + "\n")
	sb.WriteString(rule + "\n")
	sb.WriteString(m.vp.View())
	return sb.String()
}

func (m calendarModel) renderEntryHeader() string {
	prefix := "  "
	if m.focus == focusEntry {
		prefix = "▸ "
	}
	if m.entry == nil {
		return prefix + dimStyle.Render(m.cursor.Format(dayFormat)+" · (no entry)")
	}
	parts := []string{boldStyle.Render(m.entry.Date)}
	if m.entry.Mood != nil {
		parts = append(parts, scaleStyle(m.entry.Mood).Render(fmt.Sprintf("mood %d", *m.entry.Mood)))
	}
	if m.entry.Health != nil {
		parts = append(parts, scaleStyle(m.entry.Health).Render(fmt.Sprintf("health %d", *m.entry.Health)))
	}
	if len(m.entry.Tags) > 0 {
		parts = append(parts, strings.Join(m.entry.Tags, ", "))
	}
	return prefix + strings.Join(parts, " · ")
}

func (m calendarModel) renderHint() string {
	var hint string
	if m.focus == focusEntry {
		hint = "j/k scroll · tab calendar · e edit · q quit"
	} else {
		hint = "hjkl move · t today · </> month · tab body · e edit · / search · q quit"
	}
	line := hintStyle.Render(hint)
	if !m.notice.empty() {
		line = m.notice.render() + "  " + line
	}
	return line
}
