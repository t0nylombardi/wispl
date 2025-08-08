package ui

import (
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/t0nylombardi/wispl/internal/app"
)

type Model struct {
	editor       textarea.Model
	output       viewport.Model
	statusBar    string
	themeName    string
	overrideLang string
	detectedLang string
	dirty        bool
	width        int
	height       int
	keymap       KeyMap
	layout       Layout
	app          *app.EditorService
}

func NewModel(overrideLang string) Model {
	ta := textarea.New()
	ta.Placeholder = "Type code here..."
	ta.Focus()
	ta.ShowLineNumbers = true

	vp := viewport.New(0, 0)
	vp.SetContent("Output will appear here.")

	return Model{
		editor:       ta,
		output:       vp,
		statusBar:    "Run [Ctrl+R] | Save [Ctrl+S] | Discard [Ctrl+D] | Quit [Ctrl+Q]",
		themeName:    "Nord",
		overrideLang: overrideLang,
		detectedLang: "plain",
		keymap:       DefaultKeyMap(),
		layout:       DefaultLayout(),
		app:          app.NewEditorService(overrideLang),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.EnterAltScreen
}
