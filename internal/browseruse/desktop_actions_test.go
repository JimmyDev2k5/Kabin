package browseruse

import (
	"net/url"
	"path/filepath"
	"testing"
)

func TestEvaluateActionTiers(t *testing.T) {
	extOrigin, _ := url.Parse("https://app.example.com/")
	localOrigin, _ := url.Parse("http://localhost:3000/")
	allowed := map[string]bool{"https://app.example.com": true}
	req := DesktopRequest{Prompt: "kiểm tra trang"}

	// Tier 0: navigation, scroll, back, screenshot, localhost actions
	if d := evaluateAction(req, extOrigin, action{Kind: "scroll", Pixels: 300}, packet{}, allowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected scroll to be Tier 0 auto, got %+v", d)
	}
	if d := evaluateAction(req, extOrigin, action{Kind: "navigate", URL: "https://app.example.com/docs"}, packet{}, allowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected same-origin navigate to be Tier 0 auto, got %+v", d)
	}
	if d := evaluateAction(req, localOrigin, action{Kind: "keypress", Key: "Enter"}, packet{}, allowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected localhost Enter to be Tier 0 auto, got %+v", d)
	}
	if d := evaluateAction(req, localOrigin, action{Kind: "click"}, packet{Label: "Hiển thị nội dung", Effect: "submit"}, allowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected localhost submit click to be Tier 0 auto, got %+v", d)
	}

	// Tier 1: cross-origin navigate, submit/send click, external Enter
	if d := evaluateAction(req, extOrigin, action{Kind: "navigate", URL: "https://other.example.org/"}, packet{}, allowed); d.tier != tier1Confirm {
		t.Fatalf("expected cross-origin navigate to be Tier 1 confirm, got %+v", d)
	}
	if d := evaluateAction(req, extOrigin, action{Kind: "click"}, packet{Label: "Submit", Effect: "submit"}, allowed); d.tier != tier1Confirm {
		t.Fatalf("expected submit click to be Tier 1 confirm, got %+v", d)
	}
	if d := evaluateAction(req, extOrigin, action{Kind: "keypress", Key: "Enter"}, packet{}, allowed); d.tier != tier1Confirm {
		t.Fatalf("expected external Enter to be Tier 1 confirm, got %+v", d)
	}

	// Tier 2: password, OTP, checkout, invalid scheme
	if d := evaluateAction(req, extOrigin, action{Kind: "fill"}, packet{Label: "Password", Effect: "password"}, allowed); d.tier != tier2Deny || d.allowed {
		t.Fatalf("expected password field to be Tier 2 deny, got %+v", d)
	}
	if d := evaluateAction(req, extOrigin, action{Kind: "click"}, packet{Label: "Checkout & Pay"}, allowed); d.tier != tier2Deny || d.allowed {
		t.Fatalf("expected payment click to be Tier 2 deny, got %+v", d)
	}
	if d := evaluateAction(req, extOrigin, action{Kind: "navigate", URL: "javascript:alert(1)"}, packet{}, allowed); d.tier != tier2Deny || d.allowed {
		t.Fatalf("expected non-http scheme navigate to be Tier 2 deny, got %+v", d)
	}
}

func TestRoutePromptForceBrowser(t *testing.T) {
	if _, ok := RoutePromptWithOptions("tìm tài liệu mới nhất về Wails v3", false); ok {
		t.Fatal("expected URL-less prompt without forceBrowser not to route automatically")
	}
	req, ok := RoutePromptWithOptions("viết code xong rồi tìm tài liệu Wails v3", true)
	if !ok || req.URL != "https://www.google.com/" || req.NavigateOnly {
		t.Fatalf("expected forceBrowser to route URL-less prompt to Google, got ok=%v req=%+v", ok, req)
	}
}

