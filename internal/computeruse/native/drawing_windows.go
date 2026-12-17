package native

import (
	"golang.org/x/sys/windows"
	"image"
	"unsafe"
)

var gdi = windows.NewLazySystemDLL("gdi32.dll")

// Top-down, premultiplied BGRA for Windows DIBs.
type bitmapHeader struct {
	Size          uint32
	Width, Height int32
	Planes, Bits  uint16
	Rest          [6]uint32
}

func bitmap(img *image.RGBA) (bitmapHeader, []byte) {
	info := bitmapHeader{Size: 40, Width: int32(img.Rect.Dx()), Height: -int32(img.Rect.Dy()), Planes: 1, Bits: 32}
	data := make([]byte, len(img.Pix))
	for i := 0; i < len(data); i += 4 {
		data[i], data[i+1], data[i+2], data[i+3] = img.Pix[i+2], img.Pix[i+1], img.Pix[i], img.Pix[i+3]
	}
	return info, data
}
func paintSurface(dc uintptr, s surface) {
	header, data := bitmap(s.RGBA)
	w, h := uintptr(s.Rect.Dx()), uintptr(s.Rect.Dy())
	gdi.NewProc("StretchDIBits").Call(dc, 0, 0, w, h, 0, 0, w, h, uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&header)), 0, 0x00cc0020)
}

// Update only when the artwork changes. Movement reuses the composited image.
func upload(h uintptr, img *image.RGBA, position screenPoint) bool {
	header, data := bitmap(img)
	dc, _, _ := gdi.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		return false
	}
	defer gdi.NewProc("DeleteDC").Call(dc)
	var pixels *byte
	bmp, _, _ := gdi.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&header)), 0, uintptr(unsafe.Pointer(&pixels)), 0, 0)
	if bmp == 0 {
		return false
	}
	defer gdi.NewProc("DeleteObject").Call(bmp)
	copy(unsafe.Slice(pixels, len(data)), data)
	old, _, _ := gdi.NewProc("SelectObject").Call(dc, bmp)
	defer gdi.NewProc("SelectObject").Call(dc, old)
	size := screenPoint{header.Width, -header.Height}
	origin := screenPoint{}
	blend := [4]byte{0, 0, 255, 1}
	return ui("UpdateLayeredWindow", h, 0, uintptr(unsafe.Pointer(&position)), uintptr(unsafe.Pointer(&size)), dc, uintptr(unsafe.Pointer(&origin)), 0, uintptr(unsafe.Pointer(&blend)), 2) != 0
}

type paintStruct struct {
	dc              uintptr
	erase           int32
	rect            windows.Rect
	restore, update int32
	reserved        [32]byte
}
type drawItem struct {
	kind, id, item, action, state uint32
	hwnd, dc                      uintptr
	rect                          windows.Rect
	data                          uintptr
}

func (p *winPanel) draw(h, m, l uintptr) bool {
	switch m {
	case 0x14:
		return true // WM_ERASEBKGND
	case 0xf: // WM_PAINT
		var ps paintStruct
		dc := ui("BeginPaint", h, uintptr(unsafe.Pointer(&ps)))
		if dc != 0 {
			paintSurface(dc, panelArt(p.scale, p.status, p.paused.Load()))
			ui("EndPaint", h, uintptr(unsafe.Pointer(&ps)))
		}
		return true
	case 0x2b: // WM_DRAWITEM, BS_OWNERDRAW preserves the native button semantics.
		// WM_DRAWITEM passes a borrowed DRAWITEMSTRUCT pointer in LPARAM.
		item := *(**drawItem)(unsafe.Pointer(&l))
		if item != nil && item.kind == 4 && (item.id == 1 || item.id == 2) {
			paintSurface(item.dc, buttonArt(p.scale, item.id == 2, p.paused.Load(), item.state&1 != 0, item.state&0x40 != 0))
			return true
		}
	}
	return false
}
