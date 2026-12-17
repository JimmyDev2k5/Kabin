package native

import (
	"os"
	"testing"
	"time"
)

func TestPanelSmoke(t *testing.T) {
	if os.Getenv("KABIN_TEST_PANEL") != "1" {
		t.Skip("requires interactive Windows desktop")
	}
	p, e := (System{}).Open("Kabin · Computer Use")
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	p.Update("Kiểm tra Computer Use", false)
	time.Sleep(350 * time.Millisecond)
	if p.Event() == Lost {
		t.Fatal("lost panel")
	}
	p.Update("Tạm dừng", true)
	time.Sleep(80 * time.Millisecond)
	bar := p.(*winPanel)
	if !bar.invoke(func() {
		// Verify the actual Windows controls render and still dispatch commands.
		for _, test := range []struct {
			h    uintptr
			x, y int
			want uintptr
		}{
			{bar.button, 8, 22, 0xf1f8df},
			{ui("GetDlgItem", bar.window, 2), 7, 22, 0xf0eeff},
		} {
			dc := ui("GetDC", test.h)
			c, _, _ := gdi.NewProc("GetPixel").Call(dc, uintptr(px(test.x, bar.scale)), uintptr(px(test.y, bar.scale)))
			ui("ReleaseDC", test.h, dc)
			if c != test.want {
				t.Errorf("control color %06x, expected %06x", c, test.want)
			}
		}
		ui("SendMessageW", bar.button, 0xf5, 0, 0) // BM_CLICK
	}) || p.Event() != Resume {
		t.Fatal("resume button")
	}
	p.Update("Tiếp tục", false)
	if !bar.invoke(func() { ui("SendMessageW", ui("GetDlgItem", bar.window, 2), 0xf5, 0, 0) }) || p.Event() != Stop {
		t.Fatal("stop button")
	}
}
