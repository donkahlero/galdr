package player

import (
	"fmt"
	"io"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/wav"
)

// sampleRate is the fixed rate of the speaker, every track is resampled to it.
const sampleRate beep.SampleRate = 48000

var _ Player = (*player)(nil)

type Player interface {
	// Play decodes rc based on mediaType, e.g. "audio/flac", and closes it after playback.
	Play(rc io.ReadCloser, mediaType string) error
	Toggle()
}

type player struct {
	// current and ctrl are only accessed from the caller's goroutine, except
	// ctrl.Paused, which the speaker reads and must be guarded by speaker.Lock.
	current *track
	ctrl    *beep.Ctrl
}

// track closes its stream exactly once, either when playback ends or when
// another track replaces it. Closing the decoder also closes the body.
type track struct {
	streamer beep.StreamSeekCloser
	once     sync.Once
}

func (t *track) close() {
	t.once.Do(func() {
		t.streamer.Close()
	})
}

func New() (Player, error) {
	if err := speaker.Init(sampleRate, sampleRate.N(time.Second/10)); err != nil {
		return nil, err
	}

	return &player{}, nil
}

// Play stops the current track and plays the new one. If decoding fails, the
// current track keeps playing.
func (p *player) Play(rc io.ReadCloser, mediaType string) error {
	streamer, format, err := decode(rc, mediaType)
	if err != nil {
		rc.Close()

		return err
	}

	// After Clear the speaker no longer reads the old track, so it's safe to close.
	speaker.Clear()

	if p.current != nil {
		p.current.close()
	}

	p.current = &track{
		streamer: streamer,
	}
	p.ctrl = &beep.Ctrl{
		Streamer: beep.Seq(
			beep.Resample(4, format.SampleRate, sampleRate, streamer),
			beep.Callback(p.current.close),
		),
	}

	speaker.Play(p.ctrl)

	return nil
}

func (p *player) Toggle() {
	if p.ctrl == nil {
		return
	}

	speaker.Lock()
	p.ctrl.Paused = !p.ctrl.Paused
	speaker.Unlock()
}

func decode(rc io.ReadCloser, mediaType string) (beep.StreamSeekCloser, beep.Format, error) {
	switch mediaType {
	case "audio/flac", "audio/x-flac":
		return flac.Decode(rc)
	case "audio/mpeg", "audio/mp3":
		return mp3.Decode(rc)
	case "audio/wav", "audio/x-wav", "audio/wave":
		return wav.Decode(rc)
	}

	return nil, beep.Format{}, fmt.Errorf("unsupported media type %q", mediaType)
}
