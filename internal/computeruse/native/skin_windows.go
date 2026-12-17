package native

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
	"golang.org/x/sys/windows"
)

const (
	panelWidth   = 384
	panelHeight  = 68
	pauseLeft    = 286
	pauseWidth   = 40
	stopLeft     = 332
	stopWidth    = 40
	buttonHeight = 40
	buttonTop    = 14
	ink          = 0x251f46
	lavender     = 0xe6e0ff
	violet       = 0x6044ce
)

var uiFont = sync.OnceValue(func() *opentype.Font {
	dir, _ := windows.GetWindowsDirectory()
	for _, name := range []string{"seguisb.ttf", "segoeui.ttf"} {
		if b, err := os.ReadFile(filepath.Join(dir, "Fonts", name)); err == nil {
			if f, e := opentype.Parse(b); e == nil {
				return f
			}
		}
	}
	f, _ := opentype.Parse(goregular.TTF)
	return f
})

type surface struct {
	*image.RGBA
	scale float64
}

func px(v int, s float64) int { return int(math.Round(float64(v) * s)) }
func canvas(w, h int, s float64) surface {
	return surface{image.NewRGBA(image.Rect(0, 0, px(w, s), px(h, s))), s}
}
func rgb(hex int) color.RGBA { return color.RGBA{uint8(hex >> 16), uint8(hex >> 8), uint8(hex), 255} }
func blend(a, b int, t float64) int {
	c := 0
	for _, shift := range []uint{0, 8, 16} {
		c |= int(float64((a>>shift)&255)*(1-t)+float64((b>>shift)&255)*t+.5) << shift
	}
	return c
}
func (s surface) box(x, y, w, h, r float64, from, to int, alpha uint8) {
	// Rounded rectangle coverage from the distance to its inner rectangle.
	for j := max(0, int(y*s.scale)); j < min(s.Rect.Dy(), int(math.Ceil((y+h)*s.scale))); j++ {
		yy := (float64(j)+.5)/s.scale - y
		dy := max(0., math.Abs(yy-h/2)-h/2+r)
		for i := max(0, int(x*s.scale)); i < min(s.Rect.Dx(), int(math.Ceil((x+w)*s.scale))); i++ {
			xx := (float64(i)+.5)/s.scale - x
			dx := max(0., math.Abs(xx-w/2)-w/2+r)
			coverage := min(1., max(0., (r-math.Sqrt(dx*dx+dy*dy))*s.scale+.5))
			col := rgb(from)
			if from != to {
				col = rgb(blend(from, to, .7*xx/w+.3*yy/h))
			}
			a := uint32(coverage*float64(alpha) + .5)
			old := s.RGBAAt(i, j)
			over := func(c, b uint8) uint8 { return uint8((uint32(c)*a + uint32(b)*(255-a) + 127) / 255) }
			s.SetRGBA(i, j, color.RGBA{over(col.R, old.R), over(col.G, old.G), over(col.B, old.B), over(255, old.A)})
		}
	}
}
func (s surface) poly(hex int, points ...float64) {
	z := vector.NewRasterizer(s.Rect.Dx(), s.Rect.Dy())
	for i := 0; i < len(points); i += 2 {
		x, y := float32(points[i]*s.scale), float32(points[i+1]*s.scale)
		if i == 0 {
			z.MoveTo(x, y)
		} else {
			z.LineTo(x, y)
		}
	}
	z.ClosePath()
	z.Draw(s.RGBA, s.Rect, image.NewUniform(rgb(hex)), image.Point{})
}
func (s surface) text(text string, x, baseline, size, width, hex int) {
	face, err := opentype.NewFace(uiFont(), &opentype.FaceOptions{Size: float64(size) * s.scale, DPI: 72, Hinting: font.HintingFull})
	if err != nil {
		return
	}
	defer face.Close()
	d := font.Drawer{Dst: s.RGBA, Src: image.NewUniform(rgb(hex)), Face: face, Dot: fixed.P(px(x, s.scale), px(baseline, s.scale))}
	limit := fixed.I(px(width, s.scale))
	if d.MeasureString(text) > limit {
		runes := []rune(text)
		for len(runes) > 0 && d.MeasureString(string(runes)+"…") > limit {
			runes = runes[:len(runes)-1]
		}
		text = string(runes) + "…"
	}
	d.DrawString(text)
}

