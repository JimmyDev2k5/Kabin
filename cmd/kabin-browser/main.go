package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func main() {
	addr := os.Getenv("KABIN_BROWSER_ADDR")
	token := os.Getenv("KABIN_BROWSER_TOKEN")
	if addr == "" || token == "" {
		fmt.Fprintln(os.Stderr, "KABIN_BROWSER_ADDR and KABIN_BROWSER_TOKEN are required")
		os.Exit(2)
	}
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: kabin-browser <open <url> | observe | act <json> | screenshot>")
		os.Exit(2)
	}
	var endpoint string
	var body []byte
	switch os.Args[1] {
	case "open":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: kabin-browser open <url>")
			os.Exit(2)
		}
		endpoint = "/open"
		body, _ = json.Marshal(map[string]string{"url": os.Args[2]})
	case "observe":
		endpoint = "/observe"
		body = []byte("{}")
	case "act":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: kabin-browser act <json>")
			os.Exit(2)
		}
		endpoint = "/act"
		body = []byte(os.Args[2])
	case "screenshot":
		endpoint = "/screenshot"
		body = []byte("{}")
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", os.Args[1])
		os.Exit(2)
	}

	req, err := http.NewRequest(http.MethodPost, "http://"+addr+endpoint, bytes.NewReader(body))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		fmt.Fprintln(os.Stderr, string(out))
		os.Exit(1)
	}
	_, _ = os.Stdout.Write(out)
}
