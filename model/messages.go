package model

import (
	"time"

	"charm.land/bubbles/v2/list"
)

type ErrMsg struct {
	Err error
}

type ErrorTimeoutMsg struct{}

type ArtistListMsg struct {
	Items []list.Item
}

type TrackListMsg struct {
	Items []list.Item
}

type PlayMsg struct {
	Track *Track
}

type PlayerStatusMsg struct {
	Track   *Track
	Status  Status
	Percent float64
	Elapsed time.Duration
	Total   time.Duration
}

type PlayerNewSongMsg struct {
	Track *Track
}

type ArtworkMsg struct {
	Track   *Track
	Artwork []byte
}