func panelArt(scale float64, status string, paused bool) surface {
	s := canvas(panelWidth, panelHeight, scale)
	s.box(0, 0, panelWidth, panelHeight, 24, 0xbfcde3, 0x9dafcb, 255)
	s.box(1, 1, panelWidth-2, panelHeight-2, 23, 0xffffff, 0xffffff, 255)
	title, accent, light := "Kabin", 0x5445cc, 0x8876fa
	current, total := 0, 0
	if strings.HasPrefix(status, "Word · ") {
		title, accent, light = "Microsoft Word", 0x1849b3, 0x388cf8
		fmt.Sscanf(status, "Word · %d/%d", &current, &total)
		status = "Đang viết   ·   " + strings.TrimPrefix(status, "Word · ")
	} else if strings.HasPrefix(status, "Kabin") {
		status = "Đang chuẩn bị…"
	} else if _, detail, ok := strings.Cut(status, " · "); ok {
		status = detail
		if number, action, ok := strings.Cut(detail, "] "); ok {
			fmt.Sscanf(number, "[%d/%d", &current, &total)
			status = action
		}
	}
	if paused {
		title, accent, light = "Tạm dừng", 0xae5610, 0xf4a63f
	}
	s.box(13, 13, 42, 42, 14, light, accent, 255)
	if paused {
		s.box(27, 26, 5, 16, 2, 0xffffff, 0xffffff, 255)
		s.box(36, 26, 5, 16, 2, 0xffffff, 0xffffff, 255)
	} else if title == "Microsoft Word" {
		s.text("W", 23, 42, 23, 27, 0xffffff)
	} else {
		s.poly(0xffffff, 24, 24, 45, 36, 35, 37, 31, 47)
		s.poly(0xffffff, 42, 19, 44, 24, 49, 26, 44, 28, 42, 33, 40, 28, 35, 26, 40, 24)
	}
	y := 28
	if total > 0 {
		y = 24
		s.box(68, 52, 198, 4, 2, 0xe6ecf6, 0xe6ecf6, 255)
		s.box(68, 52, 198*float64(min(current, total))/float64(total), 4, 2, light, accent, 255)
	}
	s.text(title, 68, y, 15, 198, 0x14213b)
	s.text(status, 68, y+19, 12, 201, 0x495971)
	s.box(276, 18, 1, 32, 0, 0xe2e7ef, 0xe2e7ef, 255)
	return s
}

func buttonArt(scale float64, stop, paused, pressed, hot bool) surface {
	s := canvas(pauseWidth, buttonHeight, scale)
	draw.Draw(s.RGBA, s.Rect, image.NewUniform(rgb(0xffffff)), image.Point{}, draw.Src)
	fill, fg := 0xeff2ff, 0x423cb2
	if stop {
		fill, fg = 0xffeef0, 0xcf3049
	} else if paused {
		fill, fg = 0xdff8f1, 0x007961
	}
	if hot {
		fill = blend(fill, fg, .10)
	}
	if pressed {
		fill = blend(fill, fg, .22)
	}
	s.box(1, 1, 38, 38, 19, fill, fill, 255)
	if stop {
		s.box(13, 13, 14, 14, 4, fg, fg, 255)
	} else if paused {
		s.poly(fg, 15, 11, 29, 20, 15, 29)
	} else {
		s.box(13, 12, 5, 16, 2, fg, fg, 255)
		s.box(22, 12, 5, 16, 2, fg, fg, 255)
	}
	return s
}
