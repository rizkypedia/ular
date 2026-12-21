package jobs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"sync"

	"UlarCli/internal/video"
)

const (
	Pending Status = "pending"
	Running Status = "running"
)

type JobState struct {
	JobID, RetryOf string
	Status         Status
	Request        Job
	MoviePath      string
	Progress       video.Progress
	Result         Result
}

type Summary struct {
	Results                                         []Result
	Completed, Skipped, Failed, Cancelled, Awaiting int
}

type QueueSnapshot struct {
	Active, Cancelling bool
	Pending, History   []JobState
	Current            *JobState
	Last               *Summary
}

type entry struct {
	state     JobState
	in        Inspection
	previous  *entry
	retried   bool
	review    review
	resolving bool
}

// Queue owns one application session. Pending and current entries themselves
// reserve their directories, independently of the runner's filesystem lock.
type Queue struct {
	mu                     sync.Mutex
	tools                  video.Tools
	changed                func(string)
	next                   uint64
	pending, history       []*entry
	current                *entry
	batch                  context.Context
	stopBatch, stopCurrent context.CancelFunc
	last                   []*entry
}

// changed receives a job ID to refresh via Snapshot (empty for batch changes).
// Calls can overlap and run outside the mutex. Return promptly.
func NewQueue(tools video.Tools, changed func(string)) *Queue {
	return &Queue{tools: tools, changed: changed}
}

func (q *Queue) notify(id string) {
	if q.changed != nil {
		q.changed(id)
	}
}

func cloneValue[T any](p *T) *T {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func cloneJob(j Job) Job {
	j.Inputs = slices.Clone(j.Inputs)
	j.Output, j.Metadata, j.List = cloneValue(j.Output), cloneValue(j.Metadata), cloneValue(j.List)
	return j
}

func cloneResult(r Result) Result {
	r.Warnings = slices.Clone(r.Warnings)
	return r
}

func (e *entry) snapshot() JobState {
	s := e.state
	s.Request = cloneJob(s.Request)
	s.Result = cloneResult(s.Result)
	p := &s.Progress
	p.Speed, p.Percent, p.ETA = cloneValue(p.Speed), cloneValue(p.Percent), cloneValue(p.ETA)
	return s
}

func (q *Queue) Snapshot() QueueSnapshot {
	q.mu.Lock()
	defer q.mu.Unlock()
	s := QueueSnapshot{Active: q.batch != nil, Cancelling: q.stopping()}
	for _, e := range q.pending {
		s.Pending = append(s.Pending, e.snapshot())
	}
	if q.current != nil {
		current := q.current.snapshot()
		s.Current = &current
	}
	for _, e := range q.history {
		s.History = append(s.History, e.snapshot())
	}
	if q.last != nil {
		last := summarize(q.last)
		s.Last = &last
	}
	return s
}

func (q *Queue) stopping() bool {
	return q.batch != nil && q.batch.Err() != nil
}

type DurationPolicy struct {
	AllowMismatch  bool
	NonInteractive bool
}

// Enqueue accepts one jointly inspected selection. An invalid selection leaves
// the queue unchanged. EnqueueBatch keeps per-job inspection errors for Cobra.
func (q *Queue) Enqueue(ins []Inspection, policy DurationPolicy) ([]string, error) {
	return q.enqueue(ins, false, policy)
}

func (q *Queue) EnqueueBatch(ins []Inspection, policy DurationPolicy) ([]string, error) {
	return q.enqueue(ins, true, policy)
}

func (q *Queue) enqueue(ins []Inspection, keepFailures bool, policy DurationPolicy) ([]string, error) {
	if len(ins) == 0 {
		return nil, errors.New("empty selection")
	}
	var entries []*entry
	for _, in := range ins {
		if in.group == nil || in.group != ins[0].group || *in.group != q.tools {
			return nil, errors.New("inspect the selection together with the queue tools before queuing")
		}
		if in.Err != nil && !keepFailures {
			return nil, in.Err
		}
		if in.prepared == nil && in.Err == nil {
			return nil, errors.New("missing execution plan")
		}
		e := newEntry(in)
		e.review.policy = policy
		entries = append(entries, e)
	}
	q.mu.Lock()
	for i, e := range entries {
		if err := q.check(e, entries[:i]); err != nil {
			q.mu.Unlock()
			return nil, err
		}
	}
	var ids []string
	for _, e := range entries {
		ids = append(ids, q.append(e))
	}
	q.mu.Unlock()
	for _, id := range ids {
		q.notify(id)
	}
	return ids, nil
}

func newEntry(in Inspection) *entry {
	if in.prepared != nil {
		in.Plan = in.prepared.plan
	}
	in.Media = nil
	in.Strategy = video.Strategy{}
	in.Job = cloneJob(in.Job)
	return &entry{in: in, state: JobState{Status: Pending, Request: in.Job, MoviePath: in.MoviePath}}
}

func (e *entry) sameDirectory(other *entry) bool {
	a, b := e.in, other.in
	return a.Job.Directory == b.Job.Directory ||
		a.prepared != nil && b.prepared != nil && os.SameFile(a.prepared.dir, b.prepared.dir)
}

func (q *Queue) check(e *entry, siblings []*entry) error {
	if q.stopping() {
		return errors.New("batch cancellation in progress")
	}
	duplicate := fmt.Errorf("%s: directory already queued or running", e.in.Job.Directory)
	if q.current != nil && e.sameDirectory(q.current) {
		return duplicate
	}
	for _, other := range q.history {
		if other.state.Status == Awaiting && e.sameDirectory(other) {
			return fmt.Errorf("%s: directory awaiting approval", e.in.Job.Directory)
		}
	}
	for _, other := range q.pending {
		if e.sameDirectory(other) {
			return duplicate
		}
	}
	for _, other := range siblings {
		if !e.sameDirectory(other) {
			continue
		}
		a, b := e.in.Job, other.in.Job
		if e.in.group != other.in.group || a.Operation != Convert || b.Operation != Convert || slices.Equal(a.Inputs, b.Inputs) {
			return duplicate
		}
	}
	return nil
}

func (q *Queue) append(e *entry) string {
	q.next++
	e.state.JobID = strconv.FormatUint(q.next, 10)
	if e.previous != nil {
		e.previous.retried = true
		e.state.RetryOf = e.previous.state.JobID
	}
	q.pending = append(q.pending, e)
	return e.state.JobID
}

func (q *Queue) Remove(id string) error {
	return q.edit(id, -1)
}

// Move places a pending job at a zero-based pending index.
func (q *Queue) Move(id string, index int) error {
	if index < 0 {
		return errors.New("invalid pending index")
	}
	return q.edit(id, index)
}

func (q *Queue) edit(id string, index int) error {
	q.mu.Lock()
	i := slices.IndexFunc(q.pending, func(e *entry) bool { return e.state.JobID == id })
	if i < 0 || index >= len(q.pending) || q.stopping() {
		q.mu.Unlock()
		return fmt.Errorf("cannot edit job %s: check pending jobs and position", id)
	}
	e := q.pending[i]
	q.pending = slices.Delete(q.pending, i, i+1)
	if index >= 0 {
		q.pending = slices.Insert(q.pending, index, e)
	} else if e.previous != nil {
		e.previous.retried = false
	}
	q.mu.Unlock()
	q.notify(id)
	return nil
}
