package jobs

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"UlarCli/internal/filesystem"
)

// Compare existing objects by identity, and future files by parent directory
// identity and basename. This also covers paths through aliased directories.
type location struct {
	path         string
	info, parent os.FileInfo
	owner        *Plan
}

func locate(path string, p *Plan) (location, error) {
	l := location{path: path, owner: p}
	var err error
	l.parent, err = os.Stat(filepath.Dir(path))
	if err != nil {
		return l, err
	}
	l.info, err = os.Stat(path)
	if os.IsNotExist(err) {
		err = nil
	}
	return l, err
}

func (a location) matches(b location) bool {
	if a.info != nil && b.info != nil && os.SameFile(a.info, b.info) {
		return true
	}
	return filepath.Base(a.path) == filepath.Base(b.path) && a.parent != nil && b.parent != nil && os.SameFile(a.parent, b.parent)
}

func checkConflicts(plans []Plan) {
	var inputs, targets []location
	for i := range plans {
		p := &plans[i]
		for _, path := range p.Job.Inputs {
			l, err := locate(path, p)
			if err != nil {
				p.fail(err)
			}
			inputs = append(inputs, l)
		}
	}
	for i := range plans {
		p := &plans[i]
		paths := []string{p.MetadataPath, p.ListPath}
		if !p.Job.Skip {
			paths = append(paths, p.MoviePath)
		}
		for _, path := range paths {
			if path == "" {
				continue
			}
			dest, err := locate(path, p)
			if err != nil {
				p.fail(err)
				continue
			}
			snapshot := filesystem.Snapshot{Path: path, Info: dest.info}
			switch path {
			case p.MoviePath:
				p.movie = snapshot
			case p.ListPath:
				p.list = snapshot
			}
			protected := false
			for _, src := range inputs {
				if dest.matches(src) {
					protected = true
					p.fail(fmt.Errorf("%s: would overwrite input %s", path, src.path))
				}
			}
			for _, other := range targets {
				if dest.matches(other) {
					err := fmt.Errorf("conflicting destinations: %s and %s", path, other.path)
					p.fail(err)
					if p != other.owner {
						other.owner.fail(err)
					}
				}
			}
			targets = append(targets, dest)
			info, err := os.Lstat(path)
			switch {
			case os.IsNotExist(err):
			case err != nil:
				p.fail(err)
			case !info.Mode().IsRegular():
				p.fail(fmt.Errorf("%s: destination must be a regular file, not a link or directory", path))
			case protected:
				// An input conflict cannot be resolved by granting overwrite permission.
			case path == p.ListPath && strings.HasSuffix(strings.ToLower(path), "_info.json"):
				p.fail(fmt.Errorf("%s: cannot replace movie metadata with a concat list", path))
			case path != p.MetadataPath && !p.Job.Overwrite:
				p.fail(fmt.Errorf("%s exists: overwrite approval required", path))
			}
		}
	}
}
