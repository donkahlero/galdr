package tui

import (
	"charm.land/bubbles/v2/list"

	"github.com/donkahlero/galdr/model"
)

type errMsg struct {
	err error
}

type errorTimeoutMsg struct{}

type artistListMsg struct {
	items []list.Item
}

type trackListMsg struct {
	items []list.Item
}

type artworkMsg struct {
	track   *model.Track
	artwork []byte
}