func TestEvaluateUploadAction(t *testing.T) {
	dir := t.TempDir()
	downloads := []string{filepath.Join(dir, "Downloads", "doraemon.png")}
	canonical, d := evaluateUploadAction(dir+filepath.FromSlash("/Downloads/../Downloads/doraemon.png"), downloads, "")
	if d.tier != tier0Auto || !d.allowed || canonical == "" {
		t.Fatalf("expected session download upload to be Tier 0 auto, got tier=%v allowed=%v canonical=%q", d.tier, d.allowed, canonical)
	}
	if _, d := evaluateUploadAction(`C:\Windows\System32\drivers\etc\hosts`, downloads, ""); d.tier != tier2Deny || d.allowed {
		t.Fatalf("expected non-session file upload to be Tier 2 deny, got %+v", d)
	}
	if d := evaluateAction(DesktopRequest{Prompt: "upload"}, mustParseURL(t, "https://web.autocad.com/"), action{Kind: "click"}, packet{Label: "Upload..."}, map[string]bool{"https://web.autocad.com": true}); d.tier != tier1Confirm {
		t.Fatalf("expected Upload... button click to be Tier 1 confirm, got %+v", d)
	}
	// Download without DownloadImage should prompt (tier1Confirm), and AutoApprove should allow it at tier0Auto.
	if d := evaluateAction(DesktopRequest{Prompt: "mở gemini"}, mustParseURL(t, "https://gemini.google.com/"), action{Kind: "download"}, packet{Label: "Tải hình ảnh"}, nil); d.tier != tier1Confirm {
		t.Fatalf("expected download without DownloadImage/AutoApprove to be tier1Confirm, got %+v", d)
	}
	if d := evaluateAction(DesktopRequest{Prompt: "mở gemini", AutoApprove: true}, mustParseURL(t, "https://gemini.google.com/"), action{Kind: "download"}, packet{Label: "Tải hình ảnh"}, nil); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected download with AutoApprove to be tier0Auto allowed, got %+v", d)
	}
	// Sensitive controls must remain Tier 2 deny even when AutoApprove is true.
	if d := evaluateAction(DesktopRequest{Prompt: "mở gemini", AutoApprove: true}, mustParseURL(t, "https://gemini.google.com/"), action{Kind: "click"}, packet{Label: "Delete account"}, nil); d.tier != tier2Deny || d.allowed {
		t.Fatalf("expected sensitive control to remain tier2Deny with AutoApprove, got %+v", d)
	}
	// Public publish/post/share should be Tier 1 confirm (not shadowed by Tier 2 deny).
	if d := evaluateAction(DesktopRequest{Prompt: "mở facebook"}, mustParseURL(t, "https://www.facebook.com/"), action{Kind: "click"}, packet{Label: "Publish post"}, map[string]bool{"https://www.facebook.com": true}); d.tier != tier1Confirm {
		t.Fatalf("expected Publish post to be tier1Confirm, got %+v", d)
	}
	// Multi-site ChatGPT -> Google Flow prompt should auto-approve Send, Enter, download, and destination navigate.
	multiReq, ok := RoutePrompt("mở chatgpt tạo ảnh doraemon và vào gg flow tạo video 10s")
	if !ok {
		t.Fatal("expected multi-site prompt to route")
	}
	multiAllowed := map[string]bool{}
	for _, dest := range multiReq.PromptDestinations {
		multiAllowed[dest] = true
	}
	chatgptOrigin := mustParseURL(t, "https://chatgpt.com/")
	flowOrigin := mustParseURL(t, "https://flow.google.com/")
	if d := evaluateAction(multiReq, chatgptOrigin, action{Kind: "click"}, packet{Label: "Send"}, multiAllowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected ChatGPT Send to be tier0Auto, got %+v", d)
	}
	if d := evaluateAction(multiReq, chatgptOrigin, action{Kind: "keypress", Key: "Enter"}, packet{}, multiAllowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected ChatGPT Enter to be tier0Auto, got %+v", d)
	}
	if d := evaluateAction(multiReq, chatgptOrigin, action{Kind: "download"}, packet{Label: "Download"}, multiAllowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected ChatGPT download to be tier0Auto, got %+v", d)
	}
	if d := evaluateAction(multiReq, chatgptOrigin, action{Kind: "navigate", URL: "https://flow.google.com/"}, packet{}, multiAllowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected navigate to Google Flow to be tier0Auto, got %+v", d)
	}
	if d := evaluateAction(multiReq, flowOrigin, action{Kind: "click"}, packet{Label: "Create"}, multiAllowed); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected Google Flow Create to be tier0Auto, got %+v", d)
	}
	// Menu/disclosure controls must not set submitImage so they don't lock out the subsequent Send click.
	if d := evaluateAction(multiReq, chatgptOrigin, action{Kind: "click"}, packet{Label: "Tools"}, multiAllowed); d.tier != tier0Auto || !d.allowed || d.submitImage {
		t.Fatalf("expected ChatGPT Tools click to be tier0Auto with submitImage=false, got %+v", d)
	}
	// Gemini with DownloadImage + SubmitPrompt (without GenerateImage) must allow Send instead of hard-blocking.
	geminiOrigin := mustParseURL(t, "https://gemini.google.com/")
	geminiTextAndDownload := DesktopRequest{Prompt: "mở gemini viết bài và tải ảnh", SubmitPrompt: true, DownloadImage: true}
	if d := evaluateAction(geminiTextAndDownload, geminiOrigin, action{Kind: "click"}, packet{Label: "Send"}, map[string]bool{"https://gemini.google.com": true}); d.tier != tier0Auto || !d.allowed {
		t.Fatalf("expected Gemini Send with SubmitPrompt+DownloadImage to be tier0Auto allowed, got %+v", d)
	}
}

func mustParseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
