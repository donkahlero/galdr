package tui

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/donkahlero/galdr/model"
)

var (
	trackItemStyle = lipgloss.NewStyle().
		PaddingLeft(0).
		Foreground(inactiveColor)
	trackSelectedStyle = lipgloss.NewStyle().
		Foreground(highlightColor).
		PaddingLeft(0)
	albumItemStyle = lipgloss.NewStyle().
		Bold(true).
		PaddingLeft(0)
)

// trackDelegate is a delegate for rendering tracks in a list.
type trackDelegate struct{}

func (trackDelegate) Height() int {
	return 1
}

func (trackDelegate) Spacing() int {
	return 0
}

func (trackDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	up := false
	if msg, ok := msg.(tea.KeyPressMsg); ok {
		up = key.Matches(msg, m.KeyMap.CursorUp)
	}

	skipAlbums(m, up)

	return nil
}

func (trackDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	selected := index == m.Index()

	var style lipgloss.Style
	var text string

	switch item := item.(type) {
	case *model.Album:
		style = albumItemStyle
		text = item.Name
	case *model.Track:
		style = trackItemStyle
		if selected {
			style = trackSelectedStyle
		}

		text = fmt.Sprintf("%2d  %s", item.Number, item.Name)
	default:
		return
	}

	width := max(0, m.Width()-style.GetHorizontalFrameSize())

	if _, err := fmt.Fprint(w, style.Render(ansi.Truncate(text, width, "..."))); err != nil {
		// TODO: Handle the error appropriately, e.g., log it or return it.
	}
}

func skipAlbums(m *list.Model, up bool) {
	items := m.VisibleItems()
	start := m.Index()

	step := 1
	if up {
		step = -1
	}

	for _, s := range []int{step, -step} {
		for i := start; i >= 0 && i < len(items); i += s {
			if _, ok := items[i].(*model.Album); ok {
				continue
			}

			if i != start {
				m.Select(i)
			}

			return
		}
	}
}
