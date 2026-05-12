package ui

import tea "github.com/charmbracelet/bubbletea"

// Inter-screen intent messages emitted by sub-models and routed by the root.
type openDateMsg struct{ date string } // search result selected; calendar focuses this date

func emit(msg tea.Msg) tea.Cmd { return func() tea.Msg { return msg } }
