package player

import (
	"context"
	"sync"

	"github.com/google/uuid"
)

type session struct {
	id     uuid.UUID
	ctx    context.Context
	wg     sync.WaitGroup
	status chan StatusMsg
	errs   chan error
}

func (s *session) run(f func()) {
	s.wg.Add(1)

	go func() {
		defer s.wg.Done()
		f()
	}()
}

func (s *session) sendStatus(msg StatusMsg) bool {
	msg.SessionID = s.id

	select {
	case s.status <- msg:
		return true
	case <-s.ctx.Done():
		return false
	}
}

func (s *session) sendErr(err error) {
	select {
	case s.errs <- err:
	case <-s.ctx.Done():
	}
}
