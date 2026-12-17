//go:build kabin_probe

package main

import (
	"context"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"kabin/internal/computeruse/native"
	"os"
	"slices"
	"time"
)

func startProbe(ctx context.Context) bool {
	if !slices.Contains(os.Args[1:], "--computer-use-probe") {
		return false
	}
	go func() {
		defer runtime.Quit(ctx)
		result, e := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.QuestionDialog, Title: "Kabin · Computer Use", Message: "Test the floating controls and input monitor for 60 seconds? No input will be generated.", Buttons: []string{"Yes", "No"}, DefaultButton: "No", CancelButton: "No"})
		if e != nil || result != "Yes" {
			return
		}
		panel, e := (native.System{}).Open("Kabin · Probe")
		if e != nil {
			runtime.MessageDialog(ctx, runtime.MessageDialogOptions{Type: runtime.ErrorDialog, Message: e.Error()})
			return
		}
		defer panel.Close()
		deadline := time.After(time.Minute)
		for {
			select {
			case <-ctx.Done():
				return
			case <-deadline:
				return
			case <-time.After(time.Millisecond * 16):
			}
			switch panel.Event() {
			case native.Takeover, native.Pause:
				panel.Update("Paused", true)
			case native.Resume:
				panel.Update("Monitoring", false)
			case native.Lost, native.Stop:
				return
			}
		}
	}()
	return true
}
