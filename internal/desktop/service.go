package desktop

import (
	"context"
	"errors"
	"sync"

	"UlarCli/internal/jobs"
	"UlarCli/internal/video"
)

type Service struct {
	mu                  sync.Mutex
	tools               video.Tools
	startup             error
	pick                func(bool) ([]string, error)
	queue               *jobs.Queue
	draft               []jobs.Inspection
	revision            int
	done                <-chan jobs.Summary
	closing, confirming bool
}

func New(tools video.Tools, startup error, pick func(bool) ([]string, error), changed func(string)) *Service {
	return &Service{tools: tools, startup: startup, pick: pick, queue: jobs.NewQueue(tools, changed)}
}

func (s *Service) ready() error {
	if s.closing || s.confirming {
		return errors.New("close request in progress")
	}
	return s.startup
}

// Start outlives the binding call. The window owns the batch lifetime.
func (s *Service) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ready(); err != nil {
		return err
	}
	done, err := s.queue.Start(context.Background())
	if err == nil {
		s.done = done
	}
	return err
}

func (s *Service) Remove(id string) error          { return s.queue.Remove(id) }
func (s *Service) Move(id string, index int) error { return s.queue.Move(id, index) }
func (s *Service) CancelCurrent(id string) bool    { return s.queue.CancelCurrent(id) }
func (s *Service) CancelBatch() bool               { return s.queue.CancelBatch() }

func (s *Service) Retry(ctx context.Context, id string) (string, error) {
	return s.queue.Retry(ctx, id)
}

type RetryResult struct {
	PreviousID, JobID, Error string
}

func (s *Service) RetryFailed(ctx context.Context) []RetryResult {
	var results []RetryResult
	for _, r := range s.queue.RetryFailed(ctx) {
		results = append(results, RetryResult{r.PreviousID, r.JobID, message(r.Err)})
	}
	return results
}

func (s *Service) ResolveDuration(ctx context.Context, id, decision string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ready(); err != nil {
		return err
	}
	return s.queue.ResolveDuration(ctx, id, decision)
}

// AllowClose is a native lifecycle hook, deliberately outside the bound methods.
func AllowClose(s *Service) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	snapshot := s.queue.Snapshot()
	if !snapshot.Active {
		for _, j := range snapshot.History {
			if j.Status == jobs.Awaiting {
				s.confirming = true
				return false
			}
		}
		s.closing = true
		return true
	}
	s.confirming = true
	return false
}

// ResolveClose waits on the worker from a binding goroutine, never the UI hook.
func (s *Service) ResolveClose(confirm bool) bool {
	s.mu.Lock()
	if !s.confirming {
		s.mu.Unlock()
		return false
	}
	s.confirming = false
	s.closing = confirm
	done := s.done
	s.mu.Unlock()
	if confirm {
		s.queue.CancelBatch()
		if done != nil {
			<-done
		}
		s.queue.CancelReviews()
	}
	return confirm
}
