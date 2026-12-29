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
	"github.com/donkahlero/galdr/model"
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
	errorTimeout    = 10 * time.Second
	statusBarHeight = 1
)

type base struct {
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

func Base() (base, error) {
	playerBar, err := PlayerBar()
	if err != nil {
		return base{}, err
	}

	ret := base{
		playerBar: playerBar,
		tabName: []string{
			"Library",
			"iPod",
		},
		tabContent: []tea.Model{
			Library(),
			ipod{},
		},
	}

	if !config.Complete() {
		ret.popup = ConfigWizard()
	}

	return ret, nil
}

func (b base) Init() tea.Cmd {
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

func (b base) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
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
	case model.ErrMsg:
		if errors.Is(msg.Err, errWizard) {
			var initCmd tea.Cmd
			if b.popup == nil {
				b.popup = ConfigWizard()
				initCmd = b.popup.Init()
			}

			var popupCmd tea.Cmd
			b.popup, popupCmd = b.popup.Update(msg)

			return b, tea.Batch(initCmd, popupCmd)
		}

		b.errs = append(b.errs, msg.Err)

		return b, timeoutErr()
	case model.ErrorTimeoutMsg:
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

		if c, ok := b.tabContent[b.tabActive].(inputCapturer); ok && c.capturesInput() {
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

func (b base) updateAllTabs(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, len(b.tabContent))
	for i := range b.tabContent {
		b.tabContent[i], cmds[i] = b.tabContent[i].Update(msg)
	}

	return tea.Batch(cmds...)
}

func (b base) updatePopup(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.popup, cmd = b.popup.Update(msg)

	return b, cmd
}

func (b base) updateFocused(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	b.tabContent[b.tabActive], cmd = b.tabContent[b.tabActive].Update(msg)

	return b, cmd
}

func (b base) View() tea.View {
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
func (b base) windowSize() (int, int) {
	return max(0, b.width-baseStyle.GetHorizontalFrameSize()),
		max(0, b.height-baseStyle.GetVerticalFrameSize()-tabRowHeight-statusBarHeight)
}

type inputCapturer interface {
	capturesInput() bool
}

type jellyfinReadyMsg struct {
	jf jellyfin.Jellyfin
}

func connectJellyfin() tea.Msg {
	jf, err := jellyfin.New()
	if err != nil {
		return model.ErrMsg{
			Err: err,
		}
	}

	if err := jf.Login(); err != nil {
		return model.ErrMsg{
			Err: err,
		}
	}

	return jellyfinReadyMsg{jf}
}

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

func tabBorderWithBottom(left, middle, right string) lipgloss.Border {
	border := lipgloss.RoundedBorder()
	border.BottomLeft = left
	border.Bottom = middle
	border.BottomRight = right
	return border
}

func timeoutErr() tea.Cmd {
	return tea.Tick(errorTimeout, func(time.Time) tea.Msg {
		return model.ErrorTimeoutMsg{}
	})
}
