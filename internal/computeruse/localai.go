package computeruse

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"kabin/internal/computeruse/native"
	"kabin/internal/store"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const localModel = "qwen2.5:3b-instruct-q4_K_M"

type localAction struct {
	Action string `json:"action"`
	Value  string `json:"value"`
}
type localPlanner func(context.Context, string) ([]localAction, error)
type windowsDevice interface {
	WindowsAction(context.Context, string, string) (string, error)
}

func (s *Service) planWindows(t *task, goal string) (plan, error) {
	var p plan
	var preview string
	err := s.step(t, "Ollama · Qwen đang lập kế hoạch", func(ctx context.Context) error {
		actions, err := s.LocalAI(ctx, goal)
		if err != nil {
			return err
		}
		prefs, err := s.DB.ComputerPreferences(ctx)
		if err != nil {
			return err
		}
		if prefs.DisableAI {
			return ErrHelp
		}
		p, preview, err = localPlan(actions, prefs)
		return err
	})
	if err != nil {
		return plan{}, err
	}
	if err = s.approve(t, preview); err != nil {
		return plan{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if !t.allowed || t.ctx.Err() != nil {
		return plan{}, context.Canceled
	}
	t.allowed = false
	return p, nil
}

var errLocalModel = errors.New("Không kết nối được AI cục bộ. Mở Ollama và kiểm tra model " + localModel + ".")
var localClient = &http.Client{
	Timeout:       180 * time.Second,
	Transport:     &http.Transport{Proxy: nil, DisableKeepAlives: true},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func OllamaPlan(ctx context.Context, goal string) ([]localAction, error) {
	if wordRequest.MatchString(goal) {
		return wordPlan(ctx, goal)
	}
	const instruction = `Translate Vietnamese or English Windows desktop requests into a JSON array of 1 to 8 steps, in order. Only use these actions:
calculate: value is an arithmetic expression with two unsigned integers and one operator + - * /, never the answer. "Tính 12 nhân 3" -> [{"action":"calculate","value":"12*3"}].
calculator: open Calculator without a calculation.
paint: open Microsoft Paint. pencil: open Paint and select pencil (bút chì). eraser: open Paint and select eraser (tẩy).
downloads, documents, pictures: open the named folder in File Explorer (Tải xuống, Tài liệu, Hình ảnh).
notepad: open Notepad. write: open Notepad AND type a single line of at most 256 characters. Value is exact requested text or compose the requested text in the user's language. Do not add a separate notepad step before write.
count: count words of the open Notepad document.
Examples:
"Giúp tôi tính 9 cộng 32 rồi vào Paint chọn bút chì và mở thư mục tài liệu" -> [{"action":"calculate","value":"9+32"},{"action":"pencil","value":""},{"action":"documents","value":""}]
"Mở Paint và chọn tẩy" -> [{"action":"eraser","value":""}]
"Soạn lời chúc cho cả nhóm trong Notepad" -> [{"action":"write","value":"Chúc cả nhóm một ngày thật hiệu quả!"}]
"Ghi vào Notepad dòng chữ Chào Hà Nội" -> [{"action":"write","value":"Chào Hà Nội"}]
"Cho mình mở thư mục tải xuống rồi mở máy tính" -> [{"action":"downloads","value":""},{"action":"calculator","value":""}]
Use empty value for all actions except calculate and write. Do not repeat opening an app for an action that already opens it. If any requested task is unsupported, negated, conditional or ambiguous, return [{"action":"unsupported","value":""}]. Never use commands or paths.`
	schema := json.RawMessage(`{"type":"array","minItems":1,"maxItems":8,"items":{"type":"object","properties":{"action":{"type":"string","enum":["calculate","calculator","paint","pencil","eraser","downloads","documents","pictures","notepad","write","count","unsupported"]},"value":{"type":"string"}},"required":["action","value"],"additionalProperties":false}}`)
	payload, _ := json.Marshal(map[string]any{"model": localModel, "stream": false, "format": schema, "messages": []map[string]string{{"role": "system", "content": instruction}, {"role": "user", "content": goal}}, "options": map[string]any{"temperature": 0, "num_ctx": 2048, "num_predict": 512}})
	raw, err := ollamaChat(ctx, payload)
	if err != nil {
		return nil, err
	}
	return decodeLocalActions(raw)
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

func decodeLocalActions(raw string) ([]localAction, error) {
	var actions []localAction
	dec := json.NewDecoder(strings.NewReader(raw))
	dec.DisallowUnknownFields()
	if dec.Decode(&actions) != nil || dec.Decode(new(any)) != io.EOF {
		return nil, ErrProposal
	}
	// Small models sometimes return a redundant launch immediately before
	// a tool that launches the same application. Never open a second window.
	result := make([]localAction, 0, len(actions))
	for i, a := range actions {
		if a.Value == "" && i+1 < len(actions) {
			next := actions[i+1].Action
			if a.Action == "paint" && (next == "pencil" || next == "eraser") || a.Action == "notepad" && next == "write" || a.Action == "calculator" && next == "calculate" {
				continue
			}
		}
		result = append(result, a)
	}
	return result, nil
}

var arithmetic = regexp.MustCompile(`^[0-9]{1,7}[+*/-][0-9]{1,7}$`)
var zeroDivision = regexp.MustCompile(`/0+$`)

func localPlan(actions []localAction, prefs store.ComputerPreferences) (plan, string, error) {
	if len(actions) == 0 || len(actions) > 8 {
		return plan{}, "", ErrProposal
	}
	var p plan
	var preview strings.Builder
	preview.WriteString("Qwen · Ollama — Kế hoạch trên Windows")
	for i, a := range actions {
		var step plan
		label := ""
		if a.Action != "calculate" && a.Action != "write" && a.Action != "word_write" && a.Value != "" {
			return plan{}, "", ErrProposal
		}
		switch a.Action {
		case "word", "word_write":
			if prefs.DisableWord {
				return plan{}, "", errors.New("Bật Microsoft Word trong Computer Use.")
			}
			label = "Mở Microsoft Word"
			step.windowsAction = a.Action
			if a.Action == "word_write" {
				if !validWordText(a.Value) {
					return plan{}, "", ErrProposal
				}
				step.text = a.Value
				label = fmt.Sprintf("Microsoft Word · Viết %d từ vào tài liệu mới (chưa lưu)", len(strings.Fields(a.Value)))
			}
		case "calculate", "calculator":
			if prefs.DisableCalculator {
				return plan{}, "", errors.New("Bật Calculator trong Computer Use.")
			}
			label = "Mở Calculator"
			if a.Action == "calculate" {
				a.Value = strings.ReplaceAll(a.Value, " ", "")
				if !arithmetic.MatchString(a.Value) || zeroDivision.MatchString(a.Value) {
					return plan{}, "", ErrProposal
				}
				label = "Calculator · Tính " + a.Value
			}
			step.windowsAction = a.Action
			step.text = a.Value
		case "paint", "pencil", "eraser":
			if prefs.DisablePaint {
				return plan{}, "", errors.New("Bật Paint trong Computer Use.")
			}
			label = map[string]string{"paint": "Mở Paint", "pencil": "Paint · Chọn bút chì", "eraser": "Paint · Chọn tẩy"}[a.Action]
			step.windowsAction = a.Action
		case "downloads", "documents", "pictures":
			if prefs.DisableExplorer {
				return plan{}, "", errors.New("Bật File Explorer trong Computer Use.")
			}
			label = "File Explorer · Mở " + a.Action
			step.windowsAction = a.Action
		case "notepad", "write", "count":
			if !prefs.Editor {
				return plan{}, "", errors.New("Bật Notepad trong Computer Use.")
			}
			switch a.Action {
			case "notepad":
				step.open = true
				label = "Mở Notepad"
			case "write":
				if !native.Printable(a.Value) || !safeText(a.Value, 1024) || privateText.MatchString(a.Value) {
					return plan{}, "", ErrProposal
				}
				step.editor = true
				step.text = a.Value
				label = "Notepad · Gõ vào trang trắng: " + a.Value
			case "count":
				step.selection = true
				step.count = true
				step.document = true
				label = "Notepad · Đọc và đếm từ tài liệu đang mở"
			}
		default:
			return plan{}, "", errors.New("AI chưa hiểu đủ yêu cầu. Thử “Tính 24 nhân 7 rồi mở Paint và chọn bút chì”.")
		}
		step.label = label
		fmt.Fprintf(&preview, "\n%d. %s", i+1, label)
		if a.Action == "word_write" {
			preview.WriteString("\n\n" + a.Value)
		}
		p.batch = append(p.batch, step)
	}
	return p, preview.String(), nil
}
