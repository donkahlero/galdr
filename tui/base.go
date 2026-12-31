package tui

import (
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/donkahlero/galdr/config"
	"github.com/donkahlero/galdr/jellyfin"
)

var (
	activeTabBorder   = tabBorderWithBottom("┘", " ", "└")
	inactiveTabBorder = tabBorderWithBottom("┴", "─", "┴")

	baseStyle = lipgloss.NewStyle().
		Padding(1, 2, 1, 2)
	mainFrameStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		UnsetBorderTop().
		BorderForeground(highlightColor).
		Padding(1, 2).
		Align(lipgloss.Center)
	activeTabStyle = lipgloss.NewStyle().
		Border(activeTabBorder, true).
		BorderForeground(highlightColor).
		Padding(0, 1)
	inactiveTabStyle = activeTabStyle.
		Border(inactiveTabBorder, true)
	playerBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(highlightColor).
		Padding(1, 1).
		Margin(0, 0)
	statusBarStyle = lipgloss.NewStyle()
	errorStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))

	tabGap       = lipgloss.NewStyle().Foreground(highlightColor)
	tabRowHeight = lipgloss.Height(activeTabStyle.Render(""))
)

const (
	// errorTimeout is the duration after which an error message will be
	// removed from the status bar.
	errorTimeout = 10 * time.Second
	// statusBarHeight is the height of the status bar at the bottom of the
	// window.
	statusBarHeight = 1
)

// Base is the main TUI model and acts as a container for all other models.
type Base struct {
	width  int
	height int

	playerBar    tea.Model
	playerHeight int

	errs []error

	tabActive  int
	tabName    []string
	tabContent []tea.Model
}

// TUI returns a new Base model with all child models initialized.
func TUI() (Base, error) {
	ret := Base{
		playerBar: newPlayerBar(),
		tabName: []string{
			"Library",
			"⚙",
		},
		tabContent: []tea.Model{
			newLibrary(),
			newSettings(),
		},
	}

	if !config.Complete() {
		ret.tabActive = len(ret.tabName) - 1
	}

	return ret, nil
}

func (b Base) Init() tea.Cmd {
	cmds := make([]tea.Cmd, len(b.tabContent))

	for i, model := range b.tabContent {
		cmds[i] = model.Init()
	}

	if config.Complete() {
		cmds = append(cmds, connectJellyfin)
	}

	cmds = append(cmds, b.playerBar.Init())

	return tea.Batch(cmds...)
}

func (b Base) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		b.width = msg.Width
		b.height = msg.Height

		b.playerHeight = max(1, msg.Height/8) + playerBoxStyle.GetVerticalFrameSize()

		w, h := b.windowSize()

		childMsg := tea.WindowSizeMsg{
			Width:  max(0, w-mainFrameStyle.GetHorizontalFrameSize()),
			Height: max(0, h-mainFrameStyle.GetVerticalFrameSize()-b.playerHeight),
		}

		var playerBarCmd tea.Cmd
		b.playerBar, playerBarCmd = b.playerBar.Update(tea.WindowSizeMsg{
			Width:  max(0, w-playerBoxStyle.GetHorizontalFrameSize()),
			Height: max(0, b.playerHeight-playerBoxStyle.GetVerticalFrameSize()),
		})

		return b, tea.Batch(b.updateAllTabs(childMsg), playerBarCmd)
	case errMsg:
		b.errs = append(b.errs, msg.err)

		return b, timeoutErr()
	case infoMsg:
		// do nothing yet
		return b, nil
	case cancelMsg:
		b.tabActive = 0

		return b, nil
	case errorTimeoutMsg:
		if len(b.errs) > 0 {
			b.errs = b.errs[1:]
		}

		return b, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return b, tea.Quit
		}

		if c, ok := b.tabContent[b.tabActive].(inputCapturer); ok && c.CapturesInput() {
			return b.updateFocused(msg)
		}

		switch msg.String() {
		case "space":
			var cmd tea.Cmd
			b.playerBar, cmd = b.playerBar.Update(msg)

			return b, cmd
		case "0":
			b.tabActive = len(b.tabName) - 1

			return b, nil
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			selected, _ := strconv.Atoi(msg.String())

			b.tabActive = max(0, min(selected, len(b.tabName)-1)-1)

			return b, nil
		}

		return b.updateFocused(msg)
	}

	var playerBarCmd tea.Cmd
	b.playerBar, playerBarCmd = b.playerBar.Update(msg)

	return b, tea.Batch(b.updateAllTabs(msg), playerBarCmd)
}

// updateAllTabs updates all child models displayed as tabs with the given
// message and returns a batch command that runs all of their Update commands.
func (b Base) updateAllTabs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(b.tabContent))
	for i := range b.tabContent {
		b.tabContent[i], cmds[i] = b.tabContent[i].Update(msg)
	}

	return tea.Batch(cmds...)
}

