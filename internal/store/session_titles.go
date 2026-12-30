package store

import (
	"context"
	"regexp"
	"strings"
)

var (
	domainTitle   = regexp.MustCompile(`(?i)^[a-z0-9.-]+\.[a-z]{2,}(:[0-9]+)?$`)
	titleURL      = regexp.MustCompile(`(?i)(https?://|www\.)\S+`)
	quotedTopic   = regexp.MustCompile(`[“"]([^”"\n]{3,65})[”"]`)
	boldTopic     = regexp.MustCompile(`\*\*([^*\n]{3,65})\*\*`)
	intro         = regexp.MustCompile(`(?i)^(?:đây là |this is |the )?(?:(?:một |a |an )?(?:ảnh chụp màn hình|hình ảnh|screenshot|image)(?: của| of| shows| showing)? )?(?:một |a |an )?`)
	browserPrefix = regexp.MustCompile(`(?i)^(?:(?:mở |open )(?:google )?chrome[,.: ]+)?(?:trong tab google đang mở |in the current tab,? )?(?:hãy |please )?`)
)

func sessionTitle(text string) string {
	text = titleURL.ReplaceAllString(RedactSecrets(text), "")
	text = strings.Join(strings.Fields(strings.NewReplacer("**", "", "`", "", "##", "").Replace(text)), " ")
	text = strings.Trim(text, " .,:;–—-\t")
	if chars := []rune(text); len(chars) > 56 {
		text = strings.TrimSpace(string(chars[:55])) + "…"
	}
	return text
}

func genericQuestion(text string) bool {
	switch strings.ToLower(strings.Trim(text, " .?!\n\t")) {
	case "đây là gì", "cái này là gì", "đây là cái gì", "ảnh gì", "đây là gì vậy", "giải thích", "what is this", "what's this", "describe the image", "describe this", "what is this image":
		return true
	}
	return false
}

func browserSessionTitle(host, prompt string) string {
	host = strings.TrimPrefix(host, "www.")
	task := sessionTitle(browserPrefix.ReplaceAllString(strings.TrimSpace(prompt), ""))
	if host == "" || host == "Browser Chat" {
		if task != "" {
			return task
		}
		return "Browser Chat"
	}
	if task == "" || genericQuestion(task) || strings.EqualFold(host, task) {
		return host
	}
	return task + " · " + host
}

func screenTopic(reply string) string {
	text := strings.TrimSpace(reply)
	if text == "" || strings.HasPrefix(text, "```") {
		return ""
	}
	if i := strings.IndexByte(text, '\n'); i >= 0 {
		text = text[:i]
	}
	if match := quotedTopic.FindStringSubmatch(text); len(match) > 0 {
		return sessionTitle(match[1])
	}
	if match := boldTopic.FindStringSubmatch(text); len(match) > 0 {
		return sessionTitle(match[1])
	}
	text = intro.ReplaceAllString(text, "")
	return sessionTitle(strings.SplitN(text, ". ", 2)[0])
}

// Show better labels for old sessions without rewriting messages, recency or saved titles.
func (s *SQLiteStore) SessionLabels(ctx context.Context, list []ConversationRecord) error {
	candidates := map[string]*ConversationRecord{}
	var ids []any
	for i := range list {
		c := &list[i]
		if (strings.HasPrefix(c.ID, ScreenPrefix) && genericQuestion(c.Title)) ||
			(strings.HasPrefix(c.ID, "chat-") && (domainTitle.MatchString(c.Title) || c.Title == "Browser Chat" || browserPrefix.ReplaceAllString(c.Title, "") != c.Title)) {
			candidates[c.ID] = c
			ids = append(ids, c.ID)
		}
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := s.db.QueryContext(ctx, `SELECT r.conversation_id,a.id=r.id||'-browser',a.id=r.id||'-computer',a.prompt,
 CASE WHEN r.conversation_id GLOB 'conv-screen-*' OR a.id=r.id||'-browser' THEN (SELECT substr(json_extract(e.payload_json,'$.content.text'),1,512)
 FROM audit_events e WHERE e.run_id=r.id AND e.kind='acp_update' AND CASE WHEN json_valid(e.payload_json) THEN json_extract(e.payload_json,'$.sessionUpdate')='agent_message_chunk' END ORDER BY e.id LIMIT 1) END
 FROM runs r JOIN agent_sessions a ON a.run_id=r.id
 WHERE r.rowid IN (SELECT min(rowid) FROM runs WHERE conversation_id IN (`+strings.Repeat("?,", len(ids)-1)+`?) GROUP BY conversation_id)`, ids...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var id, prompt string
		var browser, computer bool
		var answer *string
		if err := rows.Scan(&id, &browser, &computer, &prompt, &answer); err != nil {
			return err
		}
		c := candidates[id]
		switch {
		case browser && (domainTitle.MatchString(c.Title) || c.Title == "Browser Chat"):
			if answer != nil && genericQuestion(prompt) {
				if topic := screenTopic(*answer); topic != "" {
					prompt = topic
				}
			}
			c.Title = browserSessionTitle(c.Title, prompt)
		case computer && strings.HasPrefix(prompt, c.Title):
			c.Title = browserSessionTitle("", prompt)
		case answer != nil && strings.EqualFold(strings.TrimSpace(prompt), c.Title):
			if topic := screenTopic(*answer); topic != "" {
				c.Title = topic
			}
		}
	}
	return rows.Err()
}

// Only replace the generated placeholder, never a title edited during a run.
func (s *SQLiteStore) SetScreenTitle(ctx context.Context, id, original, title string) bool {
	title = sessionTitle(title)
	if title == "" || genericQuestion(title) || !strings.HasPrefix(id, ScreenPrefix) {
		return false
	}
	result, err := s.db.ExecContext(ctx, "UPDATE conversations SET title=? WHERE id=? AND title=?", title, id, original)
	if err != nil {
		return false
	}
	n, err := result.RowsAffected()
	return err == nil && n == 1
}
