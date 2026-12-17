package native

import (
	"golang.org/x/sys/windows"
	"image"
	"image/color"
	"math"
	"strings"
	"time"
	"unsafe"
)

// All HWNDs belong to the panel thread. These windows never receive focus,
// intercept clicks, synthesize mouse input or move the user's system cursor.
type screenPoint struct{ X, Y int32 }
type indicator struct {
	bars    [4]uintptr
	arrow   uintptr
	bounds  windows.Rect
	tip     screenPoint
	visible bool
	scale   float64
	motion  bool
	path    travelPath
	style   cursorStyle
	sprites map[cursorStyle]cursorImage
}

func indicatorWindow() uintptr {
	// WS_EX_NOACTIVATE | LAYERED | TOOLWINDOW | TRANSPARENT | TOPMOST
	return ui("CreateWindowExW", 0x080800a8, uintptr(unsafe.Pointer(str("STATIC"))), 0, 0x80000000, 0, 0, 1, 1, 0, 0, 0, 0)
}
func newIndicator() *indicator {
	v := &indicator{scale: max(1, float64(ui("GetDpiForSystem"))/96)}
	var animation uint32
	v.motion = ui("SystemParametersInfoW", 0x1042, 0, uintptr(unsafe.Pointer(&animation)), 0) != 0 && animation != 0
	for i := range v.bars {
		v.bars[i] = indicatorWindow()
		if v.bars[i] == 0 {
			v.close()
			return nil
		}
	}
	v.arrow = indicatorWindow()
	v.sprites = make(map[cursorStyle]cursorImage)
	if v.arrow == 0 {
		v.close()
		return nil
	}
	return v
}

// Use narrow, non-overlapping strips so even a 4K desktop needs no full-screen texture.
func edgeArt(w, h, side int, scale float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	stops := [...]int{0x64cfff, 0x7164ff, 0xbc86ff, 0x8267ff, 0x62baff}
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			distance := []int{y, h - 1 - y, x, w - 1 - x}[side]
			depth := float64(distance) / scale
			if side < 2 {
				dx := max(0., 12-float64(min(x, w-1-x))/scale)
				if dx > 0 {
					depth = 12 - math.Hypot(dx, max(0., 12-depth))
				}
			}
			pos := float64(x) / float64(w)
			if side >= 2 {
				pos = float64(y) / float64(h)
			}
			switch side {
			case 0:
				pos *= .8
			case 1:
				pos = .2 + .8*pos
			case 2:
				pos *= .2
			case 3:
				pos = .8 + .2*pos
			}
			t := pos * float64(len(stops)-1)
			i := min(len(stops)-2, int(t))
			c := rgb(blend(stops[i], stops[i+1], t-float64(i)))
			a := 1.
			if depth < 0 {
				a = max(0., 1+depth*scale)
			} else if depth >= 2 {
				a = .24 * math.Exp(-(depth-2)/3)
			}
			img.SetRGBA(x, y, color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(255 * a)})
		}
	}
	return img
}

func (v *indicator) close() {
	if v == nil {
		return
	}
	for _, h := range append(v.bars[:], v.arrow) {
		if h != 0 {
			ui("DestroyWindow", h)
		}
	}
}

