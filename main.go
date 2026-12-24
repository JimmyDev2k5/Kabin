package main

import (
	"embed"
	"fmt"
	"os"
	"runtime"

	"kabin/internal/browseruse/chromehost"
	"kabin/internal/computeruse/probe"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if chromehost.RunIfHost() {
		return
	}
	if handled, err := probe.RunDiagnostic(os.Args[1:]); handled {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	app := NewApp()

	window := &options.App{
		Title:             "Kabin — AI Agent Control Center",
		HideWindowOnClose: runtime.GOOS == "darwin",
		Width:             1280,
		Height:            820,
		MinWidth:          720,
		MinHeight:         540,
		MaxWidth:          3840,
		MaxHeight:         2160,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		Bind: []interface{}{
			app,
		},
	}
	if len(os.Args) == 2 && os.Args[1] == "--computer-use-chat-test" {
		window.OnStartup = app.setContext
		if err := probe.RunChat(window, &app.desktopAgent, app.initChatProbe); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := wails.Run(window); err != nil {
		println("Error:", err.Error())
	}
}
