package player

import (
	"sync"

	"github.com/gopxl/beep/v2"

	"github.com/donkahlero/galdr/model"
)

type track struct {
	track    *model.Track
	streamer beep.StreamSeekCloser
	format   beep.Format
	once     sync.Once
}

func (t *track) close() {
	t.once.Do(func() {
		t.streamer.Close()
	})
}
