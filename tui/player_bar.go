package tui

import (
	"bytes"
	"fmt"
	"image"
	"strings"
	"time"

	"charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/donkahlero/galdr/jellyfin"
	"github.com/donkahlero/galdr/model"
	"github.com/donkahlero/galdr/player"
)

const (
	playerTickInterval = 500 * time.Millisecond
	artworkGap         = 2
)

type playerTickMsg struct{}

type playerBar struct {
	jf     jellyfin.Jellyfin
	player player.Player

	width      int
	height     int
	imgSupport tea.ImageSupportMsg

	curr        *model.Track
	artwork     image.Image
	artworkCols int

	status   model.Status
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
		status: model.StatusUnknown,
		progress: progress.New(
			progress.WithDefaultBlend(),
			progress.WithoutPercentage(),
		),
	}, nil
}

func (p playerBar) Init() tea.Cmd {
	return tea.Batch(playerTick(), tea.RequestImageSupport)
}

func (p playerBar) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		p.width = msg.Width
		p.height = msg.Height
		p.updateLayout()

		if p.curr != nil {
			return p, p.getArtwork(p.curr)
		}

		return p, nil
	case tea.ImageSupportMsg:
		p.imgSupport = msg
		p.updateLayout()

		return p, nil
	case jellyfinReadyMsg:
		p.jf = msg.jf

		return p, nil
	case model.PlayMsg:
		if err := p.player.Play(msg.Stream, msg.MediaType); err != nil {
			return p, func() tea.Msg {
				return model.ErrMsg{Err: err}
			}
		}

		p.curr = msg.Track

		return p, p.getArtwork(msg.Track)
	case model.ArtworkMsg:
		if msg.Track != p.curr {
			return p, nil
		}

		img, _, err := image.Decode(bytes.NewReader(msg.Artwork))
		if err != nil {
			return p, func() tea.Msg {
				return model.ErrMsg{Err: fmt.Errorf("decode artwork of %s: %w", msg.Track, err)}
			}
		}

		p.artwork = img
		p.updateLayout()

		return p, nil
	case playerTickMsg:
		var percent float64
		percent, p.elapsed, p.total = p.player.Position()

		p.status = p.player.Status()

		return p, tea.Batch(playerTick(), p.progress.SetPercent(percent))
	case tea.KeyPressMsg:
		switch msg.String() {
		case "space":
			p.player.Toggle()

			return p, nil
		default:
			return p, nil
		}
	}

	var cmd tea.Cmd
	p.progress, cmd = p.progress.Update(msg)

	return p, cmd
}

func (p *playerBar) updateLayout() {
	p.artworkCols = 0
	if p.artwork != nil && p.height > 0 {
		p.artworkCols, _ = p.imgSupport.ImageSize(p.artwork, 0, p.height)
	}

	p.progress.SetWidth(
		max(0,
			p.width-p.artworkOffset()-lipgloss.Width(p.timeView())-1,
		) - lipgloss.Width(p.status.Icon()) - 1,
	)
}

func (p playerBar) artworkOffset() int {
	if p.artworkCols == 0 {
		return 0
	}

	return p.artworkCols + artworkGap
}

func (p playerBar) View() tea.View {
	artworkOffset := strings.Repeat(" ", p.artworkOffset())

	var sb strings.Builder

	if p.curr != nil {
		if p.curr.Album != nil {
			if p.curr.Album.Artist != nil {
				// Artist
				sb.WriteString(artworkOffset)
				sb.WriteString(p.curr.Album.Artist.Name)
				sb.WriteRune('\n')
			}

			// Album
			sb.WriteString(artworkOffset)
			sb.WriteString(p.curr.Album.Name)
			sb.WriteRune('\n')
		}

		// Track
		sb.WriteString(artworkOffset)
		sb.WriteString(p.curr.Name)
		sb.WriteRune('\n')
		sb.WriteRune('\n')
	}

	sb.WriteString(artworkOffset)
	sb.WriteString(p.status.Icon() + " ")
	sb.WriteString(p.progress.View() + " " + p.timeView())
	sb.WriteRune('\n')

	sb.WriteString(lipgloss.Place(p.width, 1, lipgloss.Right, lipgloss.Center, p.status.String()))

	v := tea.NewView(lipgloss.Place(p.width, p.height, lipgloss.Center, lipgloss.Bottom, sb.String()))

	if p.artwork != nil && p.artworkCols > 0 {
		v.Images = []tea.Image{{
			Image:  p.artwork,
			Width:  p.artworkCols,
			Height: p.height,
		}}
	}

	return v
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

func (p playerBar) getArtwork(track *model.Track) tea.Cmd {
	if p.jf == nil || p.height <= 0 {
		return nil
	}

	jf := p.jf
	cellHeight := p.imgSupport.CellHeight
	if cellHeight <= 0 {
		cellHeight = 20
	}
	size := int32(p.height * cellHeight)

	return func() tea.Msg {
		artwork, err := jf.Artwork(track, size, size)
		if err != nil {
			return model.ErrMsg{
				Err: err,
			}
		}

		return model.ArtworkMsg{
			Track:   track,
			Artwork: artwork,
		}
	}
}
