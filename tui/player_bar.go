package tui

import (
	"fmt"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/donkahlero/jellypod/model"
	"github.com/donkahlero/jellypod/player"
)

const playerTickInterval = 500 * time.Millisecond

type playerTickMsg struct{}

type playerBar struct {
	player player.Player
	err    error

	elapsed  time.Duration
	total    time.Duration
	progress progress.Model
}

func PlayerBar() (playerBar, error) {
	p, err := player.New()
	if err != nil {
		return playerBar{}, err
	}

	return playerBar{
		player: p,
		progress: progress.New(
			progress.WithDefaultBlend(),
			progress.WithoutPercentage(),
		),
	}, nil
}

func (p playerBar) Init() tea.Cmd {
	return playerTick()
}

func (p playerBar) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.progress.SetWidth(max(0, msg.Width-lipgloss.Width(p.timeView())-1))

		return p, nil
	case model.PlayTrackMessage:
		p.err = p.player.Play(msg.Stream, msg.MediaType)

		return p, nil
	case model.ErrMsg:
		p.err = msg.Err

		return p, nil
	case playerTickMsg:
		var percent float64
		percent, p.elapsed, p.total = p.player.Position()

		return p, tea.Batch(playerTick(), p.progress.SetPercent(percent))
	}

	var cmd tea.Cmd
	p.progress, cmd = p.progress.Update(msg)

	return p, cmd
}

func (p playerBar) View() tea.View {
	if p.err != nil {
		return tea.NewView(errorStyle.Render(p.err.Error()))
	}

	return tea.NewView(p.progress.View() + " " + p.timeView())
}

func (p playerBar) timeView() string {
	return formatDuration(p.elapsed) + " / " + formatDuration(p.total)
}

func formatDuration(d time.Duration) string {
	s := int(d.Seconds())

	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}

func playerTick() tea.Cmd {
	return tea.Tick(playerTickInterval, func(time.Time) tea.Msg {
		return playerTickMsg{}
	})
}
