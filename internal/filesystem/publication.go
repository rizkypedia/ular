package filesystem

import (
	"errors"
	"fmt"
	"os"
)

// Snapshot binds approval to the inspected object, including nonexistence.
type Snapshot struct {
	Path string
	Info os.FileInfo
}

// Matches compares an inspected file with an observed version of that file.
func (s Snapshot) Matches(now os.FileInfo) bool {
	return s.Info != nil && now != nil && os.SameFile(s.Info, now) &&
		s.Info.Size() == now.Size() && s.Info.ModTime().Equal(now.ModTime()) && s.Info.Mode() == now.Mode()
}

func (s Snapshot) Check(source bool) error {
	stat := os.Lstat
	if source {
		stat = os.Stat
	}
	now, err := stat(s.Path)
	if errors.Is(err, os.ErrNotExist) && s.Info == nil {
		return nil
	}
	if err != nil {
		return err
	}
	if !s.Matches(now) {
		return fmt.Errorf("%s changed since inspection; review the job again", s.Path)
	}
	return nil
}

// Publish uses a hard link for atomic no-replace and rename only for a
// previously approved regular file. Both paths are on the same filesystem.
func (s Snapshot) Publish(staged string, overwrite bool) error {
	if s.Info == nil {
		return os.Link(staged, s.Path)
	}
	if !overwrite || !s.Info.Mode().IsRegular() {
		return fmt.Errorf("replacement not approved: %s", s.Path)
	}
	if err := s.Check(false); err != nil {
		return err
	}
	return os.Rename(staged, s.Path)
}
