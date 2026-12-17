package native

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
	"unsafe"

	ole "github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
	"golang.org/x/sys/windows"
)

var errWord = errors.New("Không xác minh được tài liệu Word trắng. Kiểm tra hộp thoại Word hoặc quyền kích hoạt Office.")

func wordPath() string {
	for _, id := range []*windows.KNOWNFOLDERID{windows.FOLDERID_ProgramFiles, windows.FOLDERID_ProgramFilesX86} {
		dir, e := windows.KnownFolderPath(id, 0)
		if e != nil {
			continue
		}
		for _, root := range []string{"root", ""} {
			path := filepath.Join(dir, "Microsoft Office", root, "Office16", "WINWORD.EXE")
			if st, e := os.Stat(path); e == nil && st.Mode().IsRegular() {
				return path
			}
		}
	}
	return ""
}
func wordChild(parent uintptr, class string) uintptr {
	return ui("FindWindowExW", parent, 0, uintptr(unsafe.Pointer(str(class))), 0)
}

// Bind Word's native object model to the new document pane. Word.Application
// may be registered to another office suite, so do not use the global ProgID.
func wordDocument(hwnd uintptr) *ole.IDispatch {
	pane := wordChild(hwnd, "_WwF")
	if pane == 0 {
		pane = hwnd
	}
	for _, c := range []string{"_WwB", "_WwG"} {
		pane = wordChild(pane, c)
		if pane == 0 {
			return nil
		}
	}
	var window *ole.IDispatch
	hr, _, _ := windows.NewLazySystemDLL("oleacc.dll").NewProc("AccessibleObjectFromWindow").Call(pane, 0xfffffff0, uintptr(unsafe.Pointer(ole.IID_IDispatch)), uintptr(unsafe.Pointer(&window)))
	if int32(hr) < 0 || window == nil {
		return nil
	}
	defer window.Release()
	v, e := oleutil.GetProperty(window, "Document")
	if e != nil {
		return nil
	}
	defer v.Clear()
	doc := v.ToIDispatch()
	if doc != nil {
		doc.AddRef()
	}
	return doc
}

