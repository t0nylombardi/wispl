package ui

import (
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/t0nylombardi/wispl/internal/app"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		return m.updateWindowSize(msg)
	case tea.KeyMsg:
		return m.handleKey(msg)
	case app.OutputMsg:
		return m.showOutput(msg), nil
	default:
		return m.updateEditor(msg)
	}
}

func (m Model) updateWindowSize(msg tea.WindowSizeMsg) (tea.Model, tea.Cmd) {
	m.width, m.height = msg.Width, msg.Height
	edW, edH, outW, outH := m.layout.Compute(m.width, m.height)
	m.editor.SetWidth(edW)
	m.editor.SetHeight(edH)
	m.output.Width = outW
	m.output.Height = outH
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keymap.Quit):
		if m.dirty {
			return m, tea.Quit // TODO: add save/discard modal
		}
		return m, tea.Quit
	case key.Matches(msg, m.keymap.Save):
		return m, m.saveCmd()
	case key.Matches(msg, m.keymap.Discard):
		return m.clearBuffer(), nil
	case key.Matches(msg, m.keymap.Run):
		return m, m.runCmd()
	default:
		return m.updateEditor(msg)
	}
}

func (m Model) updateEditor(msg tea.Msg) (tea.Model, tea.Cmd) {
	before := m.editor.Value()
	var cmd tea.Cmd
	m.editor, cmd = m.editor.Update(msg)
	if m.editor.Value() != before {
		m.dirty = true
		m.detectedLang = m.app.DetectLanguage(m.editor.Value())
	}
	return m, cmd
}
