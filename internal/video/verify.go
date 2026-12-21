package video

import (
	"fmt"
	"math"
)

// Verify checks the staged MP4 before it can replace a destination.
func (s Strategy) Verify(output Media) error {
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
	return nil
}

// CheckDuration runs only after stream validation. FFprobe reports microseconds.
// Round before comparison so summing parts cannot shift an exact boundary.
func CheckDuration(output Media, expected float64, allow bool) (warning, approval string, err error) {
	actual, err := output.Seconds()
	if err != nil {
		return fmt.Sprintf("%v. Output duration unavailable, skipping duration comparison.", err), "", nil
	}
	// An invalid input already produced an inspection warning.
	if expected <= 0 {
		return "", "", nil
	}
	const second = 1e6
	delta := math.Round((actual - expected) * second)
	diff := math.Abs(delta)
	if diff <= second {
		return "", "", nil
	}
	direction := "longer"
	if delta < 0 {
		direction = "shorter"
	}
	detail := fmt.Sprintf("Duration mismatch. Expected %.3fs, actual %.3fs, difference %.3fs %s (%.2f%%).", expected, actual, diff/second, direction, 100*(diff/second)/expected)
	switch {
	case diff > 120*second:
		return "", "", fmt.Errorf("%s Rejected above 120 seconds.", detail)
	case diff*100 > 5*math.Round(expected*second):
		return "", detail + " Above the 5% safeguard.", nil
	case diff > 30*second && !allow:
		return "", detail + " Above 30 seconds.", nil
	case diff > 30*second:
		return detail + " Accepted with advance approval.", "", nil
	default:
		return detail + " Accepted within tolerance.", "", nil
	}
}
