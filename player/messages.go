package player

import (
	"time"

	"github.com/donkahlero/galdr/model"
)

type PlayMsg struct {
	Track *model.Track
}

type StatusMsg struct {
	Track   *model.Track
	Status  Status
	Percent float64
	Elapsed time.Duration
	Total   time.Duration
}

type NewSongMsg struct {
	Track *model.Track
}