func (v *indicator) refresh(paused bool) {
	if v == nil {
		return
	}
	if paused {
		if v.visible {
			for _, h := range append(v.bars[:], v.arrow) {
				ui("ShowWindow", h, 0)
			}
			v.visible = false
		}
		return
	}
	var monitor struct {
		size         uint32
		bounds, work windows.Rect
		flags        uint32
	}
	monitor.size = uint32(unsafe.Sizeof(monitor))
	hwnd := ui("GetForegroundWindow")
	handle := ui("MonitorFromWindow", hwnd, 1)
	if ui("GetMonitorInfoW", handle, uintptr(unsafe.Pointer(&monitor))) == 0 {
		return
	}
	b := monitor.bounds
	place := func(h uintptr, x, y, w, height int32) {
		ui("SetWindowPos", h, ^uintptr(0), uintptr(x), uintptr(y), uintptr(w), uintptr(height), 0x50) // show without activation
	}
	if !v.visible || v.bounds != b {
		edge := int32(px(14, v.scale))
		w, h := b.Right-b.Left, b.Bottom-b.Top
		for i, box := range [4][4]int32{{b.Left, b.Top, w, edge}, {b.Left, b.Bottom - edge, w, edge}, {b.Left, b.Top + edge, edge, h - 2*edge}, {b.Right - edge, b.Top + edge, edge, h - 2*edge}} {
			if v.bounds != b && !upload(v.bars[i], edgeArt(int(box[2]), int(box[3]), i, v.scale), screenPoint{box[0], box[1]}) {
				return
			}
			place(v.bars[i], box[0], box[1], box[2], box[3])
		}
		v.bounds = b
	}
	// Prefer the current UI Automation target, then the Notepad caret.
	tip := screenPoint{X: (b.Left+b.Right)/2 + int32(px(panelWidth/2+8, v.scale)), Y: b.Top + int32(px(48, v.scale))}
	var info windows.GUIThreadInfo
	info.Size = uint32(unsafe.Sizeof(info))
	var target *pointerTarget
	var style cursorStyle
	now := time.Now()
	if p := panel.Load(); p != nil {
		target = p.target.Load()
		if strings.Contains(p.status, "Đọc ") {
			style.stage = readCursor
		} else if strings.Contains(p.status, "Mở ") {
			style.stage = openCursor
		} else if strings.Contains(p.status, "Nhập ") || strings.HasPrefix(p.status, "Word · ") || strings.Contains(p.status, "Word · Viết") {
			style.stage = typeCursor
		}
	}
	if target != nil {
		tip = target.point
		style.stage = target.stage
		if age := now.Sub(target.pressed); v.motion && age >= 0 && age < 120*time.Millisecond {
			style.ripple = 1 + int(age/(20*time.Millisecond))
		}
	} else if windows.GetGUIThreadInfo(0, &info) == nil && info.CaretHandle != 0 && info.Focus == info.CaretHandle &&
		uintptr(info.Active) == hwnd && (windowString(hwnd, "GetClassNameW") == "Notepad" || style.stage == typeCursor && windowString(hwnd, "GetClassNameW") == "OpusApp") {
		pt := screenPoint{X: info.CaretRect.Right + 3, Y: info.CaretRect.Bottom + 2}
		if ui("ClientToScreen", uintptr(info.CaretHandle), uintptr(unsafe.Pointer(&pt))) != 0 {
			tip = pt
		}
	}
	tip.X = max(b.Left, min(tip.X, b.Right-1))
	tip.Y = max(b.Top, min(tip.Y, b.Bottom-1))
	tip, moving := v.path.sample(now, v.tip, tip, v.visible && v.motion)
	if moving {
		style = cursorStyle{stage: travelling}
	} else {
		// Allow room for the circular action marker and its white outline.
		tip.X = max(b.Left+int32(px(18, v.scale)), min(tip.X, b.Right-int32(px(18, v.scale))))
		tip.Y = max(b.Top+int32(px(18, v.scale)), min(tip.Y, b.Bottom-int32(px(18, v.scale))))
		style.left = tip.X+int32(px(actionBadges[style.stage].width+22, v.scale)) > b.Right
		style.above = tip.Y+int32(px(60, v.scale)) > b.Bottom
	}
	if !v.visible || v.tip != tip || style != v.style {
		sprite, ok := v.sprites[style]
		if !ok {
			sprite = pointerArt(v.scale, style)
			v.sprites[style] = sprite
		}
		// Switch the badge side and hotspot in the same compositor update.
		position := screenPoint{tip.X - sprite.offset.X, tip.Y - sprite.offset.Y}
		if (!v.visible || style != v.style) && !upload(v.arrow, sprite.image, position) {
			return
		}
		if !v.visible || style == v.style {
			place(v.arrow, position.X, position.Y, int32(sprite.image.Rect.Dx()), int32(sprite.image.Rect.Dy()))
		}
		v.style = style
		v.tip = tip
	}
	v.visible = true
}
