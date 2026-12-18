package main

import (
	"os"

	"kabin/internal/computeruse/helper"
)

func main() {
	if len(os.Args) != 3 || os.Args[1] != "--session" {
		return
	}
	conn, err := helper.ConnectHost(os.Args[2])
	if err != nil {
		os.Exit(1)
	}
	helper.Serve(conn, nil)
}
