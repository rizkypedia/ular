package jobs

import (
	"context"
	"errors"
	"fmt"
	"os"
	"syscall"

	"UlarCli/internal/filesystem"
	"UlarCli/internal/video"
)

type review struct {
	policy      DurationPolicy
	work        filesystem.Workspace
	hold        *filesystem.DirectoryLock
	movie, list filesystem.Snapshot
}

func stagedFile(path string) (filesystem.Snapshot, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return filesystem.Snapshot{}, err
	}
	if !info.Mode().IsRegular() {
		return filesystem.Snapshot{}, fmt.Errorf("unsafe staged file: %s", path)
	}
	return filesystem.Snapshot{Path: path, Info: info}, nil
}

func (v *review) stage(work filesystem.Workspace, namedList bool) error {
	v.work = work
	var err error
	v.movie, err = stagedFile(work.Movie())
	if err != nil {
		return err
	}
	if namedList {
		v.list, err = stagedFile(work.List())
		if err != nil {
			return err
		}
	}
	v.hold, err = work.Hold()
	return err
}

func (v *review) discard(r *Result) {
	if err := v.work.CheckHold(v.hold); err != nil {
		r.warn(err)
	} else {
		r.warn(v.work.Cleanup())
	}
	r.warn(v.hold.Close())
	v.hold = nil
}

func (v *review) publish(ctx context.Context, e *execution, tools video.Tools, r *Result) error {
	lock, err := filesystem.LockDirectory(e.plan.Job.Directory)
	if err != nil {
		return err
	}
	defer func() { r.warn(lock.Close()) }()
	info, err := lock.File().Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, e.dir) {
		return errors.New("movie directory changed")
	}
	if err = v.work.CheckHold(v.hold); err != nil {
		return err
	}
	if err = v.movie.Check(false); err != nil {
		return err
	}
	// Publication of a named list may have succeeded before a movie write failed.
	// Bind a retry to that exact list, without replacing it a second time.
	checked := *e
	if v.list.Path != "" {
		if r.ListPath != "" {
			checked.plan.list = v.list
			checked.plan.list.Path = r.ListPath
		} else if err = v.list.Check(false); err != nil {
			return err
		}
	}
	if err = checked.check(); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	return checked.publish(ctx, tools, v.work, r)
}

func temporary(err error) bool {
	return errors.Is(err, filesystem.ErrBusy) || errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) || errors.Is(err, syscall.EROFS)
}

// ResolveDuration claims a single staged job. Only transient publication
// failures leave it available for another decision.
func (q *Queue) ResolveDuration(ctx context.Context, id, decision string) error {
	if decision != "approve" && decision != "reject" && decision != "cancel" {
		return errors.New("invalid duration decision")
	}
	q.mu.Lock()
	var target *entry
	for _, e := range q.history {
		if e.state.JobID == id && e.state.Status == Awaiting && !e.resolving {
			target = e
			break
		}
	}
	if target == nil {
		q.mu.Unlock()
		return fmt.Errorf("job %s is not available for approval", id)
	}
	target.resolving = true
	r := cloneResult(target.state.Result)
	q.mu.Unlock()

	var retry error
	switch decision {
	case "cancel":
		r.Status, r.Err = Cancelled, context.Canceled
	case "reject":
		r.Status, r.Err = Failed, fmt.Errorf("%s Output rejected.", r.Approval)
	case "approve":
		err := target.review.publish(ctx, target.in.prepared, q.tools, &r)
		switch {
		case temporary(err):
			retry = fmt.Errorf("%w. Output retained. Retry approval or discard it.", err)
			r.Err = retry
		case errors.Is(err, context.Canceled):
			r.Status, r.Err = Cancelled, err
		case err != nil:
			r.Status, r.Err = Failed, fmt.Errorf("%s Publication failed: %w", r.Approval, err)
		default:
			r.Err = nil
			r.Warnings = append(r.Warnings, r.Approval+" Approved interactively.")
		}
	}
	if r.Status != Awaiting {
		target.review.discard(&r)
		r.Approval = ""
	}
	q.mu.Lock()
	target.state.Status, target.state.Result = r.Status, r
	target.resolving = false
	q.mu.Unlock()
	q.notify(id)
	return retry
}

func (q *Queue) CancelReviews() {
	for _, j := range q.Snapshot().History {
		if j.Status == Awaiting {
			q.ResolveDuration(context.Background(), j.JobID, "cancel")
		}
	}
}
