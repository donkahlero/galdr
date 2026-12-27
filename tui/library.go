package tui

import (
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/donkahlero/galdr/jellyfin"
	"github.com/donkahlero/galdr/model"
)

var (
	artistBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 1).
		Margin(0, 0)
	trackBoxStyle = lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(1, 1).
		Margin(0, 0)
)

type library struct {
	width       int
	height      int
	artistWidth int

	artistList   list.Model
	trackList    list.Model
	trackFocused bool

	jf jellyfin.Jellyfin
}

func Library() library {
	delegate := list.NewDefaultDelegate()
	delegate.ShowDescription = false

	artistList := list.New(nil, delegate, 0, 0)
	artistList.Title = "Artists"
	artistList.SetShowHelp(false)

	trackList := list.New(nil, delegate, 0, 0)
	trackList.Title = "Tracks"
	trackList.SetShowHelp(true)

	return library{
		artistList: artistList,
		trackList:  trackList,
	}
}

func (l library) Init() tea.Cmd {
	return nil
}

func (l library) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		l.width = msg.Width
		l.height = msg.Height

		l.artistWidth = l.width / 4

		l.artistList.SetSize(l.artistWidth-4, l.height-4)
		l.trackList.SetSize(l.width-l.artistWidth-4, l.height-4)

		return l, nil
	case tea.KeyPressMsg:
		if l.capturesInput() {
			return l.updateFocusedList(msg)
		}

		switch msg.String() {
		case "tab":
			l.trackFocused = !l.trackFocused

			return l, nil
		case "enter":
			if l.trackFocused {
				selected, ok := l.trackList.SelectedItem().(*model.Track)
				if !ok {
					return l, nil
				}

				return l, playTrack(l.jf, selected)
			}

			selected, ok := l.artistList.SelectedItem().(*model.Artist)
			if !ok {
				return l, nil
			}

			l.trackFocused = true

			return l, getTrackListItems(l.jf, selected)
		}

		return l.updateFocusedList(msg)
	case jellyfinReadyMsg:
		l.jf = msg.jf

		return l, getArtistListItems(l.jf)
	case model.ArtistListMsg:
		return l, l.artistList.SetItems(msg.Items)
	case model.TrackListMsg:
		l.trackList.ResetSelected()

		return l, l.trackList.SetItems(msg.Items)
	}

	var artistListCmd tea.Cmd
	var trackListCmd tea.Cmd

	l.artistList, artistListCmd = l.artistList.Update(msg)
	l.trackList, trackListCmd = l.trackList.Update(msg)

	return l, tea.Batch(artistListCmd, trackListCmd)
}

func (l library) updateFocusedList(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	if l.trackFocused {
		l.trackList, cmd = l.trackList.Update(msg)
	} else {
		l.artistList, cmd = l.artistList.Update(msg)
	}

	return l, cmd
}

func (l library) capturesInput() bool {
	return l.artistList.FilterState() == list.Filtering || l.trackList.FilterState() == list.Filtering
}

func (l library) View() tea.View {
	artistBox := artistBoxStyle.Width(l.artistWidth).Height(l.height)
	trackBox := trackBoxStyle.Width(l.width - l.artistWidth).Height(l.height)

	if l.trackFocused {
		artistBox = artistBox.BorderForeground(inactiveColor)
	} else {
		trackBox = trackBox.BorderForeground(inactiveColor)
	}

	res := lipgloss.JoinHorizontal(
		lipgloss.Top,
		artistBox.Render(l.artistList.View()),
		trackBox.Render(l.trackList.View()),
	)

	return tea.NewView(lipgloss.Place(l.width, l.height, lipgloss.Left, lipgloss.Top, res))
}

func getArtistListItems(jf jellyfin.Jellyfin) tea.Cmd {
	return func() tea.Msg {
		albumArtist, err := jf.AlbumArtists()
		if err != nil {
			return model.ErrMsg{
				Err: err,
			}
		}

		res := make([]list.Item, len(albumArtist))

		for i, aa := range albumArtist {
			res[i] = aa
		}

		return model.ArtistListMsg{
			Items: res,
		}
	}
}

func getTrackListItems(jf jellyfin.Jellyfin, artist *model.Artist) tea.Cmd {
	return func() tea.Msg {
		res := make([]list.Item, 0)

		albums, err := jf.Albums(artist)
		if err != nil {
			return model.ErrMsg{
				Err: err,
			}
		}

		for _, a := range albums {
			res = append(res, a)

			tracks, err := jf.Tracks(a)
			if err != nil {
				return model.ErrMsg{
					Err: err,
				}
			}

			for _, t := range tracks {
				res = append(res, t)
			}
		}

		return model.TrackListMsg{
			Items: res,
		}
	}
}

func playTrack(jf jellyfin.Jellyfin, track *model.Track) tea.Cmd {
	return func() tea.Msg {
		stream, mediaType, err := jf.Stream(track)
		if err != nil {
			return model.ErrMsg{
				Err: err,
			}
		}

		return model.PlayTrackMsg{
			Track:     track,
			Stream:    stream,
			MediaType: mediaType,
		}
	}
}
