package jobs

import (
	"context"
	"errors"
	"os"
	"slices"

	"UlarCli/internal/filesystem"
	"UlarCli/internal/video"
)

type Inspection struct {
	group    *video.Tools // Shared only by jobs inspected together.
	prepared *execution
	Plan
	Media    []video.Media
	Strategy video.Strategy
}

// Inspect keeps per-job failures in the batch. Call video.CheckTools first.
// Recompute the whole preview after probing because skips change reserved names.
func Inspect(ctx context.Context, tools video.Tools, jobs []Job) []Inspection {
	pending := slices.Clone(jobs)
	for i := range pending {
		pending[i].Skip = false
	}
	plans := validatedPlans(pending)
	results := make([]Inspection, len(jobs))
	for i, p := range plans {
		if p.Err != nil {
			continue
		}
		r := &results[i]
		dir, err := os.Stat(p.Job.Directory)
		if err != nil {
			r.Err = err
			continue
		}
		r.prepared = &execution{dir: dir}
		for _, path := range p.Job.Inputs {
			if ctx.Err() != nil {
				r.Err = ctx.Err()
				break
			}
			info, err := os.Stat(path)
			if err != nil {
				r.Err = errors.Join(r.Err, err)
				continue
			}
			r.prepared.sources = append(r.prepared.sources, filesystem.Snapshot{Path: path, Info: info})
			m, err := tools.Probe(ctx, path)
			if err != nil {
				r.Err = errors.Join(r.Err, err)
				continue
			}
			r.Media = append(r.Media, m)
		}
		if r.Err == nil {
			r.Strategy, r.Err = video.Choose(r.Media)
			plans[i].Job.Skip = r.Strategy.Action == video.Skip
		}
	}
	resolveNames(plans)
	for i, p := range plans {
		p.fail(results[i].Err)
		r := &results[i]
		r.group = &tools
		r.Plan = p
		if p.Err != nil {
			r.prepared = nil
			continue
		}
		e := r.prepared
		e.plan = p
		e.plan.Job = cloneJob(p.Job)
		e.duration = video.Duration(r.Media)
		if e.duration == 0 {
			for _, m := range r.Media {
				if _, err := m.Seconds(); err != nil {
					r.Strategy.Warnings = append(r.Strategy.Warnings, err.Error()+". Input duration unavailable, skipping duration comparison.")
				}
			}
		}
		e.strategy = r.Strategy
		e.strategy.Streams = slices.Clone(r.Strategy.Streams)
		e.strategy.Warnings = slices.Clone(r.Strategy.Warnings)
	}
	return results
}
