package jobs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"UlarCli/internal/filesystem"
)

type Plan struct {
	movie, list                       filesystem.Snapshot
	Job                               Job
	MoviePath, MetadataPath, ListPath string
	Err                               error
}

func (p *Plan) fail(err error) {
	if err != nil {
		p.Err = errors.Join(p.Err, err)
	}
}

func validate(j Job) error {
	if j.DiscoveryError != nil {
		return j.DiscoveryError
	}
	if len(j.Inputs) == 0 {
		return fmt.Errorf("%s: no video inputs", j.Directory)
	}
	if j.Operation != Convert && j.Operation != Concatenate {
		return fmt.Errorf("unknown operation %d", j.Operation)
	}
	if j.Operation == Convert && (len(j.Inputs) != 1 || j.List != nil || j.Metadata != nil) {
		return errors.New("Convert requires one file per job and no list or metadata override")
	}
	// A compatible MP4 may skip destination planning after probing.
	if j.Output != nil && !validName(movieName(*j.Output)) {
		return fmt.Errorf("invalid output filename %q", *j.Output)
	}
	if j.Skip && (j.Operation != Convert || !strings.EqualFold(filepath.Ext(j.Inputs[0]), ".mp4")) {
		return errors.New("only a compatible standalone MP4 can be skipped")
	}
	dir, err := os.Stat(j.Directory)
	if err != nil {
		return err
	}
	var problems []error
	ext := filepath.Ext(j.Inputs[0])
	for _, path := range j.Inputs {
		if err := filesystem.ValidateInput(path); err != nil {
			problems = append(problems, err)
			continue
		}
		parent, err := os.Stat(filepath.Dir(path))
		if err != nil {
			problems = append(problems, err)
		} else if !os.SameFile(dir, parent) {
			problems = append(problems, fmt.Errorf("%s: expected a file in %s", path, j.Directory))
		}
		if !strings.EqualFold(ext, filepath.Ext(path)) {
			problems = append(problems, fmt.Errorf("%s: expected %s parts", path, ext))
		}
	}
	if len(problems) == 0 && j.Operation == Concatenate && len(j.Inputs) < 2 {
		return fmt.Errorf("%s: need at least two parts; use Convert for a single video", j.Directory)
	}
	return errors.Join(problems...)
}

func validName(name string) bool {
	return strings.TrimSpace(name) != "" && name != "." && name != ".." && len(name) <= 255 && utf8.ValidString(name) && !strings.ContainsAny(name, `/\`) && strings.IndexFunc(name, unicode.IsControl) < 0
}

func movieName(name string) string {
	for strings.EqualFold(filepath.Ext(name), ".mp4") {
		name = strings.TrimSuffix(name, filepath.Ext(name))
	}
	if !validName(name) {
		return ""
	}
	return name + ".mp4"
}

func (p *Plan) destination(kind, name string) string {
	if !validName(name) {
		p.fail(fmt.Errorf("%s: invalid %s filename %q", p.Job.Directory, kind, name))
		return ""
	}
	return filepath.Join(p.Job.Directory, name)
}

// Reserve both the generated target and an MP4 source that must survive.
// A converted MP4 may itself collide with a video named "name-converted".
func conversionStem(src string, suffix bool) string {
	stem := filesystem.Stem(src)
	ext := strings.ToLower(filepath.Ext(src))
	if suffix {
		stem += "-" + ext[1:]
	}
	if ext == ".mp4" {
		stem += "-converted"
	}
	return stem
}

// Preview is read-only. Call again after edits or probe decisions, without rediscovery.
func Preview(jobs []Job) []Plan {
	plans := validatedPlans(jobs)
	resolveNames(plans)
	return plans
}

func validatedPlans(jobs []Job) []Plan {
	plans := make([]Plan, len(jobs))
	for i, j := range jobs {
		j.Inputs = slices.Clone(j.Inputs)
		plans[i] = Plan{Job: j, Err: validate(j)}
	}
	return plans
}

func resolveNames(plans []Plan) {
	counts := make(map[string]int)
	for i := range plans {
		p := &plans[i]
		j := p.Job
		if p.Err != nil || j.Operation != Convert {
			continue
		}
		src := j.Inputs[0]
		if strings.EqualFold(filepath.Ext(src), ".mp4") {
			counts[src]++
		}
		if !j.Skip {
			counts[filepath.Join(j.Directory, movieName(conversionStem(src, false)))]++
		}
	}
	for i := range plans {
		p := &plans[i]
		if p.Err != nil {
			continue
		}
		j := p.Job
		stem := filepath.Base(j.Directory)
		if j.Operation == Convert {
			src := j.Inputs[0]
			stem = conversionStem(src, false)
			if counts[filepath.Join(j.Directory, movieName(stem))] > 1 {
				stem = conversionStem(src, true)
			}
		}
		if j.Output != nil {
			stem = *j.Output
		}
		if j.Skip {
			p.MoviePath = j.Inputs[0]
		} else {
			name := movieName(stem)
			if name == "" {
				p.fail(fmt.Errorf("invalid output filename %q", stem))
			} else {
				p.MoviePath = p.destination("output", name)
			}
		}
		if j.Metadata != nil {
			p.MetadataPath = p.destination("metadata", *j.Metadata)
		} else if p.MoviePath != "" {
			p.MetadataPath = p.destination("metadata", filesystem.Stem(p.MoviePath)+"_info.json")
		}
		if j.List != nil {
			p.ListPath = p.destination("concat list", *j.List)
		}
	}
	checkConflicts(plans)
}

// ReplacesMovie reports an existing movie captured during conflict checking.
func (p Plan) ReplacesMovie() bool {
	return p.movie.Info != nil
}
