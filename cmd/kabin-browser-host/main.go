package main

import (
	"os"

	"kabin/internal/browseruse"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != browseruse.ChromeOrigin {
		os.Exit(1)
	}
	if err := browseruse.Serve(os.Stdin, os.Stdout); err != nil {
		os.Exit(1)
	}
}
