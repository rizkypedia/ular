package filesystem

import (
	"errors"
	"os"
)

var ErrDirectoryNotFound = errors.New("Directory does not exists")

func FileOrDirExists(path string) (bool, error) {
	_, err := os.Stat(path)

	if err == nil {
		return true, nil
	}

	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}

	return false, err
}
