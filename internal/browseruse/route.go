package browseruse

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const geminiURL = "https://gemini.google.com/"

var (
	webAddress    = regexp.MustCompile(`(?i)https?://[^\s<>"'` + "`" + `]+`)
	webDomain     = regexp.MustCompile(`(?i)\b(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+(?:com|org|net|edu|gov|io|ai|app|dev|vn)\b(?:/[^\s<>"']*)?`)
	browserVerb   = regexp.MustCompile(`\b(mo|vao|truy cap|doc|xem|tim|tra cuu|tom tat|kiem tra|nhap|dien|bam|tai|open|go to|visit|read|view|search|summarize|check|fill|click|download)\b`)
	geminiMention = regexp.MustCompile(`\bgemini\b`)
	openWebsite        = regexp.MustCompile(`\b(?:mo|vao|truy cap|doc|xem|open|go to|visit) (?:(?:giup|minh|toi|cho|trang|website) )*(youtube|facebook|chatgpt|claude|github|gmail|gemini|google flow|google|notion|figma|discord|reddit|flow)\b`)
	openAnyApp         = regexp.MustCompile(`^(?:(?:hay|vui long|please) )?(?:mo|vao|truy cap|open|go to|visit)\b`)
	nonWebTarget       = regexp.MustCompile(`\b(?:file|tep|thu muc|folder|directory|terminal|settings|cai dat|readme|package\.json|go\.mod)\b|\.(?:go|ts|tsx|js|jsx|py|md|json|yaml|yml|toml|sql|css|html)\b`)
	searchWebsite      = regexp.MustCompile(`\b(?:tim|tra cuu|search|find)\b.{0,250}\b(?:tren|tai|on|in) (youtube|facebook|chatgpt|claude|github|gmail|gemini|google flow|google|notion|figma|discord|reddit|flow)\b`)
	knownSites         = map[string]string{
		"youtube":     "https://www.youtube.com/",
		"facebook":    "https://www.facebook.com/",
		"chatgpt":     "https://chatgpt.com/",
		"claude":      "https://claude.ai/",
		"github":      "https://github.com/",
		"gmail":       "https://mail.google.com/",
		"gemini":      geminiURL,
		"google":      "https://www.google.com/",
		"google flow": "https://flow.google.com/",
		"flow":        "https://flow.google.com/",
		"notion":      "https://www.notion.so/",
		"figma":       "https://www.figma.com/",
		"discord":     "https://discord.com/app",
		"reddit":      "https://www.reddit.com/",
	}
	navigateOnly       = regexp.MustCompile(`^(?:(?:hay|vui long|please) )?(?:mo|vao|truy cap|open|go to|visit) (?:(?:giup|minh|toi|cho|trang|website) )*[^ ]+(?: (?:cho (?:toi|minh)|giup (?:toi|minh)|bang (?:chrome|trinh duyet)(?: cua (?:toi|minh))?|in (?:google )?chrome|cung (?:duoc|dc)))*[.!?]*$`)
	imageRequest       = regexp.MustCompile(`\b(tao|ve|generate|create|draw) (?:(?:giup|minh|toi|cho|mot|1|buc|tam|vai|an|a|one|me|new|original) ){0,7}(?:anh|hinh(?: anh)?|image|picture|illustration)\b`)
	geminiMediaRequest = regexp.MustCompile(`\b(tao|ve|generate|create|draw)\b`)
	producerTask  = regexp.MustCompile(`\b(viet code|viet (?:mot )?(?:doan |chuong trinh |thu vien )?ma|(?:viet|soan|goi y) (?:mot )?prompt|lap trinh|trien khai|tich hop|xay dung|sua (?:bug|loi|code)|(?:bo sung|them) (?:tinh nang|chuc nang|nut)|huong dan|giai thich cach|cach (?:dung|su dung|mo|tao)|prompt de|implement|write (?:some |a )?(?:code|script|test|prompt)|debug|tutorial|how (?:to|do i)|prompt for)\b`)
	noBrowser     = regexp.MustCompile(`\b((?:khong|dung) (?:can |tu )?(?:dung|su dung|mo|vao) (?:chrome|trinh duyet|gemini|youtube|facebook)|without (?:using |opening )?(?:chrome|a browser|gemini|youtube|facebook)|(?:do not|don't) (?:use|open) (?:chrome|a browser|gemini|youtube|facebook))\b`)
	downloading        = regexp.MustCompile(`\b(tai (?:xuong|ve|anh|hinh|file|tep|ban goc)|download|luu anh|save (?:the )?(?:image|original))\b`)
	noDownload         = regexp.MustCompile(`\b((?:khong|dung) (?:can |tu )?(?:tai|luu)|without (?:downloading|saving)|(?:do not|don't) (?:download|save))\b`)
	promptSubmitGoal   = regexp.MustCompile(`\b(tao|ve|viet|hoi|chat|nhap|gui|tra loi|tom tat|phan tich|dich|chuyen|create|generate|draw|write|ask|chat|submit|send|summarize|analyze|translate|convert|make)\b`)
	siteMentionPrefix  = regexp.MustCompile(`\b(?:mo|vao|truy cap|sang|qua|den|open|go to|visit|on|in|tren|tai)\s+(?:trang\s+)?(youtube|facebook|chatgpt|claude|github|gmail|gemini|google flow|google|notion|figma|discord|reddit|flow)\b`)
)

