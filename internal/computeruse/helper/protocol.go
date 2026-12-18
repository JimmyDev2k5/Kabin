// Package helper separates the trusted desktop adapter from the Chat process.
// The transport is a private, per-launch connection. No model or browser gets
// access to it. AX/UIA references never leave the helper.
package helper

import (
	"context"
	"errors"
	"kabin/internal/computeruse/native"
	"kabin/internal/uicontrol"
)

const Name = "Kabin Computer Use"
const protocol = 2

type Request struct {
	Op          string
	ID          uint64
	Handle      uint64
	Index       int
	Text, Value string
	Cursor      native.CursorPhase
	App         native.Application
	Window      uicontrol.Window
}
type Response struct {
	Version       int
	Err           string
	AX, Ready, OK bool
	Event         int
	Handle        uint64
	Text          string
	Window        uicontrol.Window
	Controls      []native.Control
}

var ErrHelper = errors.New("Không kết nối được Kabin Computer Use. Kiểm tra bản cài đặt Kabin.")

func remoteError(s string) error {
	if s == "" {
		return nil
	}
	for _, e := range []error{context.Canceled, context.DeadlineExceeded, native.ErrRevoked, native.ErrUnavailable, native.ErrChanged, native.ErrBlank, native.ErrApplication, native.ErrUnconfirmed} {
		if s == e.Error() {
			return e
		}
	}
	return errors.New(s)
}
