package tui

import (
	"errors"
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
	popupStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(highlightColor).
		Padding(1, 2)
	playerBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(highlightColor).
		Padding(1, 1).
		Margin(0, 0)
	statusBarStyle = lipgloss.NewStyle()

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

	popup tea.Model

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
		},
		tabContent: []tea.Model{
			newLibrary(),
		},
	}

	if !config.Complete() {
		ret.popup = newConfigWizard()
	}

	return ret, nil
}

func (b Base) Init() tea.Cmd {
	cmds := make([]tea.Cmd, len(b.tabContent))

	for i, model := range b.tabContent {
		cmds[i] = model.Init()
	}

	if b.popup != nil {
		cmds = append(cmds, b.popup.Init())
	} else {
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
	case configSavedMsg:
		b.popup = nil

		return b, connectJellyfin
	case errMsg:
		if errors.Is(msg.err, errWizard) {
			var initCmd tea.Cmd
			if b.popup == nil {
				b.popup = newConfigWizard()
				initCmd = b.popup.Init()
			}

			var popupCmd tea.Cmd
			b.popup, popupCmd = b.popup.Update(msg)

			return b, tea.Batch(initCmd, popupCmd)
		}

		b.errs = append(b.errs, msg.err)

		return b, timeoutErr()
	case errorTimeoutMsg:
		if len(b.errs) > 0 {
			b.errs = b.errs[1:]
		}

		return b, nil
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return b, tea.Quit
		}

		if b.popup != nil {
			if msg.String() == "esc" {
				return b, tea.Quit
			}

			return b.updatePopup(msg)
		}

		if c, ok := b.tabContent[b.tabActive].(inputCapturer); ok && c.CapturesInput() {
			return b.updateFocused(msg)
		}

		switch msg.String() {
		case "esc":
			return b, tea.Quit
		case "space":
			var cmd tea.Cmd
			b.playerBar, cmd = b.playerBar.Update(msg)

			return b, cmd
		case "1", "2", "3", "4", "5", "6", "7", "8", "9":
			selected, _ := strconv.ParseInt(msg.String(), 10, 64)

			if int(selected) >= len(b.tabName) {
				b.tabActive = len(b.tabName) - 1
			} else {
				b.tabActive = int(selected) - 1
			}

			return b, nil
		}

		return b.updateFocused(msg)
	}

	var popupCmd tea.Cmd
	if b.popup != nil {
		b.popup, popupCmd = b.popup.Update(msg)
	}

	var playerBarCmd tea.Cmd
	b.playerBar, playerBarCmd = b.playerBar.Update(msg)

	return b, tea.Batch(popupCmd, b.updateAllTabs(msg), playerBarCmd)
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

// updatePopup updates the popup model with the given message and returns a
// batch command that runs the popup's Update command.
func (b Base) updatePopup(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.popup, cmd = b.popup.Update(msg)

	return b, cmd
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

		if isLast && gapWidth <= 0 {
			if isActive {
				border.BottomRight = "│"
			} else {
				border.BottomRight = "┤"
			}
		}
		style = style.Border(border)
		renderedTabs = append(renderedTabs, style.Render(t))
	}

	if gapWidth > 0 {
		renderedTabs = append(renderedTabs, renderTabGap(gapWidth))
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

	if b.popup != nil {
		view = overlayCentered(view, popupStyle.Render(b.popup.View().Content))
	}

	v := tea.NewView(view)
	v.AltScreen = true

	if b.popup == nil {
		x := baseStyle.GetPaddingLeft() + playerBoxStyle.GetBorderLeftSize() + playerBoxStyle.GetPaddingLeft()
		y := baseStyle.GetPaddingTop() + lipgloss.Height(row) + lipgloss.Height(content) +
			playerBoxStyle.GetBorderTopSize() + playerBoxStyle.GetPaddingTop()

		for _, img := range playerView.Images {
			img.X += x
			img.Y += y
			v.Images = append(v.Images, img)
		}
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

// overlayCentered overlays the foreground string on top of the background
// string, centered both horizontally and vertically.
func overlayCentered(background, foreground string) string {
	x := max(0, (lipgloss.Width(background)-lipgloss.Width(foreground))/2)
	y := max(0, (lipgloss.Height(background)-lipgloss.Height(foreground))/2)

	return lipgloss.NewCompositor(
		lipgloss.NewLayer(background),
		lipgloss.NewLayer(foreground).X(x).Y(y).Z(1),
	).Render()
}

// renderTabGap extends the tab row's bottom line to the window's right edge.
func renderTabGap(width int) string {
	blank := strings.Repeat(" ", width)
	lines := make([]string, tabRowHeight)

	for i := range lines {
		lines[i] = blank
	}

	lines[len(lines)-1] = strings.Repeat("─", width-1) + lipgloss.RoundedBorder().TopRight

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
