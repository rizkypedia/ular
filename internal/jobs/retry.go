package jobs

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"

	"UlarCli/internal/filesystem"
)

// RetryResult associates a new attempt or a validation error with its failure.
type RetryResult struct {
	PreviousID, JobID string
	Err               error
}

func (q *Queue) Retry(ctx context.Context, id string) (string, error) {
	if id == "" {
		return "", errors.New("missing job ID")
	}
	results := q.retry(ctx, id)
	if len(results) == 0 {
		return "", fmt.Errorf("job %s is not a current failure", id)
	}
	return results[0].JobID, results[0].Err
}

// RetryFailed retries only the latest failed attempt of each job in session order.
func (q *Queue) RetryFailed(ctx context.Context) []RetryResult {
	return q.retry(ctx, "")
}

func (q *Queue) retry(ctx context.Context, id string) []RetryResult {
	q.mu.Lock()
	var failed []*entry
	var requests []Job
	for _, e := range q.history {
		if e.state.Status != Failed || e.retried || (id != "" && e.state.JobID != id) {
			continue
		}
		j := cloneJob(e.state.Request)
		// A lone retry must keep a suffix allocated to resolve sibling collisions.
		if j.Output == nil && !j.Skip && e.in.MoviePath != "" {
			name := filepath.Base(e.in.MoviePath)
			j.Output = &name
		}
		failed = append(failed, e)
		requests = append(requests, j)
	}
	q.mu.Unlock()

	// Probing can be slow. Check reservations and retry eligibility again at
	// insertion, without holding the queue mutex during filesystem operations.
	ins := Inspect(ctx, q.tools, requests)
	results := make([]RetryResult, len(ins))
	for i, in := range ins {
		results[i].PreviousID = failed[i].state.JobID
		results[i].Err = retryError(failed[i].in, in)
	}

	q.mu.Lock()
	var accepted []*entry
	var acceptedIndices []int
	for i, in := range ins {
		r := &results[i]
		if r.Err != nil {
			continue
		}
		e := newEntry(in)
		e.previous = failed[i]
		e.in.group = e.previous.in.group
		switch {
		case ctx.Err() != nil:
			r.Err = ctx.Err()
		case e.previous.retried:
			r.Err = errors.New("job already retried")
		default:
			r.Err = q.check(e, accepted)
		}
		if r.Err == nil {
			accepted = append(accepted, e)
			acceptedIndices = append(acceptedIndices, i)
		}
	}
	for i, e := range accepted {
		results[acceptedIndices[i]].JobID = q.append(e)
	}
	q.mu.Unlock()
	for _, e := range accepted {
		q.notify(e.state.JobID)
	}
	return results
}

func retryError(old, fresh Inspection) error {
	if fresh.Err != nil {
		return fresh.Err
	}
	// A saved overwrite flag is only valid for the exact object approved.
	check := func(before, after filesystem.Snapshot) error {
		if after.Info == nil {
			return nil
		}
		if old.prepared == nil || before.Path != after.Path || !before.Matches(after.Info) {
			return fmt.Errorf("%s: destination changed, review and approve replacement again", after.Path)
		}
		return nil
	}
	return errors.Join(check(old.movie, fresh.movie), check(old.list, fresh.list))
}
