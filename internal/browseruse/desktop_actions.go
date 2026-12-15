package browseruse

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type actionTier int

const (
	tier0Auto actionTier = iota
	tier1Confirm
	tier2Deny
)

type clickDecision struct {
	tier        actionTier
	allowed     bool
	submitImage bool
}

var (
	sensitiveControl = regexp.MustCompile(`\b(delete|remove|unsubscribe|erase|purchase|checkout|buy|pay|transfer|sign[ -]?(?:in|out|up)|log[ -]?(?:in|out)|password|passcode|one-time-code|otp|credit.?card|captcha|verify|xoa|thanh toan|mua|chuyen tien|dang (?:nhap|xuat|ky)|mat khau|xac minh)\b`)
	tier1Control     = regexp.MustCompile(`\b(send|submit|continue|confirm|allow|accept|approve|publish|post|delete|remove|upload|gui|tiep tuc|xac nhan|cho phep|chap nhan|dong y|xoa|dang bai|tai len)\b`)
	promptFilePath   = regexp.MustCompile(`(?i)(?:[a-z]:[\\/][^\s"'<>|*?]+|\\\\[^\s"'<>|*?]+)`)
	searchGoal       = regexp.MustCompile(`\b(tim|tra cuu|loc|search|find|filter)\b`)
	noSearchSubmit   = regexp.MustCompile(`\b((?:khong|dung|chua) (?:can |duoc )?(?:bam|nhan|gui|tim kiem)|(?:do not|don't) (?:click|press|submit|search)|without (?:clicking|pressing|submitting|searching))\b`)
)

func isLocalhostURL(u *url.URL) bool {
	if u == nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1"
}

func extractPromptFilePaths(prompt string) []string {
	matches := promptFilePath.FindAllString(prompt, -1)
	if len(matches) == 0 {
		return nil
	}
	var out []string
	seen := make(map[string]bool)
	for _, raw := range matches {
		trimmed := strings.TrimRight(raw, ".,;:!?)]}")
		cleaned := filepath.Clean(trimmed)
		key := strings.ToLower(cleaned)
		if seen[key] {
			continue
		}
		if info, err := os.Stat(cleaned); err == nil && !info.IsDir() {
			seen[key] = true
			out = append(out, cleaned)
		}
	}
	return out
}

func evaluateUploadAction(rawPath string, sessionDownloads []string, userPrompt string) (string, clickDecision) {
	cleaned := filepath.Clean(strings.TrimSpace(rawPath))
	if cleaned == "" || cleaned == "." {
		return "", clickDecision{tier: tier2Deny}
	}
	for _, candidate := range sessionDownloads {
		c := filepath.Clean(strings.TrimSpace(candidate))
		if c != "" && strings.EqualFold(cleaned, c) {
			return c, clickDecision{tier: tier0Auto, allowed: true}
		}
	}
	for _, candidate := range extractPromptFilePaths(userPrompt) {
		if strings.EqualFold(cleaned, candidate) {
			return candidate, clickDecision{tier: tier0Auto, allowed: true}
		}
	}
	return "", clickDecision{tier: tier2Deny}
}

func originString(u *url.URL) string {
	if u == nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return strings.ToLower(u.Scheme + "://" + u.Host)
}

func isAllowedOrigin(u *url.URL, allowedOrigins map[string]bool) bool {
	if len(allowedOrigins) == 0 || u == nil {
		return false
	}
	return allowedOrigins[originString(u)]
}

