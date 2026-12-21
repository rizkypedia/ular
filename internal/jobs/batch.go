package jobs

import (
	"context"
	"errors"

	"UlarCli/internal/video"
)

func summarize(entries []*entry) Summary {
	var s Summary
	for _, e := range entries {
		r := cloneResult(e.state.Result)
		s.Results = append(s.Results, r)
		switch r.Status {
		case Awaiting:
			s.Awaiting++
		case Completed:
			s.Completed++
		case Skipped:
			s.Skipped++
		case Failed:
			s.Failed++
		case Cancelled:
			s.Cancelled++
		}
	}

	return s
}

// Start returns a single summary after the last runner has released its lock.
func (q *Queue) Start(ctx context.Context) (<-chan Summary, error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.batch != nil {
		return nil, errors.New("batch already running")
	}
	if len(q.pending) == 0 {
		return nil, errors.New("no pending jobs")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	q.batch, q.stopBatch = context.WithCancel(ctx)
	done := make(chan Summary, 1)
	go q.work(done)
	return done, nil
}

// CancelCurrent requires the displayed ID so a late click cannot stop its successor.
func (q *Queue) CancelCurrent(id string) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.current == nil || q.current.state.JobID != id {
		return false
	}
	q.stopCurrent()
	return true
}

func (q *Queue) CancelBatch() bool {
	q.mu.Lock()
	if q.batch == nil || q.stopping() {
		q.mu.Unlock()
		return false
	}
	q.stopBatch()
	q.mu.Unlock()
	q.notify("")
	return true
}

func (q *Queue) work(done chan<- Summary) {
	var batch []*entry
	for {
		q.mu.Lock()
		if len(q.pending) == 0 {
			if q.stopping() {
				// Only cancel outstanding approvals from this batch.
				var ids []string
				for _, e := range batch {
					if e.state.Status == Awaiting {
						ids = append(ids, e.state.JobID)
					}
				}
				q.mu.Unlock()
				for _, id := range ids {
					q.ResolveDuration(context.Background(), id, "cancel")
				}
				q.mu.Lock()
			}
			q.last = batch
			summary := summarize(batch)
			q.stopBatch()
			q.batch, q.stopBatch = nil, nil
			q.mu.Unlock()
			done <- summary
			close(done)
			q.notify("")
			return
		}
		e := q.pending[0]
		q.pending[0] = nil
		q.pending = q.pending[1:]
		id := e.state.JobID
		result := Result{JobID: id, Status: Cancelled, Err: q.batch.Err()}
		if result.Err == nil {
			ctx, cancel := context.WithCancel(q.batch)
			q.current, q.stopCurrent = e, cancel
			e.state.Status = Running
			q.mu.Unlock()
			q.notify(id)
			result = e.in.run(ctx, id, q.tools, q.progress, &e.review)
			q.mu.Lock()
			if result.Status == Awaiting && ctx.Err() != nil {
				result.Status, result.Err, result.Approval = Cancelled, ctx.Err(), ""
				q.mu.Unlock()
				e.review.discard(&result)
				q.mu.Lock()
			}
			cancel()
			q.current, q.stopCurrent = nil, nil
		}
		// The runner may have published successfully just before cancellation.
		e.state.Status, e.state.Result = result.Status, result
		q.history = append(q.history, e)
		batch = append(batch, e)
		q.mu.Unlock()
		q.notify(id)
	}
}

func (q *Queue) progress(p video.Progress) {
	q.mu.Lock()
	q.current.state.Progress = p
	q.mu.Unlock()
	q.notify(p.JobID)
}
