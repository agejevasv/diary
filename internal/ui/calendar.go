package ui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"diary/internal/config"
	"diary/internal/editor"
	"diary/internal/frontmatter"
	"diary/internal/store"
)

type calendarModel struct {
	cfg     *config.Config
	store   entryStore
	ctx     context.Context
	cursor  time.Time
	entries map[string]store.EntrySummary
	notice  notice
}

func newCalendar(ctx context.Context, cfg *config.Config, s entryStore) calendarModel {
	return calendarModel{ctx: ctx, cfg: cfg, store: s, cursor: startOfDay(time.Now())}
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

type editorBufferReadyMsg struct {
	date string
	buf  string
	err  error
}

type entrySavedMsg struct {
	date string
	err  error
}

func (m calendarModel) Init() tea.Cmd { return m.loadMonth() }

func (m calendarModel) loadMonth() tea.Cmd {
	ctx, s := m.ctx, m.store
	y, mo := m.cursor.Year(), m.cursor.Month()
	return func() tea.Msg {
		e, err := s.DatesInMonth(ctx, y, mo)
		return monthLoadedMsg{year: y, month: mo, entries: e, err: err}
	}
}

// selectDate returns the model with cursor moved to the given YYYY-MM-DD.
// Value receiver keeps Bubble Tea's "return a new model" discipline consistent.
func (m calendarModel) selectDate(date string) calendarModel {
	if t, err := time.ParseInLocation(dayFormat, date, time.Local); err == nil {
		m.cursor = t
	}
	return m
}

// editSelected loads the cursor's entry (if any) off-thread and emits the
// editor-buffer message; Update then suspends the TUI into $EDITOR.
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

func (m calendarModel) Update(msg tea.Msg) (calendarModel, tea.Cmd) {
	switch msg := msg.(type) {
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
		return m, m.loadMonth()

	case tea.KeyMsg:
		prevMonth := m.cursor.Month()
		prevYear := m.cursor.Year()
		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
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
			selDate := m.cursor.Format(dayFormat)
			if _, has := m.entries[selDate]; has {
				return m, emit(openReaderMsg{date: selDate})
			}
			return m, m.editSelected()
		case "e":
			return m, m.editSelected()
		default:
			return m, nil
		}
		if m.cursor.Month() != prevMonth || m.cursor.Year() != prevYear {
			return m, m.loadMonth()
		}
		return m, nil
	}
	return m, nil
}

func (m calendarModel) View() string {
	var sb strings.Builder
	sb.WriteString(titleStyle.Render(m.cursor.Format("January 2006")) + "\n\n")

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

	sb.WriteString("\n" + selectedDayFooter(selDate, m.entries))
	sb.WriteString("\n" + hintStyle.Render("hjkl move · t today · </> month · enter read · e edit · / search · q quit"))
	if !m.notice.empty() {
		sb.WriteString("\n" + m.notice.render())
	}
	return sb.String()
}

func selectedDayFooter(date string, entries map[string]store.EntrySummary) string {
	meta, ok := entries[date]
	if !ok {
		return dimStyle.Render(date + " · (no entry)")
	}
	parts := []string{date}
	if meta.Mood != nil {
		parts = append(parts, fmt.Sprintf("mood %d", *meta.Mood))
	}
	if meta.Health != nil {
		parts = append(parts, fmt.Sprintf("health %d", *meta.Health))
	}
	if len(meta.Tags) > 0 {
		parts = append(parts, strings.Join(meta.Tags, ", "))
	}
	return dimStyle.Render(strings.Join(parts, " · "))
}
