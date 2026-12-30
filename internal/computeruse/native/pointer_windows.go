package native

import (
	"image"
	"math"
	"time"
)

type pointerStage uint8

const (
	idleCursor pointerStage = iota
	travelling
	clickCursor
	selectCursor
	typeCursor
	readCursor
	openCursor
	thinkCursor
)

type pointerTarget struct {
	point   screenPoint
	pressed time.Time
}
type cursorStyle struct {
	stage       pointerStage
	left, above bool
	ripple      int
}
type cursorImage struct {
	image  *image.RGBA
	offset screenPoint
}

type actionBadge struct {
	label string
	tone  int
	width int
}

var actionBadges = [...]actionBadge{
	thinkCursor:  {"Đang suy nghĩ", 0x5634a1, 158},
	idleCursor:   {"Đang chờ", 0x804311, 128},
	clickCursor:  {"Đang bấm", 0x05675a, 134},
	selectCursor: {"Đang chọn", 0x05675a, 138},
	typeCursor:   {"Đang nhập", 0x204eaa, 138},
	readCursor:   {"Đang đọc", 0x05675a, 130},
	openCursor:   {"Đang mở", 0x204eaa, 126},
}

func pointerArt(scale float64, style cursorStyle) cursorImage {
	if style.stage == travelling {
		s := canvas(24, 26, scale)
		s.poly(0x392873, 1, 2, 23, 14, 22, 16, 16, 17, 19, 23, 14, 26, 10, 20, 5, 25, 3, 24)
		s.poly(0xffffff, 1, 1, 23, 13, 22, 15, 16, 16, 19, 22, 14, 25, 10, 19, 5, 24, 3, 23)
		s.poly(0x6c50ee, 3, 4, 20, 13.5, 13, 14.5, 16.5, 21.5, 14.5, 22.5, 10.5, 16, 5, 21)
		return cursorImage{s.RGBA, screenPoint{int32(px(2, scale)), int32(px(2, scale))}}
	}
	badge := actionBadges[style.stage]
	x, y := 24, 24
	bx, by := x+16, y+24
	if style.left {
		bx = 5
		x = badge.width + 21
	}
	if style.above {
		by = 4
		y = 57
	}
	s := canvas(max(x+25, bx+badge.width+6), max(y+25, by+36), scale)
	a, b := float64(x), float64(y)
	u, v := float64(bx), float64(by)
	width := float64(badge.width)
	for i := 5; i > 0; i-- {
		d := float64(i)
		s.box(a-18-d, b-16-d, 36+d*2, 36+d*2, 18+d, ink, ink, 9)
		s.box(u-d, v+2-d, width+2*d, 28+2*d, 14+d, ink, ink, 9)
	}
	if style.ripple > 0 {
		r := 18 + float64(style.ripple)
		s.box(a-r, b-r, 2*r, 2*r, r, badge.tone, badge.tone, uint8(145-style.ripple*21))
	}
	const white = 0xffffff
	tone := badge.tone
	top := blend(tone, white, .1)
	s.box(a-18, b-18, 36, 36, 18, white, white, 255)
	s.box(a-16, b-16, 32, 32, 16, top, tone, 255)
	s.box(u, v, width, 28, 14, top, tone, 255)
	s.text("Kabin", bx+11, by+18, 12, 37, white)
	s.box(u+51, v+6, 1, 16, 0, white, white, 110)
	s.text(badge.label, bx+60, by+18, 12, badge.width-65, white)
	switch style.stage {
	case clickCursor:
		s.box(a-3, b-3, 6, 6, 3, 0xb4fff1, 0xb4fff1, 255)
		for i := range 8 {
			angle := float64(i) * math.Pi / 4
			s.box(a+math.Cos(angle)*7-1.2, b+math.Sin(angle)*7-1.2, 2.4, 2.4, 1.2, white, white, 255)
		}
	case selectCursor:
		s.box(a-9, b-9, 18, 18, 4, white, white, 255)
		s.box(a-7, b-7, 14, 14, 2, tone, tone, 255)
		s.poly(0xa4fff0, a-5, b, a-3.5, b-1.5, a-1, b+1, a+4, b-4, a+5.5, b-2.5, a-1, b+4)
	case typeCursor:
		for i := range 3 {
			s.box(a-10, b-6+float64(i*5), float64(10-3*(i%2)), 2, 1, white, white, 255)
		}
		s.box(a+5, b-7, 2, 14, 1, white, white, 255)
		for _, dy := range []float64{-8, 6} {
			s.box(a+3, b+dy, 6, 2, 1, white, white, 255)
		}
	case thinkCursor:
		for i := range 3 {
			s.box(a-8+float64(i*6), b-2, 4, 4, 2, white, white, 255)
		}
	case readCursor:
		s.poly(white, a-11, b, a-6, b-6, a, b-8, a+6, b-6, a+11, b, a+6, b+6, a, b+8, a-6, b+6)
		s.poly(tone, a-8.5, b, a-5, b-4, a, b-6, a+5, b-4, a+8.5, b, a+5, b+4, a, b+6, a-5, b+4)
		s.box(a-3, b-3, 6, 6, 3, 0xaffff0, 0xaffff0, 255)
	case openCursor:
		s.poly(white, a-9, b-1, a+5, b-1, a, b-6, a+2, b-7, a+9, b, a+2, b+7, a, b+6, a+5, b+1, a-9, b+1)
	default:
		s.box(a-9, b-9, 18, 18, 9, white, white, 255)
		s.box(a-7, b-7, 14, 14, 7, tone, tone, 255)
		s.poly(white, a-1, b-5, a+1, b-5, a+1, b-1, a+5, b+2, a+4, b+4, a-1, b+1)
	}
	return cursorImage{s.RGBA, screenPoint{int32(px(x, scale)), int32(px(y, scale))}}
}

type travelPath struct {
	from, to screenPoint
	start    time.Time
	duration time.Duration
}

// Match the browser's distance-based timing. Retarget from the last visible frame.
func (m *travelPath) sample(now time.Time, current, dest screenPoint, animate bool) (screenPoint, bool) {
	if !animate {
		*m = travelPath{to: dest}
		return dest, false
	}
	if dest != m.to {
		distance := math.Hypot(float64(dest.X-current.X), float64(dest.Y-current.Y))
		*m = travelPath{current, dest, now, time.Duration(min(160., 70+.12*distance) * float64(time.Millisecond))}
	}
	elapsed := now.Sub(m.start)
	if elapsed >= m.duration || m.from == m.to {
		return dest, false
	}
	t := float64(elapsed) / float64(m.duration)
	// cubic-bezier(.22,.8,.28,1) with a monotonic x coordinate.
	lo, hi := 0., 1.
	for range 12 {
		u := (lo + hi) * .5
		if 3*u*(1-u)*(.22*(1-u)+.28*u)+u*u*u < t {
			lo = u
		} else {
			hi = u
		}
	}
	u := lo
	f := 3*u*(1-u)*(.8*(1-u)+u) + u*u*u
	interp := func(a, b int32) int32 { return a + int32(math.Round(float64(b-a)*f)) }
	return screenPoint{interp(m.from.X, dest.X), interp(m.from.Y, dest.Y)}, true
}
