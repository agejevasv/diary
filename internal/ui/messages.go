package ui

import tea "github.com/charmbracelet/bubbletea"

// Inter-screen intent messages: a sub-model emits one of these and the root
// Update routes the screen change.
type openReaderMsg struct{ date string }
type openEditorMsg struct{ date string }
type closeViewMsg struct{ date string } // optional date to focus on calendar return

func emit(msg tea.Msg) tea.Cmd { return func() tea.Msg { return msg } }
