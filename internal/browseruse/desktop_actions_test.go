package browseruse

import (
	"net/url"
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
	downloads := []string{`C:\Users\Test\Downloads\doraemon.png`}
	canonical, d := evaluateUploadAction(`C:\Users\Test\Downloads\..\Downloads\doraemon.png`, downloads, "")
	if d.tier != tier1Confirm || canonical == "" {
		t.Fatalf("expected session download upload to be Tier 1 confirm, got tier=%v canonical=%q", d.tier, canonical)
	}
	if _, d := evaluateUploadAction(`C:\Windows\System32\drivers\etc\hosts`, downloads, ""); d.tier != tier2Deny || d.allowed {
		t.Fatalf("expected non-session file upload to be Tier 2 deny, got %+v", d)
	}
	if d := evaluateAction(DesktopRequest{Prompt: "upload"}, mustParseURL(t, "https://web.autocad.com/"), action{Kind: "click"}, packet{Label: "Upload..."}, map[string]bool{"https://web.autocad.com": true}); d.tier != tier1Confirm {
		t.Fatalf("expected Upload... button click to be Tier 1 confirm, got %+v", d)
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
