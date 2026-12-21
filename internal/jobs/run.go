package jobs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"

	"UlarCli/internal/filesystem"
	"UlarCli/internal/video"
)

type Status string

const (
	Awaiting  Status = "awaiting approval"
	Completed Status = "completed"
	Skipped   Status = "skipped"
	Failed    Status = "failed"
	Cancelled Status = "cancelled"
)

type Result struct {
	JobID                             string
	Status                            Status
	MoviePath, MetadataPath, ListPath string
	Warnings                          []string
	Approval                          string
	Err                               error
}

// Retain a private snapshot. Editing an inspection for display cannot grant
// overwrite permission, change its paths or reorder the files under a probe.
type execution struct {
	plan     Plan
	dir      os.FileInfo
	sources  []filesystem.Snapshot
	strategy video.Strategy
	duration float64
}

func (r *Result) warn(err error) {
	if err != nil {
		r.Warnings = append(r.Warnings, err.Error())
	}
}

// Run executes a standalone inspection without a queue to retain staged jobs.
// Outputs that need interactive approval fail before publication.
func (in Inspection) Run(ctx context.Context, id string, tools video.Tools, report func(video.Progress)) Result {
	return in.run(ctx, id, tools, report, &review{policy: DurationPolicy{NonInteractive: true}})
}

// The progress callback must return
// promptly. Cancellation before publication leaves the previous movie intact.
func (in Inspection) run(ctx context.Context, id string, tools video.Tools, report func(video.Progress), review *review) Result {
	r := Result{JobID: id, Status: Failed}
	switch {
	case in.Err != nil:
		r.Err = in.Err
	case in.prepared == nil:
		r.Err = errors.New("inspect the job before execution")
	default:
		r.Warnings = slices.Clone(in.prepared.strategy.Warnings)
		r.Err = in.prepared.run(ctx, tools, report, &r, review)
	}
	if errors.Is(r.Err, context.Canceled) || errors.Is(r.Err, context.DeadlineExceeded) {
		r.Status = Cancelled
	}
	return r
}

func (e *execution) check() error {
	now, err := os.Stat(e.plan.Job.Directory)
	if err != nil {
		return err
	}
	if !os.SameFile(now, e.dir) {
		return fmt.Errorf("directory changed: %s", e.plan.Job.Directory)
	}
	for _, src := range e.sources {
		if err := src.Check(true); err != nil {
			return err
		}
	}
	for _, target := range []filesystem.Snapshot{e.plan.movie, e.plan.list} {
		if target.Path != "" {
			if err := target.Check(false); err != nil {
				return err
			}
		}
	}
	return nil
}

func (e *execution) spaceWarning() error {
	free, err := filesystem.AvailableBytes(e.plan.Job.Directory)
	if err != nil {
		return err
	}
	var size uint64
	for _, src := range e.sources {
		size += uint64(src.Info.Size())
	}
	// Only one staged movie exists. Allow mux overhead or an encoding expansion,
	// plus room for the list and metadata. The old file already consumes space.
	estimate := size + size/20
	if e.strategy.Action == video.Encode {
		estimate = size + size/2
	}
	estimate += 1 << 20
	if estimate > free {
		return fmt.Errorf("%s: estimated %d bytes needed, %d available", e.plan.Job.Directory, estimate, free)
	}
	return nil
}

func (e *execution) run(ctx context.Context, tools video.Tools, report func(video.Progress), r *Result, pending *review) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	p := e.plan
	j := p.Job
	lock, err := filesystem.LockDirectory(j.Directory)
	if err != nil {
		return err
	}
	defer func() { r.warn(lock.Close()) }()
	locked, err := lock.File().Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(locked, e.dir) {
		return fmt.Errorf("directory changed: %s", j.Directory)
	}
	if err := e.check(); err != nil {
		return err
	}
	if err := validate(j); err != nil {
		return err
	}
	r.warn(lock.Recover())
	if err := ctx.Err(); err != nil {
		return err
	}
	if j.Skip {
		r.Status = Skipped
		r.MoviePath = p.MoviePath
		if info, err := os.Lstat(p.MetadataPath); err == nil && info.Mode().IsRegular() {
			r.MetadataPath = p.MetadataPath
			return nil
		}
	} else {
		r.warn(e.spaceWarning())
	}
	work, err := filesystem.NewWorkspace(j.Directory)
	if err != nil {
		if j.Skip {
			r.warn(fmt.Errorf("create metadata %s: %w", p.MetadataPath, err))
			return nil
		}
		return err
	}
	defer func() {
		if pending.hold == nil {
			r.warn(work.Cleanup())
		}
	}()
	if !j.Skip {
		input := j.Inputs[0]
		if j.Operation == Concatenate {
			if err := work.WriteList(j.Inputs); err != nil {
				return err
			}
			input = work.List()
		}
		req := video.Transform{
			JobID: r.JobID, Filename: p.MoviePath,
			Input: input, Output: work.Movie(),
			Concat:   j.Operation == Concatenate,
			Strategy: e.strategy, ExpectedSeconds: e.duration,
		}
		if err := tools.Transform(ctx, req, lock.File(), report); err != nil {
			return err
		}
		output, err := tools.Probe(ctx, work.Movie())
		if err != nil {
			return err
		}
		if err := e.strategy.Verify(output); err != nil {
			return err
		}
		warning, approval, err := video.CheckDuration(output, e.duration, pending.policy.AllowMismatch)
		if err != nil {
			return err
		}
		if warning != "" {
			r.Warnings = append(r.Warnings, warning)
		}
		if err := e.check(); err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if approval != "" {
			if pending.policy.NonInteractive {
				return fmt.Errorf("%s Approval required but no terminal is available.", approval)
			}
			if err := pending.stage(work, p.ListPath != ""); err != nil {
				return err
			}
			r.Status, r.Approval = Awaiting, approval
			return nil
		}
	}
	return e.publish(ctx, tools, work, r)
}

func (e *execution) publish(ctx context.Context, tools video.Tools, work filesystem.Workspace, r *Result) error {
	p := e.plan
	j := p.Job
	if !j.Skip {
		if p.ListPath != "" && r.ListPath == "" {
			if err := p.list.Publish(work.List(), j.Overwrite); err != nil {
				return err
			}
			r.ListPath = p.ListPath
		}
		if err := p.movie.Publish(work.Movie(), j.Overwrite); err != nil {
			return err
		}
		r.MoviePath = p.MoviePath
		r.Status = Completed
	}
	if err := tools.CreateMovieInfo(ctx, p.MoviePath, p.MetadataPath, work); err != nil {
		r.warn(fmt.Errorf("create metadata %s: %w", p.MetadataPath, err))
	} else {
		r.MetadataPath = p.MetadataPath
	}
	return nil
}
