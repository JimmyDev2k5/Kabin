package computeruse

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"
)

const localModel = "qwen2.5:3b-instruct-q4_K_M"

var errLocalModel = errors.New("Không kết nối được AI cục bộ. Mở Ollama và kiểm tra model " + localModel + ".")
var localClient = &http.Client{
	Timeout:       180 * time.Second,
	Transport:     &http.Transport{Proxy: nil, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func ollamaChat(ctx context.Context, payload []byte) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", "http://127.0.0.1:11434/api/chat", bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := localClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		return "", errLocalModel
	}
	defer resp.Body.Close()
	var out struct {
		Done    bool
		Message struct{ Content string }
	}
	if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 32768)).Decode(&out) != nil || !out.Done {
		return "", errLocalModel
	}
	return out.Message.Content, nil
}
