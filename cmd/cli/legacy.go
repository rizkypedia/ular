package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"UlarCli/internal/filesystem"
	"UlarCli/internal/models"
)

// Preserve the old CLI's lexical ordering, five formats and overwrite policy
// until the entire command switches to the shared pipeline in milestone 7.
func createConcatFileFromDir(directory, name string) string {
	entries, err := os.ReadDir(directory)
	if err != nil {
		panic(err)
	}
	var list strings.Builder
	for _, entry := range entries {
		filename := entry.Name()
		if entry.IsDir() || strings.HasPrefix(filename, ".") || !filesystem.IsVideoFile(filename) {
			continue
		}
		switch strings.ToLower(filepath.Ext(filename)) {
		case ".asf", ".mpeg", ".rmvb":
			continue
		}
		list.WriteString("file '" + filename + "'\n")
	}
	path := directory + "/" + name
	if err := os.WriteFile(path, []byte(list.String()), 0644); err != nil {
		panic(err)
	}
	return path
}

func createMovieInfo(path string) {
	movie := models.Movie{Writer: []string{""}, Year: 2009, Genres: []string{""}, Length: 180, Cast: []string{""}}
	content, err := json.MarshalIndent(movie, "", "    ")
	if err != nil {
		panic(err)
	}
	if err := os.WriteFile(path, content, 0644); err != nil {
		panic(err)
	}
}

// Keep the old command's direct output and settings until milestone 7.
func transformVideoFromFile(list, output string) error {
	cmd := exec.Command("ffmpeg", "-y", "-f", "concat", "-safe", "0", "-i", list,
		"-c:v", "libx264", "-crf", "18", "-preset", "fast", "-c:a", "aac", "-b:a", "192k",
		"-pix_fmt", "yuv420p", "-movflags", "+faststart", output)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stdout
	return cmd.Run()
}
