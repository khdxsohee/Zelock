package main

import (
	"embed"
	"log"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	app := NewApp()

	err := wails.Run(&options.App{
		Title:         "Zelock",
		Width:         460,
		Height:        600,
		DisableResize: true,
		Assets:        assets,
		OnStartup:     app.startup,
		Bind: []interface{}{
			app,
		},
		DragAndDrop: &options.DragAndDrop{
			EnableFileDrop:     true,
			DisableWebViewDrop: true, // File ko browser/WebView mein accidentally open hone se rokne ke liye
		},
	})

	if err != nil {
		log.Fatal(err)
	}
}
