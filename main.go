package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app, err := NewApp()
	if err != nil {
		log.Fatalf("Failed to initialize app: %v", err)
	}
	err = wails.Run(&options.App{
		Title:            "Archean Sanctum",
		Width:            1024,
		Height:           768,
		AssetServer:      &assetserver.Options{Assets: assets},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.startup,
		OnShutdown:       app.shutdown,
		Windows:          &windows.Options{
			// Windows-specific options can be added here if needed
		},
		Mac: &mac.Options{
			// Optional, purely cosmetic “About” panel details:
			About: &mac.AboutInfo{
				Title:   "Archean Sanctum",
				Message: "A fully client-side Bitcoin inscription file archiver",
			},
		},
		Bind: []interface{}{app},
	})
	if err != nil {
		log.Fatalf("Error running app: %v", err)
	}
}
