package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"

	"example.local/desktop/frontend"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

type Probe struct {
	mu     sync.Mutex
	cancel context.CancelFunc
	done   chan struct{}
}

func (*Probe) InitialPaths() []string { return os.Args[1:] }

func (*Probe) Tools() string {
	var report []string
	for _, name := range []string{"ffmpeg", "ffprobe"} {
		path, err := exec.LookPath(name)
		if err != nil {
			report = append(report, err.Error())
			continue
		}
		report = append(report, path)
	}
	out, err := exec.Command("ffmpeg", "-hide_banner", "-encoders").Output()
	if err != nil {
		report = append(report, err.Error())
	} else {
		for _, name := range []string{"libx264", "aac"} {
			found := false
			for line := range strings.SplitSeq(string(out), "\n") {
				fields := strings.Fields(line)
				if len(fields) > 1 && fields[1] == name {
					found = true
					break
				}
			}
			report = append(report, fmt.Sprintf("%s available: %t", name, found))
		}
	}
	log.Print(strings.Join(report, " | "))
	return strings.Join(report, "\n")
}

func (*Probe) Select(directory bool) ([]string, error) {
	return application.Get().Dialog.OpenFile().CanChooseFiles(!directory).CanChooseDirectories(directory).PromptForMultipleSelection()
}

func video(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".avi", ".mkv", ".m4v", ".wmv", ".mp4":
		return true
	}
	return false
}

func source(path string) (string, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return "", err
	}
	if info.Mode().IsRegular() && video(path) {
		return path, nil
	}
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return "", err
		}
		for _, entry := range entries {
			if !video(entry.Name()) || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			fi, err := entry.Info()
			if err != nil {
				return "", err
			}
			if fi.Mode().IsRegular() {
				return filepath.Join(path, entry.Name()), nil
			}
		}
	}
	return "", errors.New("Select a supported video or a folder containing one")
}

// Start registers the process before enabling cancellation in the window.
func (p *Probe) Start(path string) (string, error) {
	file, err := source(path)
	if err != nil {
		return "", err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.done != nil {
		return "", errors.New("A decode is already running")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cmd := exec.CommandContext(ctx, "ffmpeg", "-nostdin", "-v", "error", "-xerror", "-re", "-i", file, "-t", "30", "-map", "0:v:0", "-map", "0:a:0?", "-f", "null", "-")
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		cancel()
		return "", err
	}
	p.cancel, p.done = cancel, make(chan struct{})
	log.Print("Decode started")
	go func() {
		err := cmd.Wait()
		p.mu.Lock()
		defer p.mu.Unlock()
		status := "Completed"
		if ctx.Err() != nil {
			status = "Cancelled"
		} else if err != nil {
			status = "Decode failed: " + err.Error()
		}
		cancel()
		close(p.done)
		p.done, p.cancel = nil, nil
		log.Print(status)
		application.Get().Event.Emit("finished", status)
	}()
	return filepath.Base(file), nil
}

func (p *Probe) Cancel() {
	p.mu.Lock()
	done := p.done
	if done != nil {
		p.cancel()
	}
	p.mu.Unlock()
	if done != nil {
		<-done
	}
}

func (p *Probe) allowClose() bool {
	p.mu.Lock()
	busy := p.done != nil
	p.mu.Unlock()
	if busy {
		application.Get().Event.Emit("confirm-close")
	}
	return !busy
}

func main() {
	p := &Probe{}
	app := application.New(application.Options{
		Name:       "Ular feasibility",
		ShouldQuit: p.allowClose,
		Services:   []application.Service{application.NewService(p)},
		Assets:     application.AssetOptions{Handler: application.BundledAssetFileServer(frontend.Assets)},
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	w := app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Ular feasibility", EnableFileDrop: true})
	w.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		app.Event.Emit("paths", e.Context().DroppedFiles())
	})
	w.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !p.allowClose() {
			e.Cancel()
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
