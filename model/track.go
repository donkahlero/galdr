package model

import (
	"fmt"
	"io"

	"charm.land/bubbles/v2/list"
	"github.com/google/uuid"
)

var _ list.DefaultItem = (*Track)(nil)

type Track struct {
	ID          uuid.UUID
	Name        string
	Number      int
	Disc        int
	FileName    string
	Data        []byte
	Stream      io.ReadCloser
	ContentType string
}

func (t *Track) String() string {
	if t.Disc > 0 {
		return fmt.Sprintf("%d-%02d %s", t.Disc, t.Number, t.Name)
	}

	return fmt.Sprintf("%02d %s", t.Number, t.Name)
}

func (t *Track) FilterValue() string {
	return t.Name
}

func (t *Track) Title() string {
	return t.Name
}

func (t *Track) Description() string {
	return ""
}

type PlayTrackMessage struct {
	Track     *Track
	Stream    io.ReadCloser
	MediaType string
}
