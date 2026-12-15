package video

import (
	"fmt"
	"math"
)

// Verify checks the staged MP4 before it can replace a destination.
func (s Strategy) Verify(output Media, expected float64) error {
	if reason := output.encodingReason(); reason != "" {
		return fmt.Errorf("unexpected output: %s", reason)
	}
	if len(output.Streams) != len(s.Streams) {
		return fmt.Errorf("%s: got %d streams, expected %d", output.Path, len(output.Streams), len(s.Streams))
	}
	for i, m := range s.Streams {
		actual := output.Streams[i]
		if actual.Kind != m.Kind || (m.Kind == "subtitle" && actual.Codec != "mov_text") {
			return fmt.Errorf("%s: unexpected stream %d (%s/%s), expected %s", output.Path, i, actual.Kind, actual.Codec, m.Kind)
		}
	}
	seconds, err := output.Seconds()
	if err != nil {
		return err
	}
	// Allow container rounding and audio priming, but reject truncated outputs.
	if expected > 0 && math.Abs(seconds-expected) > min(2, max(0.25, expected*0.01)) {
		return fmt.Errorf("%s: duration %.3fs, expected %.3fs", output.Path, seconds, expected)
	}
	return nil
}
