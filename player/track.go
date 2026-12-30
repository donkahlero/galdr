package player

import (
	"sync"

	"github.com/gopxl/beep/v2"

	"github.com/donkahlero/galdr/model"
)

// track is a wrapper around model.Track that adds playback functionality.
type track struct {
	track    *model.Track
	streamer beep.StreamSeekCloser
	format   beep.Format
	once     sync.Once
}

func (t *track) close() {
	t.once.Do(func() {
		if err := t.streamer.Close(); err != nil {
			// TODO: handle error
		}
	})
}
