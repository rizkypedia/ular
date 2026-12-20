//go:build desktop

package main

import (
	"context"
	"log"

	"UlarCli/frontend"
	"UlarCli/internal/desktop"
	"UlarCli/internal/video"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

func main() {
	tools, err := video.CheckTools(context.Background())
	var window *application.WebviewWindow
	service := desktop.New(tools, err, func(directories bool) ([]string, error) {
		return application.Get().Dialog.OpenFile().
			AttachToWindow(window).
			CanChooseFiles(!directories).
			CanChooseDirectories(directories).
			CanCreateDirectories(false).
			PromptForMultipleSelection()
	}, func(id string) {
		application.Get().Event.Emit("queue-changed", id)
	})
	allowClose := func() bool {
		if desktop.AllowClose(service) {
			return true
		}
		application.Get().Event.Emit("confirm-close")
		return false
	}
	app := application.New(application.Options{
		Name:       "Ular",
		ShouldQuit: allowClose,
		Services:   []application.Service{application.NewService(service)},
		Assets:     application.AssetOptions{Handler: application.BundledAssetFileServer(frontend.Assets)},
		Mac:        application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
	})
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{Title: "Ular", EnableFileDrop: true})
	window.OnWindowEvent(events.Common.WindowFilesDropped, func(e *application.WindowEvent) {
		selection, err := desktop.Normalize(e.Context().DroppedFiles())
		if err != nil {
			app.Event.Emit("selection-error", err.Error())
			return
		}
		app.Event.Emit("selection", selection)
	})
	window.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if !allowClose() {
			e.Cancel()
		}
	})
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
