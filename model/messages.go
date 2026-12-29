package model

import (
	"io"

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

type PlayTrackMsg struct {
	Track     *Track
	Stream    io.ReadCloser
	MediaType string
}

type ArtworkMsg struct {
	Track   *Track
	Artwork []byte
}
