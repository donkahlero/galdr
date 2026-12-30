package player

import (
	"context"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/google/uuid"
	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/speaker"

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
	// reportInterval is the minimum interval between progress reports to
	// the Jellyfin server.
	reportInterval = 10 * time.Second
)

var _ Player = (*player)(nil)

// Player is an interface for a music player that can play tracks, toggle
// playback, and provide status updates.
type Player interface {
	Play(ctx context.Context, tracks ...*model.Track) (id uuid.UUID, status <-chan StatusMsg, errs <-chan error)
	Toggle()
	Cmd(id uuid.UUID, nowPlaying <-chan StatusMsg, errChan <-chan error) tea.Cmd
}

type player struct {
	jf jellyfin.Jellyfin

	mu     sync.Mutex
	curr   *track
	ctrl   *beep.Ctrl
	cancel context.CancelFunc
}

func New(jf jellyfin.Jellyfin) (Player, error) {
	if err := speaker.Init(sampleRate, sampleRate.N(time.Second/10)); err != nil {
		return nil, err
	}

	return &player{
		jf: jf,
	}, nil
}

// Play starts playing the given track. It streams the track from the Jellyfin
// server, decodes it, and plays it through the speaker. If another track is
// currently playing, it stops that track before starting the new one.
func (p *player) Play(ctx context.Context, tracks ...*model.Track) (
	id uuid.UUID, status <-chan StatusMsg, errs <-chan error,
) {
	ctx, cancel := context.WithCancel(ctx)

	s := &session{
		id:     uuid.New(),
		ctx:    ctx,
		status: make(chan StatusMsg),
		errs:   make(chan error),
	}

	p.mu.Lock()

	if p.cancel != nil {
		p.cancel()
	}

	p.cancel = cancel

	if p.curr != nil {
		stopped := p.curr.track
		_, elapsed, _ := p.position(p.curr)

		speaker.Clear()
		p.curr.close()
		p.curr = nil
		p.ctrl = nil

		s.run(func() {
			if err := p.jf.ReportStop(stopped, elapsed); err != nil {
				s.sendErr(err)
			}
		})
	}

	p.mu.Unlock()

	s.run(func() { p.play(s, tracks) })
	s.run(func() { p.watch(s) })

	go func() {
		s.wg.Wait()
		close(s.status)
		close(s.errs)
	}()

	return s.id, s.status, s.errs
}

func (p *player) play(s *session, tracks []*model.Track) {
	for _, t := range tracks {
		if s.ctx.Err() != nil {
			return
		}

		stream, mediaType, err := p.jf.Stream(t)
		if err != nil {
			s.sendErr(err)

			continue
		}

		streamer, format, err := decode(stream, mediaType)
		if err != nil {
			if cErr := stream.Close(); cErr != nil {
				s.sendErr(cErr)
			}

			s.sendErr(err)

			continue
		}

		t := &track{
			track:    t,
			streamer: streamer,
			format:   format,
		}
		done := make(chan struct{})

		p.mu.Lock()

		if s.ctx.Err() != nil {
			p.mu.Unlock()
			t.close()

			return
		}

		p.curr = t
		p.ctrl = &beep.Ctrl{
			Streamer: beep.Seq(
				beep.Resample(4, format.SampleRate, sampleRate, streamer),
				beep.Callback(func() { close(done) }),
			),
		}
		speaker.Play(p.ctrl)

		msg := p.statusMsg(true)

		p.mu.Unlock()

		if !s.sendStatus(msg) {
			return
		}

		if err := p.jf.ReportStart(t.track); err != nil {
			s.sendErr(err)
		}

		select {
		case <-s.ctx.Done():
			return
		case <-done:
		}

		p.mu.Lock()

		if s.ctx.Err() != nil {
			p.mu.Unlock()

			return
		}

		_, elapsed, _ := p.position(t)
		t.close()
		p.curr = nil
		p.ctrl = nil

		p.mu.Unlock()

		if err := p.jf.ReportStop(t.track, elapsed); err != nil {
			s.sendErr(err)
		}
	}
}

func (p *player) watch(s *session) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	var lastReport time.Time
	var lastStatus Status

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}

		p.mu.Lock()

		if s.ctx.Err() != nil {
			p.mu.Unlock()

			return
		}

		msg := p.statusMsg(false)

		p.mu.Unlock()

		if !s.sendStatus(msg) {
			return
		}

		if msg.Track == nil {
			continue
		}

		if msg.Status == lastStatus && time.Since(lastReport) < reportInterval {
			continue
		}

		lastStatus = msg.Status
		lastReport = time.Now()

		if err := p.jf.ReportProgress(msg.Track, msg.Elapsed, msg.Status == StatusPaused); err != nil {
			s.sendErr(err)
		}
	}
}

func (p *player) statusMsg(nu bool) StatusMsg {
	if p.curr == nil {
		return StatusMsg{
			Status: StatusStopped,
		}
	}

	status := StatusPlaying
	if p.ctrl.Paused {
		status = StatusPaused
	}

	percent, elapsed, total := p.position(p.curr)

	return StatusMsg{
		nu:      nu,
		Track:   p.curr.track,
		Status:  status,
		Percent: percent,
		Elapsed: elapsed,
		Total:   total,
	}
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
func (p *player) Cmd(id uuid.UUID, nowPlaying <-chan StatusMsg, errChan <-chan error) tea.Cmd {
	if nowPlaying == nil && errChan == nil {
		return nil
	}

	return func() tea.Msg {
		for nowPlaying != nil || errChan != nil {
			select {
			case status, ok := <-nowPlaying:
				if !ok {
					nowPlaying = nil

					continue
				}

				if status.nu {
					return NewSongMsg{
						SessionID: id,
						Track:     status.Track,
					}
				}

				return status
			case err, ok := <-errChan:
				if !ok {
					errChan = nil

					continue
				}

				return ErrorMsg{
					SessionID: id,
					Err:       err,
				}
			}
		}

		return nil
	}
}

func (p *player) position(t *track) (float64, time.Duration, time.Duration) {
	if t == nil {
		return 0.0, time.Duration(0), time.Duration(0)
	}

	speaker.Lock()
	pos := t.streamer.Position()
	length := t.streamer.Len()
	speaker.Unlock()

	elapsed := t.format.SampleRate.D(pos)

	if length <= 0 {
		return 0, elapsed, 0
	}

	percent := min(1, max(0, float64(pos)/float64(length)))
	total := t.format.SampleRate.D(length)

	return percent, elapsed, total
}