func wordMatches(doc *ole.IDispatch, expected string) bool {
	path, e := oleutil.GetProperty(doc, "Path")
	if e != nil {
		return false
	}
	defer path.Clear()
	if path.VT != ole.VT_BSTR || path.ToString() != "" {
		return false
	}
	body, e := oleutil.GetProperty(doc, "Content")
	if e != nil {
		return false
	}
	defer body.Clear()
	if body.ToIDispatch() == nil {
		return false
	}
	v, e := oleutil.GetProperty(body.ToIDispatch(), "Text")
	if e != nil {
		return false
	}
	defer v.Clear()
	return v.ToString() == expected+"\r"
}
func openWord(ctx context.Context, text string) (string, error) {
	path := wordPath()
	if path == "" {
		return "", errors.New("Không tìm thấy Microsoft Word trên máy.")
	}
	p := panel.Load()
	if !p.permitted(ctx) {
		return "", ErrRevoked
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	ole32 := windows.NewLazySystemDLL("ole32.dll")
	hr, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return "", errWord
	}
	defer ole32.NewProc("CoUninitialize").Call()
	cmd := exec.Command(path, "/w")
	if err := cmd.Start(); err != nil {
		return "", errWord
	}
	go cmd.Wait()
	var hwnd uintptr
	var doc *ole.IDispatch
	for i := 0; i < 120; i++ {
		time.Sleep(125 * time.Millisecond)
		if !p.permitted(ctx) {
			return "", ErrRevoked
		}
		for _, candidate := range appWindows("word") {
			hwnd = candidate
			var pid uint32
			ui("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&pid)))
			if int(pid) != cmd.Process.Pid || !strings.EqualFold(processPath(pid), path) || windowString(hwnd, "GetClassNameW") != "OpusApp" || ui("GetLastActivePopup", hwnd) != hwnd {
				continue
			}
			doc = wordDocument(hwnd)
			if doc != nil {
				break
			}
		}
		if doc != nil {
			break
		}
	}
	if doc == nil {
		return "", errWord
	}
	defer doc.Release()
	if !p.permitted(ctx) {
		return "", ErrRevoked
	}
	if ui("GetForegroundWindow") != hwnd {
		ui("SetForegroundWindow", hwnd)
	}
	if !wordMatches(doc, "") {
		return "", errWord
	}
	if text == "" {
		return "Đã mở tài liệu Microsoft Word mới.", nil
	}
	text = strings.ReplaceAll(text, "\n", "\r")
	words := strings.Fields(text)
	if len(words) == 0 || len(words) > 1000 || strings.Join(words, " ") != strings.ReplaceAll(text, "\r", " ") {
		return "", errWord
	}
	defer p.target.Store(nil)
	before := ""
	for i := 0; i < len(words); i += 5 {
		end := min(i+5, len(words))
		boundaryIndex := len(before)
		for j := i; j < end; j++ {
			if j > 0 {
				boundaryIndex++
			}
			boundaryIndex += len(words[j])
		}
		after := text[:boundaryIndex]
		if !p.permitted(ctx) || ui("GetForegroundWindow") != hwnd || ui("GetLastActivePopup", hwnd) != hwnd {
			return "", ErrRevoked
		}
		if !wordMatches(doc, before) {
			return "", ErrChanged
		}
		body, e := oleutil.GetProperty(doc, "Content")
		if e != nil {
			return "", errWord
		}
		r := body.ToIDispatch()
		if r == nil {
			body.Clear()
			return "", errWord
		}
		// Exclude the trailing paragraph mark before appending.
		boundary, e := oleutil.GetProperty(r, "End")
		if e != nil {
			body.Clear()
			return "", errWord
		}
		pos := int32(boundary.Val) - 1
		boundary.Clear()
		selected, e := oleutil.CallMethod(r, "SetRange", pos, pos)
		if e != nil {
			body.Clear()
			return "", errWord
		}
		selected.Clear()
		if !p.permitted(ctx) || ui("GetForegroundWindow") != hwnd {
			body.Clear()
			return "", ErrRevoked
		}
		result, e := oleutil.PutProperty(r, "Text", after[len(before):])
		if e != nil {
			body.Clear()
			return "", ErrUnconfirmed
		}
		result.Clear()
		if p.permitted(ctx) && ui("GetForegroundWindow") == hwnd {
			if collapsed, err := oleutil.CallMethod(r, "Collapse", int32(0)); err == nil {
				collapsed.Clear()
				if selection, err := oleutil.CallMethod(r, "Select"); err == nil {
					selection.Clear()
				}
			}
		}
		body.Clear()
		if !wordMatches(doc, after) {
			return "", ErrUnconfirmed
		}
		before = after
		p.invoke(func() {
			if !p.paused.Load() && !p.revoked.Load() {
				p.status = fmt.Sprintf("Word · %d/%d từ", end, len(words))
				ui("InvalidateRect", p.window, 0, 0)
			}
		})
		select {
		case <-time.After(160 * time.Millisecond):
		case <-ctx.Done():
			return "", ctx.Err()
		}
	}
	count, e := oleutil.CallMethod(doc, "ComputeStatistics", int32(0))
	if e != nil {
		return "", errors.New("Đã nhập nội dung nhưng chưa đọc được số từ trong Word.")
	}
	defer count.Clear()
	if int(count.Val) != len(words) {
		return "", fmt.Errorf("Word đếm được %d từ thay vì %d. Bản nháp chưa lưu.", count.Val, len(words))
	}
	return fmt.Sprintf("Microsoft Word xác nhận %d từ trong tài liệu mới. Chưa lưu.", len(words)), nil
}
