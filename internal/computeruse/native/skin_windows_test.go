package native

import (
	"image"
	"image/draw"
	"image/png"
	"os"
	"testing"
	"time"
)

func TestComputerSkin(t *testing.T) {
	for _, s := range []float64{1, 1.25, 1.5, 2} {
		cursor := pointerArt(s, cursorStyle{}).image
		if cursor.RGBAAt(0, 0).A != 0 || cursor.RGBAAt(px(23, s), px(24, s)).A != 255 {
			t.Fatal("cursor alpha", s)
		}
		bar := panelArt(s, "3 · [2/3] Paint · Chọn bút chì", false)
		if bar.Rect.Dx() != px(panelWidth, s) {
			t.Fatal("panel width")
		}
	}
	path := os.Getenv("KABIN_SKIN_PREVIEW")
	if path == "" {
		return
	}
	const scale = 1.5
	out := canvas(644, 258, scale)
	out.box(0, 0, 644, 258, 0, 0xf7f8ff, 0xe3def7, 255)
	paste := func(img *image.RGBA, x, y int) {
		pt := image.Pt(px(x, scale), px(y, scale))
		draw.Draw(out.RGBA, img.Rect.Add(pt), img, image.Point{}, draw.Over)
	}
	paste(edgeArt(out.Rect.Dx(), px(14, scale), 0, scale), 0, 0)
	paste(edgeArt(out.Rect.Dx(), px(14, scale), 1, scale), 0, 244)
	paste(edgeArt(px(14, scale), px(230, scale), 2, scale), 0, 14)
	paste(edgeArt(px(14, scale), px(230, scale), 3, scale), 630, 14)
	for i, paused := range []bool{false, true} {
		x, y := 32, 38+112*i
		status := "Word · 65/100 từ"
		if paused {
			status = "3 · Bạn đang điều khiển"
		}
		art := panelArt(scale, status, paused)
		for d := 1; d <= 10; d++ {
			k := float64(d)
			out.box(float64(x)-k, float64(y)+5-k, panelWidth+2*k, panelHeight+2*k, 24+k, ink, ink, 3)
		}
		mask := canvas(panelWidth, panelHeight, scale)
		mask.box(0, 0, panelWidth, panelHeight, 24, 0xffffff, 0xffffff, 255)
		draw.DrawMask(out.RGBA, art.Rect.Add(image.Pt(px(x, scale), px(y, scale))), art.RGBA, image.Point{}, mask.RGBA, image.Point{}, draw.Over)
		paste(buttonArt(scale, false, paused, false, false).RGBA, x+pauseLeft, y+buttonTop)
		paste(buttonArt(scale, true, paused, false, false).RGBA, x+stopLeft, y+buttonTop)
	}
	paste(pointerArt(scale, cursorStyle{stage: typeCursor}).image, 430, 40)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err = png.Encode(f, out.RGBA); err != nil {
		t.Fatal(err)
	}
}

func TestCursorTravel(t *testing.T) {
	var path travelPath
	start := time.Now()
	from, to := screenPoint{10, 20}, screenPoint{1010, 720}
	cur := from
	for ms := 0; ms <= 160; ms += 16 {
		pt, moving := path.sample(start.Add(time.Duration(ms)*time.Millisecond), cur, to, true)
		if pt.X < cur.X || pt.Y < cur.Y || pt.X > to.X || pt.Y > to.Y || moving != (ms < 160) {
			t.Fatal(ms, pt)
		}
		cur = pt
	}
	if cur != to {
		t.Fatal("missed target")
	}
	if pt, moving := path.sample(start, cur, from, false); moving || pt != from {
		t.Fatal("reduced motion")
	}
}

func TestActionMarkerAndArrow(t *testing.T) {
	for _, scale := range []float64{1, 1.25, 1.5, 2} {
		arrow := pointerArt(scale, cursorStyle{stage: travelling})
		if arrow.image.Rect.Dx() != px(24, scale) {
			t.Fatal("travel must not include badge")
		}
		for _, stage := range []pointerStage{clickCursor, selectCursor, readCursor, typeCursor, idleCursor, openCursor} {
			for _, flip := range []bool{false, true} {
				sprite := pointerArt(scale, cursorStyle{stage: stage, left: flip, above: flip})
				x, y := int(sprite.offset.X), int(sprite.offset.Y)
				for _, p := range []image.Point{{-12, 0}, {12, 0}, {0, 12}, {0, -12}} {
					if sprite.image.RGBAAt(x+px(p.X, scale), y+px(p.Y, scale)).A != 255 {
						t.Fatal("incomplete action circle", stage, scale)
					}
				}
				if flip && (x < px(actionBadges[stage].width, scale) || y < px(50, scale)) {
					t.Fatal("badge did not flip")
				}
			}
		}
	}
}
