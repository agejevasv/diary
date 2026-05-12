package ui

import (
	"context"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type rekeyStep int

const (
	rekeyStepVerify rekeyStep = iota
	rekeyStepNew
	rekeyStepConfirm
)

// Inter-screen messages for the rekey flow.
type verifyCurrentMsg struct{ pass string }            // user submitted current pass
type verifyCurrentDoneMsg struct{ err error }          // verifier returned
type rekeySubmittedMsg struct{ pass string }           // new pass confirmed; do it
type rekeyDoneMsg struct{ err error }                  // PRAGMA rekey returned

type rekeyModel struct {
	step    rekeyStep
	pending bool
	first   string // new passphrase pending confirmation
	input   textinput.Model
	notice  notice
}

func newRekey() rekeyModel {
	return rekeyModel{
		step:  rekeyStepVerify,
		input: rekeyInput("current passphrase"),
	}
}

func rekeyInput(placeholder string) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.EchoMode = textinput.EchoPassword
	ti.CharLimit = 256
	ti.Focus()
	return ti
}

func (m rekeyModel) Init() tea.Cmd { return textinput.Blink }

func (m rekeyModel) Update(msg tea.Msg) (rekeyModel, tea.Cmd) {
	switch msg := msg.(type) {
	case verifyCurrentDoneMsg:
		m.pending = false
		if msg.err != nil {
			m.notice = errs("incorrect passphrase")
			m.input = rekeyInput("current passphrase")
			return m, textinput.Blink
		}
		m.step = rekeyStepNew
		m.input = rekeyInput("new passphrase")
		m.notice = notice{}
		return m, textinput.Blink

	case tea.KeyMsg:
		if msg.Type != tea.KeyEnter || m.pending {
			break
		}
		value := m.input.Value()
		m.input.SetValue("")
		switch m.step {
		case rekeyStepVerify:
			if value == "" {
				m.notice = errs("passphrase cannot be empty")
				return m, nil
			}
			m.pending = true
			m.notice = notice{}
			return m, emit(verifyCurrentMsg{pass: value})

		case rekeyStepNew:
			if value == "" {
				m.notice = errs("passphrase cannot be empty")
				return m, nil
			}
			m.first = value
			m.step = rekeyStepConfirm
			m.input = rekeyInput("confirm new passphrase")
			m.notice = notice{}
			return m, textinput.Blink

		case rekeyStepConfirm:
			if value != m.first {
				m.first = ""
				m.step = rekeyStepNew
				m.input = rekeyInput("new passphrase")
				m.notice = errs("passphrases do not match")
				return m, textinput.Blink
			}
			m.pending = true
			pass := m.first
			m.first = ""
			return m, emit(rekeySubmittedMsg{pass: pass})
		}
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m rekeyModel) View() string {
	if m.pending {
		verb := "rekeying"
		if m.step == rekeyStepVerify {
			verb = "verifying"
		}
		return titleStyle.Render("diary") + "\n\n" + dimStyle.Render(verb+"…")
	}
	var prompt string
	switch m.step {
	case rekeyStepVerify:
		prompt = "Confirm current passphrase to authorise the change."
	case rekeyStepNew:
		prompt = "Enter a new passphrase to re-encrypt your diary.\n" +
			dimStyle.Render("There is no recovery if you forget it.")
	case rekeyStepConfirm:
		prompt = "Confirm the new passphrase."
	}
	out := titleStyle.Render("diary") + "\n\n" + prompt + "\n\n" + m.input.View() + "\n\n"
	if !m.notice.empty() {
		out += m.notice.render() + "\n\n"
	}
	out += hintStyle.Render("enter to submit · esc to cancel")
	return out
}

func verifyCurrent(ctx context.Context, s entryStore, candidate string) tea.Cmd {
	return func() tea.Msg {
		return verifyCurrentDoneMsg{err: s.VerifyPassphrase(ctx, candidate)}
	}
}

func doRekey(ctx context.Context, s entryStore, newPass string) tea.Cmd {
	return func() tea.Msg {
		return rekeyDoneMsg{err: s.Rekey(ctx, newPass)}
	}
}
