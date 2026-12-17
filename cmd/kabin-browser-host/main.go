package main

import (
	"os"

	"kabin/internal/browseruse"
)

func main() {
	if err := browseruse.Serve(os.Stdin, os.Stdout); err != nil {
		os.Exit(1)
	}
}
