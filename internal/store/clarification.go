package store

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

const ClarificationFence = "```kabin-question"

type ClarificationQuestion struct {
	Question string                `json:"question"`
	Options  []ClarificationOption `json:"options"`
}

type ClarificationOption struct {
	Label       string `json:"label"`
	Description string `json:"description,omitempty"`
}

func parseClarification(text string) *ClarificationQuestion {
	text = strings.ReplaceAll(strings.TrimSpace(text), "\r\n", "\n")
	payload, ok := strings.CutPrefix(text, ClarificationFence+"\n")
	if !ok {
		return nil
	}
	payload, ok = strings.CutSuffix(payload, "\n```")
	if !ok || len(payload) > 8_192 {
		return nil
	}
	var question ClarificationQuestion
	if json.Unmarshal([]byte(payload), &question) != nil || len(question.Options) < 2 || len(question.Options) > 4 {
		return nil
	}
	question.Question = clarificationLine(question.Question)
	if question.Question == "" || utf8.RuneCountInString(question.Question) > 500 {
		return nil
	}
	seen := make(map[string]bool, len(question.Options))
	for i := range question.Options {
		option := &question.Options[i]
		option.Label = clarificationLine(option.Label)
		option.Description = clarificationLine(option.Description)
		key := strings.ToLower(option.Label)
		if key == "" || seen[key] || utf8.RuneCountInString(option.Label) > 120 || utf8.RuneCountInString(option.Description) > 240 {
			return nil
		}
		seen[key] = true
	}
	return &question
}

func clarificationLine(text string) string {
	return strings.Join(strings.Fields(RedactSecrets(text)), " ")
}
