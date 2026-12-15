package filesystem

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func IsVideoFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".avi", ".wmv", ".m4v", ".mp4", ".mkv", ".rmvb", ".mpeg", ".asf":
		return true
	}
	return false
}

// Include recognizable unsupported video parts so validation can report them.
func videoCandidate(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".mov", ".flv", ".webm", ".mpg", ".ts", ".mts", ".m2ts", ".vob", ".3gp", ".3g2", ".rm", ".ogv", ".divx", ".m2v", ".mxf", ".f4v", ".h264", ".hevc", ".h265", ".dv", ".mpe", ".mpv":
		return true
	}
	return IsVideoFile(path)
}

func Stem(path string) string {
	name := filepath.Base(path)
	return strings.TrimSuffix(name, filepath.Ext(name))
}

func BatchDirectories(parent string) ([]string, error) {
	entries, err := os.ReadDir(parent)
	if err != nil {
		return nil, err
	}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() && !recognizedWorkspace(parent, entry.Name()) {
			dirs = append(dirs, filepath.Join(parent, entry.Name()))
		}
	}
	if len(dirs) == 0 {
		return nil, fmt.Errorf("%s: no immediate subdirectories", parent)
	}
	return dirs, nil
}

// Scan returns candidates only. Explicit file selections bypass this filter.
func Scan(dir string, concat bool) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !videoCandidate(name) {
			continue
		}
		path := filepath.Join(dir, name)
		if concat && strings.EqualFold(filepath.Ext(name), ".mp4") {
			info, err := os.Stat(filepath.Join(dir, Stem(name)+"_info.json"))
			if err == nil && info.Mode().IsRegular() {
				continue
			}
			if err != nil && !os.IsNotExist(err) {
				return paths, err
			}
		}
		paths = append(paths, path)
	}
	return paths, nil
}

// NaturalOrder compares digit runs without converting arbitrarily large numbers to integers.
func NaturalOrder(paths []string) {
	slices.SortStableFunc(paths, func(a, b string) int {
		a, b = strings.ToLower(filepath.Base(a)), strings.ToLower(filepath.Base(b))
		for len(a) > 0 && len(b) > 0 {
			if digit(a[0]) && digit(b[0]) {
				var x, y string
				x, a = number(a)
				y, b = number(b)
				if len(x) != len(y) {
					return len(x) - len(y)
				}
				if x != y {
					return strings.Compare(x, y)
				}
			} else {
				if a[0] != b[0] {
					return int(a[0]) - int(b[0])
				}
				a, b = a[1:], b[1:]
			}
		}
		return len(a) - len(b)
	})
}

func digit(c byte) bool { return c >= '0' && c <= '9' }
func number(s string) (string, string) {
	i := 0
	for i < len(s) && digit(s[i]) {
		i++
	}
	return strings.TrimLeft(s[:i], "0"), s[i:]
}

func ValidateInput(path string) error {
	if !IsVideoFile(path) {
		return fmt.Errorf("%s: unsupported video extension %q", path, filepath.Ext(path))
	}
	if strings.ContainsAny(path, "\r\n") {
		return fmt.Errorf("%q: line breaks are unsupported", path)
	}
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("%s: expected a nonempty regular file", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	return f.Close()
}

// WriteList writes absolute paths so the temporary list may live elsewhere.
func WriteList(w io.Writer, paths []string) error {
	for _, path := range paths {
		if strings.ContainsAny(path, "\r\n") {
			return fmt.Errorf("%q: line breaks cannot be represented in a concat list", path)
		}
		abs, err := filepath.Abs(path)
		if err != nil {
			return err
		}
		if _, err = fmt.Fprintf(w, "file '%s'\n", strings.ReplaceAll(abs, "'", `'\''`)); err != nil {
			return err
		}
	}
	return nil
}