// RoutePrompt selects a destination using the user's chat message alone.
func RoutePrompt(prompt string) (DesktopRequest, bool) {
	return RoutePromptWithOptions(prompt, false)
}

// RoutePromptWithOptions routes a prompt to browser-use, bypassing producerTask blocks when forceBrowser is true.
func RoutePromptWithOptions(prompt string, forceBrowser bool) (DesktopRequest, bool) {
	text := foldPrompt(prompt)
	// A command inside a code block, quote or Markdown example isn't a browser goal.
	if text == "" || (!forceBrowser && (strings.HasPrefix(text, "```") || strings.HasPrefix(text, ">") ||
		strings.HasPrefix(text, `"`) || strings.HasPrefix(text, "“") || noBrowser.MatchString(text))) {
		return DesktopRequest{}, false
	}
	if !forceBrowser {
		// Look at the user's instruction before a media description, which may itself mention code.
		lead, _, _ := strings.Cut(text, ":")
		producer := producerTask.FindStringIndex(lead)
		firstBrowserVerb := browserVerb.FindStringIndex(lead)
		if producer != nil && (firstBrowserVerb == nil || producer[0] < firstBrowserVerb[0]) {
			return DesktopRequest{}, false
		}
	}
	media := imageRequest.MatchString(text)
	action := browserVerb.MatchString(text) || forceBrowser
	address := webAddress.FindString(prompt)
	if address == "" && action {
		if domain := webDomain.FindString(prompt); domain != "" {
			address = "https://" + domain
		} else if match := openWebsite.FindStringSubmatch(text); match != nil {
			address = knownSites[match[1]]
		} else if match := searchWebsite.FindStringSubmatch(text); match != nil {
			address = knownSites[match[1]]
		}
	}
	if address == "" && (media || action && geminiMention.MatchString(text)) {
		address = geminiURL
	}
	if address == "" && (forceBrowser || (openAnyApp.MatchString(text) && !nonWebTarget.MatchString(text))) {
		address = "https://www.google.com/"
	}
	if address == "" || !action && !media {
		return DesktopRequest{}, false
	}
	address = strings.TrimRight(address, ".,;:!?)]}”")
	u, err := url.Parse(address)
	if err != nil || u.Hostname() == "" || u.User != nil {
		return DesktopRequest{}, false
	}
	if u.Path == "" {
		u.Path = "/"
	}
	request := requestForTab(prompt, u.String(), nil)
	request.NavigateOnly = !forceBrowser && !media && address != "https://www.google.com/" && navigateOnly.MatchString(text)
	return request, true
}

func requestForTab(prompt, address string, tabID *int) DesktopRequest {
	u, err := url.Parse(address)
	goal := foldPrompt(prompt)
	generate := imageRequest.MatchString(goal) || (err == nil && isGemini(u) && geminiMediaRequest.MatchString(goal))
	submit := generate || promptSubmitGoal.MatchString(goal)
	search := searchGoal.MatchString(goal) && !noSearchSubmit.MatchString(goal)
	destinations := extractPromptDestinations(prompt, goal, address)
	return DesktopRequest{
		URL:                address,
		Prompt:             prompt,
		TabID:              tabID,
		GenerateImage:      generate,
		DownloadImage:      !noDownload.MatchString(goal) && (generate || downloading.MatchString(goal)),
		SubmitPrompt:       submit,
		SearchGoal:         search,
		PromptDestinations: destinations,
	}
}

func extractPromptDestinations(prompt, goal, primary string) []string {
	seen := make(map[string]bool)
	var out []string
	add := func(raw string) {
		raw = strings.TrimRight(strings.TrimSpace(raw), ".,;:!?)]}”")
		if raw == "" {
			return
		}
		if !strings.Contains(raw, "://") {
			raw = "https://" + raw
		}
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" {
			return
		}
		origin := strings.ToLower(u.Scheme + "://" + u.Host)
		if !seen[origin] {
			seen[origin] = true
			out = append(out, origin)
		}
	}
	add(primary)
	for _, m := range webAddress.FindAllString(prompt, -1) {
		add(m)
	}
	for _, m := range webDomain.FindAllString(prompt, -1) {
		add(m)
	}
	for _, m := range siteMentionPrefix.FindAllStringSubmatch(goal, -1) {
		if len(m) > 1 {
			if site, ok := knownSites[m[1]]; ok {
				add(site)
			}
		}
	}
	if strings.Contains(goal, "google flow") || strings.Contains(goal, "gg flow") {
		add(knownSites["google flow"])
	}
	return out
}

func isGemini(u *url.URL) bool {
	return u.Scheme == "https" && (u.Host == "gemini.google.com" || u.Host == "gemini.google.com:443")
}

func foldPrompt(text string) string {
	text = strings.ReplaceAll(strings.ToLower(text), "đ", "d")
	text = strings.Map(func(r rune) rune {
		if unicode.Is(unicode.Mn, r) {
			return -1
		}
		return r
	}, norm.NFD.String(text))
	return strings.Join(strings.Fields(text), " ")
}