// updateFocused updates the currently focused child model with the given
// message and returns a batch command that runs the focused model's Update
// command.
func (b Base) updateFocused(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.tabContent[b.tabActive], cmd = b.tabContent[b.tabActive].Update(msg)

	return b, cmd
}

func (b Base) View() tea.View {
	w, h := b.windowSize()

	h -= b.playerHeight

	var renderedTabs []string
	tabsWidth := 0

	for _, t := range b.tabName {
		tabsWidth += lipgloss.Width(inactiveTabStyle.Render(t))
	}

	gapWidth := w - tabsWidth

	for i, t := range b.tabName {
		var style lipgloss.Style
		isFirst, isLast, isActive := i == 0, i == len(b.tabName)-1, i == b.tabActive

		if isActive {
			style = activeTabStyle
		} else {
			style = inactiveTabStyle
		}
		border, _, _, _, _ := style.GetBorder()
		if isFirst && isActive {
			border.BottomLeft = "│"
		} else if isFirst && !isActive {
			border.BottomLeft = "├"
		}

		if isLast {
			if isActive {
				border.BottomRight = "│"
			} else {
				border.BottomRight = "┤"
			}

			if gapWidth > 0 {
				renderedTabs = append(renderedTabs, renderTabGap(gapWidth))
			}
		}
		style = style.Border(border)
		renderedTabs = append(renderedTabs, style.Render(t))
	}

	row := lipgloss.JoinHorizontal(lipgloss.Bottom, renderedTabs...)
	content := mainFrameStyle.
		Width(max(w, tabsWidth)).
		Height(h).
		Render(b.tabContent[b.tabActive].View().Content)

	playerView := b.playerBar.View()
	player := playerBoxStyle.
		Width(max(w, tabsWidth)).
		Height(b.playerHeight).
		Render(playerView.Content)

	status := make([]string, len(b.errs))
	for i, err := range b.errs {
		status[i] = strings.ReplaceAll(err.Error(), "\n", " ")
	}

	statusBar := statusBarStyle.
		Width(max(w, tabsWidth)).
		Height(statusBarHeight).
		MaxHeight(statusBarHeight).
		Render(errorStyle.Render(strings.Join(status, " • ")))

	view := baseStyle.Render(lipgloss.JoinVertical(lipgloss.Left, row, content, player, statusBar))

	v := tea.NewView(view)
	v.AltScreen = true

	x := baseStyle.GetPaddingLeft() + playerBoxStyle.GetBorderLeftSize() + playerBoxStyle.GetPaddingLeft()
	y := baseStyle.GetPaddingTop() + lipgloss.Height(row) + lipgloss.Height(content) +
		playerBoxStyle.GetBorderTopSize() + playerBoxStyle.GetPaddingTop()

	for _, img := range playerView.Images {
		img.X += x
		img.Y += y
		v.Images = append(v.Images, img)
	}

	return v
}

// windowSize returns the outer size of the window below the tab row.
func (b Base) windowSize() (int, int) {
	return max(0, b.width-baseStyle.GetHorizontalFrameSize()),
		max(0, b.height-baseStyle.GetVerticalFrameSize()-tabRowHeight-statusBarHeight)
}

// connectJellyfin connects to the Jellyfin server and returns a message
// indicating whether the connection was successful or not.
func connectJellyfin() tea.Msg {
	jf, err := jellyfin.New()
	if err != nil {
		return errMsg{
			err: err,
		}
	}

	if err := jf.Login(); err != nil {
		return errMsg{
			err: err,
		}
	}

	return jellyfin.ReadyMsg{
		JF: jf,
	}
}

// renderTabGap fills the tab row's bottom line between the tabs and the settings tab.
func renderTabGap(width int) string {
	blank := strings.Repeat(" ", width)
	lines := make([]string, tabRowHeight)

	for i := range lines {
		lines[i] = blank
	}

	lines[len(lines)-1] = strings.Repeat("─", width)

	return tabGap.Render(strings.Join(lines, "\n"))
}

// tabBorderWithBottom returns a lipgloss.Border with the specified bottom characters.
func tabBorderWithBottom(left, middle, right string) lipgloss.Border {
	border := lipgloss.RoundedBorder()
	border.BottomLeft = left
	border.Bottom = middle
	border.BottomRight = right
	return border
}

// timeoutErr returns a tea.Cmd that sends an ErrorTimeoutMsg after a predefined duration.
func timeoutErr() tea.Cmd {
	return tea.Tick(errorTimeout, func(time.Time) tea.Msg {
		return errorTimeoutMsg{}
	})
}
