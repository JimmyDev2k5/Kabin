package browseruse

import (
	"net/url"
	"testing"
)

func TestRoutePrompt(t *testing.T) {
	cases := []struct {
		prompt, url        string
		generate, download bool
	}{
		{"Tạo giúp tôi 1 hình cô gái Việt Nam", geminiURL, true, true},
		{"Vào Gemini tạo ảnh quán cà phê ở Đà Lạt rồi tải ảnh về", geminiURL, true, true},
		{"Generate an image of a teapot in Gemini but do not download it", geminiURL, true, false},
		{"Mở gemini.google.com và đọc tiêu đề trang", geminiURL, false, false},
		{"Mở YouTube cho tôi bằng trình duyệt của tôi", "https://www.youtube.com/", false, false},
		{"Tìm video hướng dẫn pha cà phê trên YouTube", "https://www.youtube.com/", false, false},
		{"Mở Facebook", "https://www.facebook.com/", false, false},
		{"Đừng mở YouTube", "", false, false},
		{"Vào http://127.0.0.1:8765/fixture.html, điền thử rồi tải ảnh kiểm thử PNG", "http://127.0.0.1:8765/fixture.html", false, true},
		{"Open example.org/report and summarize it", "https://example.org/report", false, false},
		{"Tóm tắt file README của repo", "", false, false},
		{"Viết code để mở Gemini và tạo ảnh", "", false, false},
		{"Thêm tính năng tạo ảnh vào Chat Kabin", "", false, false},
		{"Viết prompt tạo ảnh cô gái trên Gemini", "", false, false},
		{"Giải thích cách mở Gemini để tạo ảnh", "", false, false},
		{"Không dùng Chrome, giải thích cơ chế của Gemini", "", false, false},
		{"> Vào Gemini tạo ảnh", "", false, false},
		{"https://example.org/", "", false, false},
	}
	for _, tt := range cases {
		t.Run(tt.prompt, func(t *testing.T) {
			route, ok := RoutePrompt(tt.prompt)
			if ok != (tt.url != "") || route.URL != tt.url || route.GenerateImage != tt.generate || route.DownloadImage != tt.download {
				t.Fatalf("RoutePrompt(%q) = %+v, %t", tt.prompt, route, ok)
			}
		})
	}
}

func TestRoutePromptNavigationOnly(t *testing.T) {
	for _, prompt := range []string{"Mở YouTube", "Mở YouTube cũng đc", "Mở YouTube cho tôi bằng trình duyệt của tôi", "Open https://example.org/ in Chrome"} {
		if route, ok := RoutePrompt(prompt); !ok || !route.NavigateOnly {
			t.Errorf("%q should open the page directly, got %+v, %t", prompt, route, ok)
		}
	}
	for _, prompt := range []string{"Mở YouTube rồi đọc tiêu đề", "Đọc YouTube", "Mở Gemini để tạo ảnh quán cà phê"} {
		if route, ok := RoutePrompt(prompt); !ok || route.NavigateOnly {
			t.Errorf("%q should use browser actions, got %+v, %t", prompt, route, ok)
		}
	}
}

func TestDecideClickKeepsAutomaticActionsInScope(t *testing.T) {
	gemini, _ := url.Parse(geminiURL)
	fixture, _ := url.Parse("http://127.0.0.1:8765/fixture.html")
	media := DesktopRequest{Prompt: "Tạo ảnh", GenerateImage: true, DownloadImage: true}
	if got := decideClick(media, gemini, "click", packet{Label: "Send message"}); !got.allowed || !got.submitImage {
		t.Fatalf("Gemini submission = %+v", got)
	}
	if got := decideClick(media, fixture, "click", packet{Label: "Send message"}); got.allowed {
		t.Fatal("an image request must not authorize sending a message on another site")
	}
	if !decideClick(media, gemini, "click", packet{Label: "Upload & tools"}).allowed ||
		decideClick(media, gemini, "click", packet{Label: "Upload files"}).allowed {
		t.Fatal("Gemini should open the tools menu without accepting a file upload")
	}
	read := DesktopRequest{Prompt: "Bấm Hiển thị nội dung, rồi đọc kết quả."}
	if !decideClick(read, fixture, "click", packet{Label: "Hiển thị nội dung"}).allowed {
		t.Fatal("the action named by the user should run automatically")
	}
	search := packet{Label: "Search", Effect: "search"}
	if !decideClick(DesktopRequest{Prompt: "Tìm video hướng dẫn"}, fixture, "click", search).allowed ||
		decideClick(DesktopRequest{Prompt: "Điền jazz vào ô tìm kiếm, không bấm tìm kiếm"}, fixture, "click", search).allowed {
		t.Fatal("the search action must respect the user goal and an explicit do-not-submit instruction")
	}
	if decideClick(read, fixture, "download", packet{Label: "Tải ảnh"}).allowed ||
		decideClick(read, fixture, "click", packet{Label: "Xóa", Effect: "navigation"}).allowed ||
		decideClick(read, fixture, "click", packet{Label: "Tiếp tục", Effect: "navigation", Path: "/account/checkout"}).allowed {
		t.Fatal("the browser accepted an out-of-scope action")
	}
}

func TestRoutePromptExtendedAppsAndNonWebGuards(t *testing.T) {
	for prompt, wantURL := range map[string]string{
		"Mở ChatGPT giúp anh":       "https://chatgpt.com/",
		"Tìm tài liệu trên Notion":  "https://www.notion.so/",
		"Search components on Figma": "https://www.figma.com/",
		"Mở Canva":                   "https://www.google.com/",
	} {
		got, ok := RoutePrompt(prompt)
		if !ok || got.URL != wantURL {
			t.Fatalf("RoutePrompt(%q) = %+v, %t; want URL %s", prompt, got, ok, wantURL)
		}
	}
	for _, localPrompt := range []string{"Mở file README.md", "Open Settings", "Mở terminal"} {
		if got, ok := RoutePrompt(localPrompt); ok {
			t.Fatalf("RoutePrompt(%q) should not route local target to browser, got %+v", localPrompt, got)
		}
	}
	got, ok := RoutePromptWithOptions("Tìm tài liệu Wails v3", true)
	if !ok || got.URL != "https://www.google.com/" || got.NavigateOnly {
		t.Fatalf("RoutePromptWithOptions forceBrowser = %+v, %t", got, ok)
	}
	doraemon, ok := RoutePrompt("mở gemini rồi tạo doraemon và vào google flow tạo video 10s nhé")
	if !ok || doraemon.URL != geminiURL || !doraemon.GenerateImage || !doraemon.DownloadImage {
		t.Fatalf("RoutePrompt Gemini multi-step = %+v, %t", doraemon, ok)
	}
	flowReq, ok := RoutePrompt("mở google flow")
	if !ok || flowReq.URL != "https://flow.google.com/" {
		t.Fatalf("RoutePrompt Google Flow = %+v, %t", flowReq, ok)
	}
	multi, ok := RoutePrompt("mở chatgpt tạo ảnh doraemon và vào gg flow tạo video 10s")
	if !ok || multi.URL != "https://chatgpt.com/" || !multi.GenerateImage || !multi.DownloadImage || !multi.SubmitPrompt || len(multi.PromptDestinations) < 2 {
		t.Fatalf("RoutePrompt ChatGPT->Flow multi-step = %+v, %t", multi, ok)
	}
	if got, ok := RoutePrompt("tạo bảng kế hoạch"); ok {
		t.Fatalf("RoutePrompt general create prompt should not hijack to browser, got %+v", got)
	}
}
