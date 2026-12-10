package internal

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var ErrDirectoryNotFound = errors.New("Directory does not exists")
var ErrFileSave = errors.New("Could not save file")

func CreateConcatFileFromDir(directory string, concatFileName string) string {
	files, err := os.ReadDir(directory)
	if !DirExists(directory) {
		panic(ErrDirectoryNotFound)
	}
	var sb strings.Builder
	for _, file := range files {
		fileName := file.Name()
		if file.IsDir() {
			continue
		}

		if fileName == ".DS_STORE" || fileName[0] == '.' {
			continue
		}

		if !IsVideoFile(fileName) {
			continue
		}

		sb.WriteString("file")
		sb.WriteString(" ")
		sb.WriteByte('\'')
		sb.WriteString(fileName)
		sb.WriteByte('\'')
		sb.WriteByte('\n')

	}
	newFileName := fmt.Sprintf("%s/%s", directory, concatFileName)
	err = SaveFile(newFileName, sb.String())
	if err != nil {
		panic(ErrFileSave)
	}
	sb.Reset()
	return newFileName
}

func SaveFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}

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

func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func IsVideoFile(filename string) bool {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".avi", ".mp4", ".m4v", ".mkv", ".wmv":
		return true
	default:
		return false
	}
}

func WriteJSONFile(path string, data any) error {
	content, err := json.MarshalIndent(data, "", "    ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, content, 0644)
}
