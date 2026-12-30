package tui

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

var (
	albumSelectedStyle = lipgloss.NewStyle().
		Foreground(highlightColor).
		PaddingLeft(0)
)

// artistDelegate is a delegate for rendering artists in a list.
type artistDelegate struct{}

func (artistDelegate) Height() int {
	return 1
}

func (artistDelegate) Spacing() int {
	return 0
}

func (artistDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

func (artistDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	style := albumItemStyle
	if index == m.Index() {
		style = albumSelectedStyle
	}

	width := max(0, m.Width()-style.GetHorizontalFrameSize())

	if _, err := fmt.Fprint(w, style.Render(ansi.Truncate(item.FilterValue(), width, "..."))); err != nil {
		// TODO: Handle the error appropriately, e.g., log it or return it.
	}
}
