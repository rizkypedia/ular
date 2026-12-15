package jobs

import (
	"fmt"
	"path/filepath"
	"slices"

	"UlarCli/internal/filesystem"
)

type Operation int

const (
	Concatenate Operation = iota
	Convert
)

// A selection represents either explicit parts or directories, never a mixture.
type Selection struct {
	Operation Operation
	Paths     []string
	Files     bool
	Batch     bool
}

type Job struct {
	Operation      Operation
	Directory      string
	Inputs         []string
	Explicit       bool
	DiscoveryError error
	// Skip is set after probing a compatible standalone MP4.
	Skip bool
	// Nil means unspecified. An explicitly empty name must fail validation.
	Output, Metadata, List *string
	Overwrite              bool
}

func Discover(s Selection) ([]Job, error) {
	if s.Operation != Concatenate && s.Operation != Convert {
		return nil, fmt.Errorf("unknown operation %d", s.Operation)
	}
	if len(s.Paths) == 0 {
		return nil, fmt.Errorf("select at least one file or directory")
	}
	paths := slices.Clone(s.Paths)
	for i, path := range paths {
		if path == "" {
			return nil, fmt.Errorf("empty selection path")
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return nil, err
		}
		paths[i] = abs
	}
	if s.Batch {
		if s.Files || s.Operation != Concatenate || len(paths) != 1 {
			return nil, fmt.Errorf("batch requires one parent directory for concatenation")
		}
		dirs, err := filesystem.BatchDirectories(paths[0])
		if err != nil {
			return nil, err
		}
		paths = dirs
	}
	var jobs []Job
	add := func(dir string, inputs []string, err error) {
		base := Job{Operation: s.Operation, Directory: dir, Explicit: s.Files, DiscoveryError: err}
		if s.Operation == Convert && err == nil && len(inputs) > 0 {
			for _, path := range inputs {
				job := base
				job.Directory = filepath.Dir(path)
				job.Inputs = []string{path}
				jobs = append(jobs, job)
			}
			return
		}
		if s.Operation == Concatenate {
			filesystem.NaturalOrder(inputs)
		}
		base.Inputs = inputs
		jobs = append(jobs, base)
	}
	if s.Files {
		add(filepath.Dir(paths[0]), paths, nil)
	} else {
		for _, dir := range paths {
			inputs, err := filesystem.Scan(dir, s.Operation == Concatenate)
			add(dir, inputs, err)
		}
	}
	return jobs, nil
}
