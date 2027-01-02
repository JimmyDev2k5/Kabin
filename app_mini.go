package main

import (
	"context"
	_ "embed"
	"runtime"
	"strings"

	wails "github.com/wailsapp/wails/v2/pkg/runtime"
	"kabin/internal/computeruse"
	"kabin/internal/minibar"
)

//go:embed frontend/src/assets/kabin-liquid.png
var miniMark []byte

// Never bind the native submit path to a WebView method. Only the local
// AppKit text field can authorize an immediate Computer Use turn.
func (a *App) initMini() {
	if runtime.GOOS != "darwin" {
		return
	}
	ctx, cancel := context.WithCancel(a.ctx)
	done := make(chan struct{})
	a.miniStop = func() { cancel(); minibar.Hide(); <-done }
	go func() {
		defer close(done)
		a.serveMini(ctx)
	}()
	if a.computer.Enabled() {
		minibar.Show(miniMark, false)
	}
}

// ShowComputerMini reopens a dismissed bar. This never enables Computer Use.
func (a *App) ShowComputerMini() error {
	if a.miniStop == nil || !a.computer.Enabled() {
		return unavailable
	}
	minibar.Show(miniMark, true)
	return nil
}

func (a *App) miniOpen(conversation string) {
	if a.ctx.Err() != nil {
		return
	}
	wails.WindowUnminimise(a.ctx)
	wails.WindowShow(a.ctx)
	a.emitter.Emit("kabin:mini-open", conversation)
}

func (a *App) serveMini(ctx context.Context) {
	var seq uint64
	var run, conversation string
	for {
		select {
		case <-ctx.Done():
			return
		case c := <-minibar.Commands:
			if ctx.Err() != nil {
				return
			}
			if c.Action == "submit" {
				if c.Sequence <= seq {
					continue
				}
				seq = c.Sequence
				run, conversation = "", ""
				v, err := a.computer.StartMini(c.Prompt, func(v computeruse.Snapshot) {
					message := strings.TrimRight(v.Message, ".…")
					if v.Phase == "starting" || strings.HasPrefix(message, "AI ·") {
						message = "Đang suy nghĩ"
					}
					minibar.Update(c.Sequence, v.Revision, v.Phase, message)
					if v.Phase == "approval" {
						go func() {
							if s := a.GetComputerTask(v.ID); s != nil && s.Phase == "approval" && s.Revision == v.Revision {
								a.miniOpen(v.Conversation)
							}
						}()
					}
				})
				if err != nil {
					minibar.Update(seq, 0, "rejected", err.Error())
					continue
				}
				run, conversation = v.ID, v.Conversation
				a.emitter.Emit("kabin:conversation-title", nil)
				continue
			}
			if c.Sequence != seq {
				continue
			}
			switch c.Action {
			case "stop", "resume":
				if run != "" {
					_ = a.computerControl(run, c.Action, c.Revision, "")
				}
			case "open":
				a.miniOpen(conversation)
			case "settings":
				a.miniOpen("")
			}
		}
	}
}
