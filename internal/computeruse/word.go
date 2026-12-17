package computeruse

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

var wordRequest = regexp.MustCompile(`(?i)(?:^|\s)(?:microsoft\s+)?word(?:[\s:,.!?]|$)`)
var wordLength = regexp.MustCompile(`(?i)([0-9]+)\s*(?:từ|words?)(?:[\s,.!?]|$)`)
var wordOpen = regexp.MustCompile(`(?i)^(?:mở|open|launch) (?:microsoft )?word[.!]?$`)
var wordCompose = regexp.MustCompile(`(?i)(?:viết|soạn|gõ|nhập|write|draft|type|compose)`)
var wordLiteral = regexp.MustCompile(`(?is)^(?:(?:mở|open) )?(?:(?:gõ vào|nhập vào|type into) (?:microsoft )?word|(?:microsoft )?word (?:rồi gõ|và nhập|and type))\s*:\s*(.+)$`)

func validWordText(s string) bool {
	return safeText(s, 16384) && !privateText.MatchString(s) && len(strings.Fields(s)) <= 1000 && strings.IndexFunc(s, func(r rune) bool { return r != '\n' && !unicode.IsPrint(r) }) < 0
}

// Choose complete sentences in order. Keep the opening and prefer the earliest
// possible ending. Never truncate a sentence or pad a draft with filler.
func fitWordCount(draft string, n int) string {
	if n < 1 || n > 300 {
		return ""
	}
	parts := strings.Fields(draft)
	choices := make([]string, n+1)
	start := 0
	for i, part := range parts {
		if !strings.ContainsAny(part[len(part)-1:], ".!?") {
			continue
		}
		sentence := strings.Join(parts[start:i+1], " ")
		size := i - start + 1
		if start == 0 && size <= n {
			choices[size] = sentence
		} else {
			for k := n; k > size; k-- {
				if choices[k] == "" && choices[k-size] != "" {
					choices[k] = choices[k-size] + " " + sentence
				}
			}
		}
		start = i + 1
		if choices[n] != "" {
			return choices[n]
		}
	}
	return ""
}
func wordPlan(ctx context.Context, goal string) ([]localAction, error) {
	goal = strings.TrimSpace(goal)
	if wordOpen.MatchString(goal) {
		return []localAction{{"word", ""}}, nil
	}
	if m := wordLiteral.FindStringSubmatch(goal); m != nil {
		return []localAction{{"word_write", strings.Join(strings.Fields(m[1]), " ")}}, nil
	}
	if !wordCompose.MatchString(goal) {
		return nil, ErrHelp
	}
	n := 100
	if m := wordLength.FindStringSubmatch(goal); m != nil {
		if _, err := fmt.Sscan(m[1], &n); err != nil || n < 10 || n > 1000 {
			return nil, errors.New("Hãy chọn độ dài từ 10 đến 1000 từ.")
		}
	}
	topic := wordLength.ReplaceAllString(goal, " ")
	if m := regexp.MustCompile("(?i) (?:về|about) (.+)$").FindStringSubmatch(goal); m != nil {
		topic = m[1]
	}
	sections := (n + 149) / 150
	var paragraphs []string
	for i := 0; i < sections; i++ {
		length := (i+1)*n/sections - i*n/sections
		prompt := topic
		if sections > 1 {
			angles := []string{"an opening scene and the central idea", "daily work and new skills", "learning and research", "public services and accessibility", "creativity and collaboration", "risks, accountability and tradeoffs", "a practical conclusion and future choices"}
			angle := angles[i]
			if i == sections-1 {
				angle = angles[len(angles)-1]
			}
			lang := "English"
			if strings.Contains(strings.ToLower(goal), "từ") {
				lang = "Vietnamese"
			}
			prompt = fmt.Sprintf("Write in %s only. Essay topic: %s. Paragraph %d of %d. Focus on %s. Give concrete examples specific to this topic. Do not introduce yourself or label the paragraph.", lang, topic, i+1, sections, angle)
		}
		paragraph, err := wordParagraph(ctx, prompt, length)
		if err != nil {
			return nil, err
		}
		paragraphs = append(paragraphs, paragraph)
	}
	return []localAction{{"word_write", strings.Join(paragraphs, "\n")}}, nil
}
func wordParagraph(ctx context.Context, topic string, n int) (string, error) {
	var drafts string
	for attempt := 0; attempt < 4; attempt++ {
		instruction := fmt.Sprintf("Write at least 20 sentences of original prose in the language requested, default to the user's language. Respond only with a paragraph about the requested topic. Supply enough short complete sentences to edit down to %d whitespace-separated words. Write about %d words, using varied sentence lengths of 6 to 15 words. No heading, list, Markdown, numbers, quotes, or software instructions. End every sentence with a period. If no topic is specified write about a morning in Saigon.", n, n+85)
		body, _ := json.Marshal(map[string]any{"model": localModel, "stream": false, "messages": []map[string]string{{"role": "system", "content": instruction}, {"role": "user", "content": topic}}, "options": map[string]any{"temperature": .45, "num_ctx": 4096, "num_predict": 1000, "seed": 23 + attempt}})
		draft, e := ollamaChat(ctx, body)
		if e != nil {
			return "", e
		}
		drafts += " " + draft
		if text := fitWordCount(drafts, n); validWordText(text) {
			return text, nil
		}
	}
	return "", fmt.Errorf("Chưa soạn được đoạn hoàn chỉnh đúng %d từ. Hãy thử lại hoặc đổi chủ đề.", n)
}
