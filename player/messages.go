package player

import (
	"time"

	"github.com/google/uuid"

	"github.com/donkahlero/galdr/model"
)

type PlayMsg struct {
	Track *model.Track
}

type StatusMsg struct {
	nu        bool
	SessionID uuid.UUID
	Track     *model.Track
	Status    Status
	Percent   float64
	Elapsed   time.Duration
	Total     time.Duration
}

type NewSongMsg struct {
	SessionID uuid.UUID
	Track     *model.Track
}

type ErrorMsg struct {
	SessionID uuid.UUID
	Err       error
}
