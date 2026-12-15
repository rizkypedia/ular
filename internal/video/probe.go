package video

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"strings"
)

type Tools struct {
	FFmpeg, FFprobe string
}

// CheckTools runs once before processing, including copy-only and skip-only batches.
func CheckTools(ctx context.Context) (Tools, error) {
	var t Tools
	var problems []error
	for _, tool := range []struct {
		name string
		path *string
	}{{"ffmpeg", &t.FFmpeg}, {"ffprobe", &t.FFprobe}} {
		path, err := exec.LookPath(tool.name)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		*tool.path = path
	}
	if t.FFprobe != "" {
		if err := exec.CommandContext(ctx, t.FFprobe, "-version").Run(); err != nil {
			problems = append(problems, fmt.Errorf("run ffprobe: %w", err))
		}
	}
	if t.FFmpeg != "" {
		out, err := exec.CommandContext(ctx, t.FFmpeg, "-hide_banner", "-encoders").Output()
		if err != nil {
			problems = append(problems, fmt.Errorf("list ffmpeg encoders: %w", err))
		} else {
			found := map[string]bool{}
			for line := range strings.SplitSeq(string(out), "\n") {
				f := strings.Fields(line)
				if len(f) >= 2 && len(f[0]) == 6 && strings.ContainsAny(f[0][:1], "VA") {
					found[f[1]] = true
				}
			}
			for _, name := range []string{"libx264", "aac"} {
				if !found[name] {
					problems = append(problems, fmt.Errorf("ffmpeg missing encoder %s", name))
				}
			}
		}
	}
	return t, errors.Join(problems...)
}

type Stream struct {
	Index       int    `json:"index"`
	Kind        string `json:"codec_type"`
	Codec       string `json:"codec_name"`
	Profile     string `json:"profile"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	PixelFormat string `json:"pix_fmt"`
	Aspect      string `json:"sample_aspect_ratio"`
	FieldOrder  string `json:"field_order"`
	Rate        string `json:"r_frame_rate"`
	AverageRate string `json:"avg_frame_rate"`
	TimeBase    string `json:"time_base"`
	SampleRate  string `json:"sample_rate"`
	Channels    int    `json:"channels"`
	Layout      string `json:"channel_layout"`
	ExtraHash   string `json:"extradata_hash"`
	Disposition struct {
		Cover int `json:"attached_pic"`
	} `json:"disposition"`
}

type Media struct {
	Path    string   `json:"-"`
	Streams []Stream `json:"streams"`
	Format  struct {
		Name     string `json:"format_name"`
		Duration string `json:"duration"`
		Tags     struct {
			Brand string `json:"major_brand"`
		} `json:"tags"`
	} `json:"format"`
}

// Missing duration is valid for some containers. Progress then has no ETA.
func (m Media) Seconds() (float64, error) {
	d, err := strconv.ParseFloat(m.Format.Duration, 64)
	if err != nil || math.IsNaN(d) || math.IsInf(d, 0) || d <= 0 || d/60 >= float64(math.MaxInt) {
		return 0, fmt.Errorf("%s: invalid duration %q", m.Path, m.Format.Duration)
	}
	return d, nil
}

func (t Tools) Probe(ctx context.Context, path string) (Media, error) {
	var m Media
	out, err := exec.CommandContext(ctx, t.FFprobe, "-v", "error", "-show_format", "-show_streams", "-show_data_hash", "sha256", "-of", "json", "-i", path).Output()
	if ctx.Err() != nil {
		return m, ctx.Err()
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return m, fmt.Errorf("probe %s: %w: %s", path, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return m, fmt.Errorf("probe %s: %w", path, err)
	}
	if err := json.Unmarshal(out, &m); err != nil {
		return m, fmt.Errorf("parse ffprobe output for %s: %w", path, err)
	}
	m.Path = path
	video := false
	for _, s := range m.Streams {
		if s.Kind == "video" && s.Disposition.Cover == 0 {
			if s.Width <= 0 || s.Height <= 0 || s.Codec == "" {
				return m, fmt.Errorf("%s: invalid video stream %d", path, s.Index)
			}
			video = true
		}
		if s.Kind == "audio" && (s.Codec == "" || s.Channels <= 0 || s.SampleRate == "" || s.SampleRate == "0") {
			return m, fmt.Errorf("%s: invalid audio stream %d", path, s.Index)
		}
	}
	if !video || m.Format.Name == "" {
		return m, fmt.Errorf("%s: missing video stream or container", path)
	}
	return m, nil
}
