package editor

import (
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
)

type FinishedMsg struct {
	Content string
	Err     error
}

// Open writes initial to a tempfile, suspends the TUI to run $EDITOR on it,
// and returns the resulting buffer as a FinishedMsg.
func Open(editor, initial string) tea.Cmd {
	f, err := os.CreateTemp("", "diary-*.md")
	if err != nil {
		return func() tea.Msg { return FinishedMsg{Err: err} }
	}
	path := f.Name()
	if _, err := f.WriteString(initial); err != nil {
		f.Close()
		os.Remove(path)
		return func() tea.Msg { return FinishedMsg{Err: err} }
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return func() tea.Msg { return FinishedMsg{Err: err} }
	}
	cmd := exec.Command(editor, path)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		defer os.Remove(path)
		if err != nil {
			return FinishedMsg{Err: err}
		}
		b, rerr := os.ReadFile(path)
		if rerr != nil {
			return FinishedMsg{Err: rerr}
		}
		return FinishedMsg{Content: string(b)}
	})
}
