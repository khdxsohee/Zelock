package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:            "Zelock 1.2.0",
		Width:            460,
		Height:           680,
		MinWidth:         460,
		MinHeight:        680,
		MaxWidth:         460,
		MaxHeight:        680,
		DisableResize:    true,
		BackgroundColour: &options.RGBA{R: 16, G: 18, B: 21, A: 255},
		AssetServer:      &assetserver.Options{Assets: assets},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true,
		},
		// Explorer fires the verb once per selected file. Without this lock ten
		// files would open ten windows.
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId:               "zelock-7f3a9c1e",
			OnSecondInstanceLaunch: app.secondInstance,
		},
		Windows: &windows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			Theme:                windows.Dark,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind:       []interface{}{app},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
