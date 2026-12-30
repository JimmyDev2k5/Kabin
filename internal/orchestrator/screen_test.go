//go:build darwin || linux

package orchestrator

import (
	"bytes"
	"context"
	"encoding/base64"
	"image"
	"image/png"
	"kabin/internal/drivers"
	"kabin/internal/store"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type screenProbe string

func (p screenProbe) LookPath(string) (string, error) { return string(p), nil }
func (screenProbe) RunProbe(context.Context, string, []string) (string, int, error) {
	return "", 0, nil
}

func TestScreenHistoryAcrossRestart(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CACHE_HOME", dir)
	binary := filepath.Join(dir, "test-agent")
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 10, 10))); err != nil {
		t.Fatal(err)
	}
	data := base64.StdEncoding.EncodeToString(buf.Bytes())
	// A standalone local ACP fake verifies the actual crop is sent on every turn, including after a restart.
	script := `#!/bin/sh
while IFS= read -r msg; do
 id=$(printf '%s\n' "$msg" | sed -E 's/.*"id":([0-9]+).*/\1/')
 case "$msg" in
 *'"initialize"'*) payload='{"protocolVersion":1,"agentCapabilities":{"promptCapabilities":{"image":true}}}' ;;
 *'"session/new"'*) payload='{"sessionId":"test"}' ;;
 *'"session/prompt"'*)
 case "$msg" in *'` + data + `'*) ;; *) exit 2;; esac
 case "$msg" in *"Compare all"*) case "$msg" in *Screen-2.png*Screen-3.png*) ;; *) exit 4;; esac ;; esac
 case "$msg" in *KABIN_TITLE*) printf '%s\n' '{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"test","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"KABIN_TITLE: Weekly order totals\n"}}}}';; esac
 echo '{"jsonrpc":"2.0","method":"session/update","params":{"sessionId":"test","update":{"sessionUpdate":"agent_message_chunk","content":{"type":"text","text":"Received crop."}}}}'
 payload='{"stopReason":"end_turn"}' ;;
 *) exit 3 ;;
 esac
 case "$msg" in *"Compare all"*) case "$msg" in *Screen-2.png*Screen-3.png*) ;; *) exit 4;; esac ;; esac
 echo '{"jsonrpc":"2.0","id":'$id',"result":'$payload'}'
done
`
	if err := os.WriteFile(binary, []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
	d, err := drivers.NewManager(dir, screenProbe(binary))
	if err != nil {
		t.Fatal(err)
	}
	id := ""
	for i := 0; i < 4; i++ {
		func() {
			db, err := store.Open(filepath.Join(dir, "history.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			c := NewCoordinator(db, nil, d, &recordingEmitter{}, nil)
			defer c.Close()
			req := SendPromptReq{ConversationID: id, CLIIDs: []string{"gemini"}, Prompt: "Describe the image"}
			if i == 0 {
				req.ScreenAI = true
				req.Attachments = []PromptAttachment{{Name: "Screen.png", MimeType: "image/png", Data: data}}
				req.ScreenLimit = int64(len(data)) - 1
				if _, e := c.SendPrompt(ctx, req); e == nil {
					t.Fatal("over limit")
				}
				req.ScreenLimit++
			}
			if i >= 2 {
				req.Prompt = "Compare all"
			}
			if i == 2 {
				file := PromptAttachment{Name: "new.png", MimeType: "image/png", Data: data}
				req.Attachments = []PromptAttachment{file, file}
				req.ScreenLimit = int64(len(data))*3 - 1
				if _, e := c.SendPrompt(ctx, req); e == nil {
					t.Fatal("follow-up exceeded storage limit")
				}
				req.ScreenLimit++
			}
			result, err := c.SendPrompt(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			id = result.ConversationID
			if !strings.HasPrefix(id, store.ScreenPrefix) {
				t.Fatal(id)
			}
			deadline := time.Now().Add(5 * time.Second)
			for {
				page, e := db.ChatHistory(ctx, id, 0, 10)
				if e != nil {
					t.Fatal(e)
				}
				if len(page.Turns) > 0 && page.Turns[0].Status != "WaitingWorkers" {
					if len(page.Turns) != i+1 || len(page.Turns[0].Replies) != 1 || page.Turns[0].Replies[0].Text != "Received crop." {
						t.Fatalf("%+v", page)
					}
					break
				}
				if time.Now().After(deadline) {
					t.Fatalf("timeout %+v", page)
				}
				time.Sleep(20 * time.Millisecond)
			}
			convs, err := db.ListConversations(ctx, "")
			if err != nil || len(convs) != 1 || convs[0].Title != "Weekly order totals" {
				t.Fatalf("title: %+v, %v", convs, err)
			}
			used, e := db.ScreenUsage(ctx)
			count := 1
			if i >= 2 {
				count = 3
			}
			if e != nil || used != int64(count*len(data)) {
				t.Fatal(used, e)
			}
			if i == 3 {
				files, err := db.ScreenImages(ctx)
				if err != nil || len(files) != 3 {
					t.Fatal(files, err)
				}
				for j, im := range files[:2] {
					if err := db.RemoveScreenImage(ctx, im.ID); err != nil {
						t.Fatal(err)
					}
					if remaining, e := db.ScreenCaptures(ctx, id); e != nil || len(remaining) != 2-j {
						t.Fatal(remaining, e)
					}
				}

				if err := db.RemoveScreenImage(ctx, id); err != nil {
					t.Fatal(err)
				}
				if used, e := db.ScreenUsage(ctx); used != 0 || e != nil {
					t.Fatal(used, e)
				}
			}
		}()
	}
}
