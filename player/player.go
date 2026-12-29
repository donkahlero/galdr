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

	"github.com/donkahlero/galdr/model"
)

// sampleRate is the fixed rate of the speaker, every track is resampled to it.
const sampleRate beep.SampleRate = 48000

var _ Player = (*player)(nil)

type Player interface {
	Play(rc io.ReadCloser, mediaType string) error
	Toggle()
	Position() (float64, time.Duration, time.Duration)
	Status() model.Status
}

type player struct {
	current *track
	ctrl    *beep.Ctrl
}

// track closes its stream exactly once, either when playback ends or when
// another track replaces it. Closing the decoder also closes the body.
type track struct {
	streamer beep.StreamSeekCloser
	format   beep.Format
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

	speaker.Clear()

	if p.current != nil {
		p.current.close()
	}

	p.current = &track{
		streamer: streamer,
		format:   format,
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

func (p *player) Position() (float64, time.Duration, time.Duration) {
	if p.current == nil {
		return 0.0, time.Duration(0), time.Duration(0)
	}

	speaker.Lock()
	pos := p.current.streamer.Position()
	length := p.current.streamer.Len()
	speaker.Unlock()

	elapsed := p.current.format.SampleRate.D(pos)

	if length <= 0 {
		return 0, elapsed, 0
	}

	percent := min(1, max(0, float64(pos)/float64(length)))
	total := p.current.format.SampleRate.D(length)

	return percent, elapsed, total
}

func (p *player) Status() model.Status {
	switch {
	case p.current == nil:
		return model.StatusStopped
	case p.ctrl.Paused:
		return model.StatusPaused
	case !p.ctrl.Paused:
		return model.StatusPlaying
	default:
		return model.StatusUnknown
	}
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
