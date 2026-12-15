package video

import (
	"fmt"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type Action string

const (
	Copy   Action = "copy"
	Skip   Action = "skip"
	Encode Action = "encode"
)

type Mapping struct {
	Index int
	Kind  string
	Codec string
}

type Strategy struct {
	Action   Action
	Reason   string
	Streams  []Mapping
	Warnings []string
}

func (m Media) encodingReason() string {
	// FFprobe uses one demuxer name for QuickTime, MP4 and 3GP.
	brand := strings.ToLower(strings.TrimSpace(m.Format.Tags.Brand))
	if !strings.EqualFold(filepath.Ext(m.Path), ".mp4") || !slices.Contains(strings.Split(m.Format.Name, ","), "mp4") ||
		brand == "qt" || strings.HasPrefix(brand, "3g") {
		return fmt.Sprintf("%s: not a target MP4 container", m.Path)
	}
	for _, s := range m.Streams {
		if s.Kind == "video" && s.Disposition.Cover == 0 && s.Codec != "h264" {
			return fmt.Sprintf("%s: video stream %d requires %s to H.264 conversion", m.Path, s.Index, s.Codec)
		}
		if s.Kind == "audio" && s.Codec != "aac" {
			return fmt.Sprintf("%s: audio stream %d requires %s to AAC conversion", m.Path, s.Index, s.Codec)
		}
	}
	return ""
}

func (m Media) tracks() []Stream {
	var tracks []Stream
	for _, s := range m.Streams {
		if s.Kind == "audio" || s.Kind == "video" && s.Disposition.Cover == 0 {
			tracks = append(tracks, s)
		}
	}
	return tracks
}

func compareParts(first, part Media) error {
	a, b := first.tracks(), part.tracks()
	for i := 0; i < min(len(a), len(b)); i++ {
		x, y := a[i], b[i]
		// Nominal cadence and time base must agree. VFR averages can differ by segment.
		for _, field := range []struct {
			name      string
			want, got any
		}{
			{"stream type", x.Kind, y.Kind}, {"stream index", x.Index, y.Index}, {"codec", x.Codec, y.Codec},
			{"width", x.Width, y.Width}, {"height", x.Height, y.Height}, {"pixel format", x.PixelFormat, y.PixelFormat},
			{"sample aspect ratio", x.Aspect, y.Aspect}, {"field order", x.FieldOrder, y.FieldOrder},
			{"nominal frame rate", x.Rate, y.Rate}, {"time base", x.TimeBase, y.TimeBase},
			{"sample rate", x.SampleRate, y.SampleRate}, {"channels", x.Channels, y.Channels}, {"channel layout", x.Layout, y.Layout},
		} {
			if field.want != field.got {
				return fmt.Errorf("%s: %s stream %d %s is %v, expected %v from %s", part.Path, y.Kind, y.Index, field.name, field.got, field.want, first.Path)
			}
		}
	}
	if len(a) > len(b) {
		s := a[len(b)]
		return fmt.Errorf("%s: missing %s stream %d present in %s", part.Path, s.Kind, s.Index, first.Path)
	}
	if len(b) > len(a) {
		s := b[len(a)]
		return fmt.Errorf("%s: extra %s stream %d absent from %s", part.Path, s.Kind, s.Index, first.Path)
	}
	return nil
}

// Choose expects validated, probed inputs in final order. One input means Convert.
func Choose(parts []Media) (Strategy, error) {
	if len(parts) == 0 {
		return Strategy{}, fmt.Errorf("no media to inspect")
	}
	first := parts[0]
	tracks := first.tracks()
	if len(tracks) == 0 {
		return Strategy{}, fmt.Errorf("%s: no media tracks", first.Path)
	}
	reason := first.encodingReason()
	for _, part := range parts[1:] {
		if err := compareParts(first, part); err != nil {
			return Strategy{}, err
		}
		if reason != "" {
			continue
		}
		reason = part.encodingReason()
		for i, s := range part.tracks() {
			ref := tracks[i]
			if s.ExtraHash != ref.ExtraHash || s.Profile != ref.Profile {
				reason = fmt.Sprintf("%s: stream %d codec configuration differs from %s", part.Path, s.Index, first.Path)
				break
			}
		}
	}
	plan := Strategy{Action: Encode, Reason: reason}
	if reason == "" {
		plan.Action, plan.Reason = Copy, "matching H.264 MP4 streams with compatible audio"
		if len(parts) == 1 {
			plan.Action, plan.Reason = Skip, "already a compatible H.264 MP4; create missing metadata only"
		}
	}
	audio := false
	for _, s := range first.Streams {
		if s.Disposition.Cover != 0 {
			continue
		}
		codec := "copy"
		switch s.Kind {
		case "video":
			if plan.Action == Encode {
				codec = "libx264"
			}
		case "audio":
			audio = true
			if plan.Action == Encode {
				codec = "aac"
			}
		case "subtitle":
			if plan.Action != Skip {
				if !commonSubtitle(parts, s) {
					continue
				}
				if s.Codec != "mov_text" {
					codec = "mov_text"
				}
			}
		default:
			continue
		}
		plan.Streams = append(plan.Streams, Mapping{s.Index, s.Kind, codec})
	}
	if !audio {
		plan.Warnings = append(plan.Warnings, "No audio tracks; the movie is silent.")
	}
	if plan.Action != Skip {
		for _, part := range parts {
			for _, s := range part.Streams {
				if s.Kind == "subtitle" && !commonSubtitle(parts, s) {
					plan.Warnings = append(plan.Warnings, fmt.Sprintf("%s: omitting subtitle stream %d (%s): unsupported or inconsistent across parts", part.Path, s.Index, s.Codec))
				}
			}
		}
	}
	return plan, nil
}

func commonSubtitle(parts []Media, ref Stream) bool {
	switch ref.Codec {
	case "mov_text", "subrip", "ass", "ssa", "webvtt", "text":
	default:
		return false
	}
	for _, part := range parts {
		if !slices.ContainsFunc(part.Streams, func(s Stream) bool {
			return s.Index == ref.Index && s.Kind == "subtitle" && s.Codec == ref.Codec && s.TimeBase == ref.TimeBase
		}) {
			return false
		}
	}
	return true
}

// OutputArgs contains stream and codec options only. Execution owns paths and publication.
func (s Strategy) OutputArgs() []string {
	if s.Action == Skip {
		return nil
	}
	var args []string
	audio := false
	for i, m := range s.Streams {
		args = append(args, "-map", "0:"+strconv.Itoa(m.Index), "-c:"+strconv.Itoa(i), m.Codec)
		if m.Kind == "audio" {
			audio = true
		}
	}
	if s.Action == Encode {
		args = append(args, "-crf", "21", "-preset", "fast", "-filter:v", "pad=ceil(iw/2)*2:ceil(ih/2)*2", "-pix_fmt", "yuv420p", "-fps_mode:v", "passthrough", "-enc_time_base:v", "demux")
		if audio {
			args = append(args, "-b:a", "192k")
		}
	}
	return append(args, "-movflags", "+faststart")
}
