package main

import (
	"flag"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/t0nylombardi/wispl/internal/ui"
)

func main() {
	lang := flag.String("lang", "", "override language detection (e.g. python, js, bash, ruby, go)")
	flag.Parse()

	m := ui.NewModel(*lang)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		log.Println("wispl crashed:", err)
		os.Exit(1)
	}
}
