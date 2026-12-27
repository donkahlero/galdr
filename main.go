package main

import (
	tea "charm.land/bubbletea/v2"

	"github.com/donkahlero/galdr/config"
	"github.com/donkahlero/galdr/tui"
)

func main() {
	if err := config.Load(); err != nil {
		panic(err)
	}

	base, err := tui.Base()
	if err != nil {
		panic(err)
	}

	if _, err := tea.NewProgram(base).Run(); err != nil {
		panic(err)
	}
}
