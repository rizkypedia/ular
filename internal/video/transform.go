package video

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Progress struct {
	JobID, Filename    string
	MediaTime, Elapsed time.Duration
	Speed              *float64
	Percent            *float64
	ETA                *time.Duration
}

type Transform struct {
	JobID, Filename string
	Input, Output   string
	Concat          bool
	Strategy        Strategy
	ExpectedSeconds float64
}

func Duration(parts []Media) float64 {
	var total float64
	for _, part := range parts {
		seconds, err := part.Seconds()
		if err != nil {
			return 0
		}
		total += seconds
	}
	return total
}

// Keep the end of stderr, where FFmpeg reports the cause of failure.
type diagnostics []byte

func (d *diagnostics) Write(b []byte) (int, error) {
	const limit = 32 << 10
	n := len(b)
	if n >= limit {
		*d = append((*d)[:0], b[n-limit:]...)
	} else {
		if excess := len(*d) + n - limit; excess > 0 {
			*d = append((*d)[:0], (*d)[excess:]...)
		}
		*d = append(*d, b...)
	}
	return n, nil
}

func (t Tools) Transform(ctx context.Context, req Transform, lock *os.File, report func(Progress)) error {
	if req.Strategy.Action != Copy && req.Strategy.Action != Encode {
		return fmt.Errorf("invalid FFmpeg action %q", req.Strategy.Action)
	}
	args := []string{"-hide_banner", "-nostdin", "-n", "-loglevel", "error", "-nostats", "-progress", "pipe:1"}
	// Stream copy can repair equal DTS values at a segment boundary.
	// -xerror makes even that recoverable adjustment fatal.
	if req.Strategy.Action == Encode {
		args = append(args, "-xerror")
	}
	if req.Concat {
		args = append(args, "-f", "concat", "-safe", "0")
	}
	args = append(args, "-i", req.Input)
	args = append(args, req.Strategy.OutputArgs()...)
	cmd := exec.CommandContext(ctx, t.FFmpeg, append(args, req.Output)...)
	cmd.ExtraFiles = []*os.File{lock}
	var tail diagnostics
	cmd.Stderr = &tail
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	started := time.Now()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("start ffmpeg: %w", err)
	}
	readErr := req.readProgress(stdout, started, report)
	if readErr != nil {
		// Keep draining even when the progress stream contains an oversized line.
		_, drainErr := io.Copy(io.Discard, stdout)
		readErr = errors.Join(readErr, drainErr)
	}
	waitErr := cmd.Wait()
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if waitErr != nil {
		if message := strings.TrimSpace(string(tail)); message != "" {
			return fmt.Errorf("ffmpeg %s: %w: %s", req.Filename, waitErr, message)
		}
		return fmt.Errorf("ffmpeg %s: %w", req.Filename, waitErr)
	}
	// A concat demuxer can report an input error and still exit successfully.
	if message := strings.TrimSpace(string(tail)); message != "" {
		return fmt.Errorf("ffmpeg %s: %s", req.Filename, message)
	}
	return readErr
}

func (r Transform) readProgress(in io.Reader, started time.Time, report func(Progress)) error {
	s := bufio.NewScanner(in)
	var seconds float64
	var speed *float64
	var knownTime bool
	for s.Scan() {
		key, value, ok := strings.Cut(s.Text(), "=")
		if !ok || report == nil {
			continue
		}
		switch key {
		case "out_time_us":
			us, err := strconv.ParseInt(value, 10, 64)
			knownTime = err == nil
			if knownTime {
				seconds = max(0, float64(us)/1e6)
			}
		case "speed":
			speed = nil
			if rate, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, "x")), 64); err == nil && rate > 0 && !math.IsInf(rate, 0) {
				speed = &rate
			}
		case "progress":
			p := Progress{JobID: r.JobID, Filename: filepath.Base(r.Filename), Elapsed: time.Since(started), MediaTime: time.Duration(seconds * float64(time.Second)), Speed: speed}
			if knownTime && r.ExpectedSeconds > 0 {
				pct := min(100, seconds/r.ExpectedSeconds*100)
				p.Percent = &pct
				if speed != nil {
					remaining := max(0, r.ExpectedSeconds-seconds) / *speed * float64(time.Second)
					if remaining < float64(math.MaxInt64) {
						eta := time.Duration(remaining)
						p.ETA = &eta
					}
				}
			}
			report(p)
		}
	}
	return s.Err()
}
