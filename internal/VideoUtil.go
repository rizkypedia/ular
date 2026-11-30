package internal

import (
	"errors"
	"fmt"
	"os/exec"
)

var ErrFileOrDirectoryNotFound = errors.New("File or Directory not found")
var ErrFfmpegNotFound = errors.New("ffmpeg is not installed on your machine")
var ErrConatFailed = errors.New("Concat Video files failed")

func TransformVideoFromFile(concatFile string, outputFileName string) {
	exists, err := FileOrDirExists(concatFile)
	if err != nil {
		panic(err)
	}

	if !exists {
		panic(ErrDirectoryNotFound)
	}

	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		panic(ErrFfmpegNotFound)
	}

	cmd := exec.Command(
		ffmpegPath,
		"-y",
		"-f", "concat",
		"-safe", "0",
		"-i", concatFile,
		"-c:v", "libx264",
		"-crf", "18",
		"-preset", "fast",
		"-c:a", "aac",
		"-b:a", "192k",
		"-pix_fmt", "yuv420p",
		"-movflags", "+faststart",
		outputFileName,
	)

	out, err := cmd.CombinedOutput()
	fmt.Println(string(out))
	if err != nil {
		panic(ErrConatFailed)
	}
}
