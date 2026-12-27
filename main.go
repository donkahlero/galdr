package main

import (
	tea "charm.land/bubbletea/v2"

	"github.com/donkahlero/jellypod/config"
	"github.com/donkahlero/jellypod/player"
	"github.com/donkahlero/jellypod/tui"
)

func main() {
	if err := config.Load(); err != nil {
		panic(err)
	}

	p, err := player.New()
	if err != nil {
		panic(err)
	}

	if _, err := tea.NewProgram(tui.Base(p)).Run(); err != nil {
		panic(err)
	}
}
