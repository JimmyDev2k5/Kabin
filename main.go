package main

import (
	"embed"
	"fmt"
	"kabin/internal/computeruse/helper"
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
		var agent helper.Device
		ax, ready, err := agent.Status()
		agent.Shutdown()
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Printf("helper=%q accessibility=%t ready=%t\n", helper.Name, ax, ready)
		return
	}
	if len(os.Args) == 2 && os.Args[1] == "--computer-use-test" {
		if err := runRoundTrip(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			testResult(err.Error())
			os.Exit(1)
		}
		testResult("Đã trở lại cửa sổ ban đầu và xác minh nguyên văn nội dung thử.")
		return
	}
	app := NewApp()

	window := &options.App{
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
	}
	if len(os.Args) == 2 && os.Args[1] == "--computer-use-chat-test" {
		if err := runChatRoundTrip(app, window); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if err := wails.Run(window); err != nil {
		println("Error:", err.Error())
	}
}
