package video

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"UlarCli/internal/filesystem"
	"UlarCli/internal/models"
)

// CreateMovieInfo is called after publication or a compatible skip.
// A failure is a metadata warning and must never roll back the movie.
func (t Tools) CreateMovieInfo(ctx context.Context, moviePath, metadataPath string, work filesystem.Workspace) error {
	info, err := os.Lstat(metadataPath)
	if err == nil {
		if info.Mode().IsRegular() {
			return nil
		}
		return fmt.Errorf("%s: expected a regular metadata file", metadataPath)
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	media, err := t.Probe(ctx, moviePath)
	if err != nil {
		return err
	}
	seconds, err := media.Seconds()
	if err != nil {
		return err
	}
	movie := models.Movie{
		Title:  strings.ReplaceAll(filesystem.Stem(moviePath), "-", " "),
		Length: int(seconds / 60),
		Writer: []string{}, Genres: []string{}, Cast: []string{},
	}
	return publishMetadata(metadataPath, movie, work)
}

// Publish only a complete file. Link fails atomically if another writer won.
func publishMetadata(path string, movie models.Movie, work filesystem.Workspace) error {
	f, err := os.OpenFile(work.Metadata(), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}

	enc := json.NewEncoder(f)
	enc.SetIndent("", "    ")
	if err = errors.Join(enc.Encode(movie), f.Close()); err != nil {
		return err
	}
	err = os.Link(f.Name(), path)
	if errors.Is(err, os.ErrExist) {
		if info, statErr := os.Lstat(path); statErr == nil && info.Mode().IsRegular() {
			return nil
		}
	}
	return err
}
