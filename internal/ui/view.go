package ui

import (
	"fmt"
	"strings"
)

func (m Model) View() string {
	header := fmt.Sprintf("Language: %s (detected)  Theme: %s\n",
		m.currentLang(), m.themeName)
	sep := strings.Repeat("─", max(10, m.width)) + "\n"
	return header + m.editor.View() + sep + m.output.View() + "\n" + m.statusBar
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
