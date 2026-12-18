package main

import (
	"io"
	"kabin/internal/computeruse/helper"
	"os"
)

type stdio struct {
	io.Reader
	io.Writer
}

func (stdio) Close() error { return nil }
func main() {
	if len(os.Args) != 2 || os.Args[1] != "--stdio" {
		return
	}
	helper.Serve(stdio{os.Stdin, os.Stdout}, nil)
}
