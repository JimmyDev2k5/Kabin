package main

import (
	"embed"
	"fmt"
	"kabin/internal/computeruse/native"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if runChromeHost() {
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--computer-use-permissions" {
		ax, input := native.Permissions()
		fmt.Printf("editor=%s accessibility=%t monitoring=%t ready=%t\n", native.Editor, ax, input, native.Ready())
		return
	}
	app := NewApp()

	err := wails.Run(&options.App{
		Title:     "Kabin — AI Agent Control Center",
		Width:     1280,
		Height:    820,
		MinWidth:  720,
		MinHeight: 540,
		MaxWidth:  3840,
		MaxHeight: 2160,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
	})
	if err != nil {
		println("Error:", err.Error())
	}
}
