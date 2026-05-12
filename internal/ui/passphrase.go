package ui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type passphraseModel struct {
	input     textinput.Model
	submitted bool
	value     string
	firstRun  bool
	pending   bool
}

func newPassphrase(firstRun bool) passphraseModel {
	ti := textinput.New()
	ti.Placeholder = "passphrase"
	ti.EchoMode = textinput.EchoPassword
	ti.CharLimit = 256
	ti.Focus()
	return passphraseModel{input: ti, firstRun: firstRun}
}

func (m passphraseModel) Init() tea.Cmd { return textinput.Blink }

func (m passphraseModel) Update(msg tea.Msg) (passphraseModel, tea.Cmd) {
	if k, ok := msg.(tea.KeyMsg); ok && k.Type == tea.KeyEnter {
		m.value = m.input.Value()
		m.submitted = true
		m.input.SetValue("")
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m passphraseModel) View() string {
	if m.pending {
		verb := "unlocking"
		if m.firstRun {
			verb = "creating"
		}
		return titleStyle.Render("diary") + "\n\n" + dimStyle.Render(verb+"…")
	}
	var header, hint string
	if m.firstRun {
		header = "No diary found — choose a passphrase to create one.\n" +
			dimStyle.Render("There is no recovery if you forget it.")
		hint = "enter to create · ctrl+c to quit"
	} else {
		header = "Enter passphrase to unlock your diary."
		hint = "enter to unlock · ctrl+c to quit"
	}
	return titleStyle.Render("diary") + "\n\n" +
		header + "\n\n" +
		"passphrase: " + m.input.View() + "\n\n" +
		hintStyle.Render(hint)
}
