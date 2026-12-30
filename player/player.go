package player

import (
	"fmt"
	"io"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/flac"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/wav"

	"github.com/donkahlero/galdr/jellyfin"
	"github.com/donkahlero/galdr/model"
)

const (
	// sampleRate is the fixed rate of the speaker, every track is
	// resampled to it.
	sampleRate beep.SampleRate = 48000
	// tickInterval is the interval at which the player sends status
	// updates.
	tickInterval = 500 * time.Millisecond
)

var _ Player = (*player)(nil)

// Player is an interface for a music player that can play tracks, toggle
// playback, and provide status updates.
type Player interface {
	Play(t *model.Track) error
	Toggle()
	Cmd() tea.Cmd
}

type player struct {
	jf jellyfin.Jellyfin

	mu   sync.Mutex
	curr *track
	ctrl *beep.Ctrl

	nuSong chan *model.Track
}

func New(jf jellyfin.Jellyfin) (Player, error) {
	if err := speaker.Init(sampleRate, sampleRate.N(time.Second/10)); err != nil {
		return nil, err
	}

	return &player{
		jf:     jf,
		nuSong: make(chan *model.Track, 1),
	}, nil
}

// Play starts playing the given track. It streams the track from the Jellyfin
// server, decodes it, and plays it through the speaker. If another track is
// currently playing, it stops that track before starting the new one.
func (p *player) Play(t *model.Track) error {
	stream, mediaType, err := p.jf.Stream(t)
	if err != nil {
		return err
	}

	streamer, format, err := decode(stream, mediaType)
	if err != nil {
		if cErr := stream.Close(); cErr != nil {
			return cErr
		}

		return err
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	speaker.Clear()

	if p.curr != nil {
		p.curr.close()
	}

	p.curr = &track{
		track:    t,
		streamer: streamer,
		format:   format,
	}
	p.ctrl = &beep.Ctrl{
		Streamer: beep.Seq(
			beep.Resample(4, format.SampleRate, sampleRate, streamer),
			beep.Callback(p.curr.close),
		),
	}

	select {
	case <-p.nuSong:
	default:
	}
	p.nuSong <- t

	speaker.Play(p.ctrl)

	return nil
}

// Toggle pauses or resumes playback of the current track. If no track is
// playing, it does nothing.
func (p *player) Toggle() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.ctrl == nil {
		return
	}

	speaker.Lock()
	p.ctrl.Paused = !p.ctrl.Paused
	speaker.Unlock()
}

// Cmd returns a command that sends status updates and new song notifications.
func (p *player) Cmd() tea.Cmd {
	return func() tea.Msg {
		select {
		case <-time.After(tickInterval):
			p.mu.Lock()
			defer p.mu.Unlock()

			percent, elapsed, total := p.position()

			var t *model.Track
			if p.curr != nil {
				t = p.curr.track
			}

			return StatusMsg{
				Track:   t,
				Status:  p.status(),
				Percent: percent,
				Elapsed: elapsed,
				Total:   total,
			}
		case t := <-p.nuSong:
			return NewSongMsg{
				Track: t,
			}
		}
	}
}

func (p *player) status() Status {
	switch {
	case p.curr == nil:
		return StatusStopped
	case p.ctrl.Paused:
		return StatusPaused
	case !p.ctrl.Paused:
		return StatusPlaying
	default:
		return StatusUnknown
	}
}

func (p *player) position() (float64, time.Duration, time.Duration) {
	if p.curr == nil {
		return 0.0, time.Duration(0), time.Duration(0)
	}

	speaker.Lock()
	pos := p.curr.streamer.Position()
	length := p.curr.streamer.Len()
	speaker.Unlock()

	elapsed := p.curr.format.SampleRate.D(pos)

	if length <= 0 {
		return 0, elapsed, 0
	}

	percent := min(1, max(0, float64(pos)/float64(length)))
	total := p.curr.format.SampleRate.D(length)

	return percent, elapsed, total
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
