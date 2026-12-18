package probe

import "golang.org/x/sys/windows"

func probeDialog(text string, flags uint32) bool {
	msg, _ := windows.UTF16PtrFromString(text)
	title, _ := windows.UTF16PtrFromString("Kabin Computer Use")
	result, _ := windows.MessageBox(0, msg, title, flags)
	const idYes = 6 // Win32 IDYES
	return result == idYes
}
func confirmTest(goal string) bool {
	return probeDialog(goal+"\n\nChỉ thử với tài liệu trống. Ollama nhận yêu cầu, nhãn và trạng thái giao diện. Di chuột hoặc nhấn phím để dừng.", windows.MB_YESNO|windows.MB_DEFBUTTON2)
}
func testResult(text string) { probeDialog(text, windows.MB_OK) }
