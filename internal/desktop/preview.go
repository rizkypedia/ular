package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"

	"UlarCli/internal/jobs"
)

type Selection struct {
	Paths       []string
	Directories bool
}

// Normalize is shared by the picker, native drops and explicit preview calls.
func Normalize(paths []string) (Selection, error) {
	var selection Selection
	seen := make(map[string]bool)
	for _, path := range paths {
		if path == "" {
			return Selection{}, errors.New("empty selection path")
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return Selection{}, err
		}
		info, err := os.Stat(abs)
		if err != nil {
			return Selection{}, err
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			return Selection{}, fmt.Errorf("%s: expected a file or directory", abs)
		}
		if len(selection.Paths) > 0 && selection.Directories != info.IsDir() {
			return Selection{}, errors.New("select files or directories separately")
		}
		if seen[abs] {
			return Selection{}, fmt.Errorf("%s: duplicate selection", abs)
		}
		seen[abs] = true
		selection.Directories = info.IsDir()
		selection.Paths = append(selection.Paths, abs)
	}
	return selection, nil
}

func (s *Service) Select(directories bool) (Selection, error) {
	paths, err := s.pick(directories)
	if err != nil {
		return Selection{}, err
	}
	return Normalize(paths)
}

type Preview struct {
	ID   int
	Jobs []Proposal
}

type Proposal struct {
	Directory                       string
	Inputs                          []string
	MoviePath, MetadataPath, Action string
	Warnings                        []string
	ValidationError                 string
	NeedsOverwrite                  bool
}

type Edit struct {
	Index  int
	Inputs []string
	Output *string
}

func (s *Service) Preview(ctx context.Context, operation string, paths []string) (Preview, error) {
	sel, err := Normalize(paths)
	if err != nil {
		return Preview{}, err
	}
	req := jobs.Selection{Paths: sel.Paths, Files: !sel.Directories}
	switch operation {
	case "concat":
		req.Operation = jobs.Concatenate
	case "convert":
		req.Operation = jobs.Convert
	default:
		return Preview{}, fmt.Errorf("unknown operation %q", operation)
	}
	requests, err := jobs.Discover(req)
	if err != nil {
		return Preview{}, err
	}
	return s.inspect(ctx, requests, 0)
}

// Revise accepts only permutations of the selected inputs, including manual
// concat ordering. Name and conflict resolution always runs over the full set.
func (s *Service) Revise(ctx context.Context, id int, edits []Edit) (Preview, error) {
	s.mu.Lock()
	if id != s.revision || len(s.draft) == 0 {
		s.mu.Unlock()
		return Preview{}, errStale
	}
	requests := make([]jobs.Job, len(s.draft))
	for i, in := range s.draft {
		requests[i] = in.Job
	}
	s.mu.Unlock()
	seen := make(map[int]bool)
	for _, edit := range edits {
		if edit.Index < 0 || edit.Index >= len(requests) || seen[edit.Index] {
			return Preview{}, errors.New("invalid or duplicate job index")
		}
		seen[edit.Index] = true
		j := &requests[edit.Index]
		before, after := slices.Clone(j.Inputs), slices.Clone(edit.Inputs)
		slices.Sort(before)
		slices.Sort(after)
		if !slices.Equal(before, after) {
			return Preview{}, errors.New("edited inputs must match the selection")
		}
		j.Inputs, j.Output = edit.Inputs, edit.Output
	}
	return s.inspect(ctx, requests, id)
}

var errStale = errors.New("preview expired, review the selection again")

func (s *Service) inspect(ctx context.Context, requests []jobs.Job, base int) (Preview, error) {
	s.mu.Lock()
	if err := s.ready(); err != nil {
		s.mu.Unlock()
		return Preview{}, err
	}
	if base != 0 && base != s.revision {
		s.mu.Unlock()
		return Preview{}, errStale
	}
	s.revision++
	id := s.revision
	s.draft = nil
	s.mu.Unlock()

	// Prepare potential replacements against these exact snapshots. Enqueue
	// gates every existing destination on explicit approval for this revision.
	for i := range requests {
		requests[i].Overwrite = true
	}
	ins := jobs.Inspect(ctx, s.tools, requests)
	out := Preview{ID: id}
	for _, in := range ins {
		out.Jobs = append(out.Jobs, Proposal{
			Directory: in.Job.Directory, Inputs: in.Job.Inputs,
			MoviePath: in.MoviePath, MetadataPath: in.MetadataPath,
			Action: string(in.Strategy.Action), Warnings: in.Strategy.Warnings,
			ValidationError: message(in.Err), NeedsOverwrite: in.Err == nil && in.ReplacesMovie(),
		})
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return Preview{}, err
	}
	if id != s.revision || s.closing {
		return Preview{}, errStale
	}
	s.draft = ins
	return out, nil
}

// Enqueue accepts whole jobs in preview order. Excluding a job never changes
// the inspected inputs, names or overwrite decisions of its siblings.
func (s *Service) Enqueue(id int, included []int, approved []string, allowDuration bool) ([]string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.ready(); err != nil {
		return nil, err
	}
	if id != s.revision || len(s.draft) == 0 {
		return nil, errStale
	}
	var selected []jobs.Inspection
	previous := -1
	for _, index := range included {
		if index <= previous || index >= len(s.draft) {
			return nil, errors.New("invalid preview selection")
		}
		previous = index
		in := s.draft[index]
		if in.Err != nil {
			return nil, in.Err
		}
		if in.ReplacesMovie() && !slices.Contains(approved, in.MoviePath) {
			return nil, fmt.Errorf("%s: overwrite approval required", in.MoviePath)
		}
		selected = append(selected, in)
	}
	ids, err := s.queue.Enqueue(selected, jobs.DurationPolicy{AllowMismatch: allowDuration})
	if err == nil {
		s.draft = nil
		s.revision++
	}
	return ids, err
}
