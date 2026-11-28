package internal

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

var ErrDirectoryNotFound = errors.New("Directory does not exists")
var ErrFileSave = errors.New("Could not save file")

func CreateConcatFileFromDir(directory string, concatFileName string) {
	files, err := os.ReadDir(directory)
	if err != nil {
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
}

func SaveFile(filename string, content string) error {
	return os.WriteFile(filename, []byte(content), 0644)
}
