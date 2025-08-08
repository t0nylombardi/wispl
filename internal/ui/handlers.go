package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/t0nylombardi/wispl/internal/app"
)

func (m Model) saveCmd() tea.Cmd {
	return func() tea.Msg {
		path, err := m.app.Save(m.editor.Value(), m.currentLang())
		if err != nil {
			return app.OutputMsg{Stderr: err.Error()}
		}
		return app.OutputMsg{Stdout: "Saved: " + path}
	}
}

func (m Model) runCmd() tea.Cmd {
	run := m.app.Run(m.editor.Value(), m.currentLang())
	return func() tea.Msg { return run() }
}

func (m Model) clearBuffer() Model {
	m.editor.SetValue("")
	m.dirty = false
	m.output.SetContent("Output will appear here.")
	return m
}

func (m Model) showOutput(msg app.OutputMsg) Model {
	if msg.Stdout == "" && msg.Stderr == "" {
		m.output.SetContent("(no output)")
		return m
	}
	if msg.Stdout != "" && msg.Stderr != "" {
		m.output.SetContent(msg.Stdout + "\n" + msg.Stderr)
		return m
	}
	if msg.Stdout != "" {
		m.output.SetContent(msg.Stdout)
	} else {
		m.output.SetContent(msg.Stderr)
	}
	return m
}

func (m Model) currentLang() string {
	return m.app.DetectLanguage(m.editor.Value())
}