func evaluateAction(task DesktopRequest, origin *url.URL, act action, target packet, allowedOrigins map[string]bool) clickDecision {
	label := foldPrompt(target.Label)
	path := foldPrompt(target.Path)
	local := isLocalhostURL(origin)

	if act.Kind == "click" && isGemini(origin) && task.GenerateImage && target.Path == "" && label == "upload & tools" {
		// Gemini's combined menu offers Create images alongside file upload.
		return clickDecision{tier: tier0Auto, allowed: true}
	}

	// Tier 2: Hard-deny sensitive credentials, payments, OTP, and CAPTCHA.
	if sensitiveControl.MatchString(label) || sensitiveControl.MatchString(path) ||
		strings.EqualFold(target.Effect, "password") || strings.EqualFold(target.Effect, "otp") {
		return clickDecision{tier: tier2Deny}
	}

	switch act.Kind {
	case "scroll", "back", "hover", "wait_for_selector", "screenshot":
		return clickDecision{tier: tier0Auto, allowed: true}
	case "navigate":
		parsed, err := url.Parse(strings.TrimSpace(act.URL))
		if err != nil || parsed.Hostname() == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return clickDecision{tier: tier2Deny}
		}
		if isLocalhostURL(parsed) || allowedOrigins[originString(parsed)] {
			return clickDecision{tier: tier0Auto, allowed: true}
		}
		return clickDecision{tier: tier1Confirm}
	case "download":
		if task.DownloadImage || task.GenerateImage || task.AutoApprove {
			return clickDecision{tier: tier0Auto, allowed: true}
		}
		return clickDecision{tier: tier1Confirm}
	case "fill", "select":
		return clickDecision{tier: tier0Auto, allowed: true}
	case "keypress":
		key := strings.ToLower(strings.TrimSpace(act.Key))
		if key == "enter" && !local {
			if isAllowedOrigin(origin, allowedOrigins) && (task.AutoApprove || task.SubmitPrompt || task.SearchGoal || task.GenerateImage) {
				return clickDecision{tier: tier0Auto, allowed: true}
			}
			return clickDecision{tier: tier1Confirm}
		}
		return clickDecision{tier: tier0Auto, allowed: true}
	}

	// Click actions:
	if isGemini(origin) && (task.GenerateImage || task.DownloadImage || task.AutoApprove) {
		if label == "upload & tools" && target.Path == "" {
			return clickDecision{tier: tier0Auto, allowed: true}
		}
		switch label {
		case "send", "send message", "send prompt", "submit prompt", "gui", "gui tin nhan", "gui yeu cau", "gui loi nhac":
			if task.GenerateImage || task.AutoApprove || (task.SubmitPrompt && isAllowedOrigin(origin, allowedOrigins)) {
				return clickDecision{tier: tier0Auto, allowed: true, submitImage: task.GenerateImage}
			}
		case "tools", "cong cu", "create image", "create images", "tao anh", "tao hinh anh",
			"more", "more options", "more actions", "image actions", "image options", "them", "tuy chon khac", "tuy chon khac cho hinh anh", "hanh dong khac":
			return clickDecision{tier: tier0Auto, allowed: true}
		}
	}

	if isAllowedOrigin(origin, allowedOrigins) && (task.AutoApprove || task.SubmitPrompt || task.GenerateImage || task.SearchGoal) {
		switch label {
		case "send", "send message", "send prompt", "submit", "submit prompt",
			"gui", "gui tin nhan", "gui yeu cau", "gui loi nhac",
			"tao", "generate", "create":
			return clickDecision{tier: tier0Auto, allowed: true, submitImage: task.GenerateImage}
		case "continue", "tiep tuc", "create image", "create images", "tao anh", "tao hinh anh",
			"tools", "cong cu", "more", "more options", "more actions", "image actions", "image options",
			"them", "tuy chon khac", "tuy chon khac cho hinh anh", "hanh dong khac":
			return clickDecision{tier: tier0Auto, allowed: true}
		}
	}
	goal := foldPrompt(task.Prompt)
	switch label {
	case "search", "find", "filter", "tim kiem", "loc", "search button", "nut tim kiem":
		return clickDecision{tier: tier0Auto, allowed: searchGoal.MatchString(goal) && !noSearchSubmit.MatchString(goal)}
	}
	if target.Effect == "search" {
		return clickDecision{tier: tier0Auto, allowed: searchGoal.MatchString(goal) && !noSearchSubmit.MatchString(goal)}
	}
	if target.Effect == "navigation" || target.Effect == "disclosure" {
		return clickDecision{tier: tier0Auto, allowed: true}
	}
	if tier1Control.MatchString(label) || (target.Effect == "submit" && !local) {
		return clickDecision{tier: tier1Confirm}
	}
	if local {
		return clickDecision{tier: tier0Auto, allowed: true}
	}
	// Non-destructive UI clicks on allowed pages default to Tier 0 for autonomous workflows.
	if label != "" && label != "nut khong co nhan" {
		return clickDecision{tier: tier0Auto, allowed: true}
	}
	return clickDecision{tier: tier1Confirm}
}

func decideClick(task DesktopRequest, origin *url.URL, kind string, target packet) clickDecision {
	return evaluateAction(task, origin, action{Kind: kind}, target, nil)
}
