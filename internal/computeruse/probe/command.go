// Package probe contains opt-in diagnostics for the packaged desktop app.
package probe

import (
	"fmt"
	"runtime"

	"kabin/internal/computeruse/helper"
)

// RunDiagnostic handles commands that do not need the main Wails window.
func RunDiagnostic(args []string) (bool, error) {
	if len(args) != 1 {
		return false, nil
	}
	switch args[0] {
	case "--computer-use-permissions", "--computer-use-request-access":
		var agent helper.Device
		defer agent.Shutdown()
		ax, ready, err := agent.Status()
		// Keep status checks read-only. Only the explicit setup command may
		// ask the installed helper to open macOS Accessibility settings.
		if err == nil && !ax && args[0] == "--computer-use-request-access" && runtime.GOOS == "darwin" {
			if err = agent.RequestAccess(); err != nil {
				return true, err
			}
			fmt.Println("Bật Trợ năng cho ~/Applications/Kabin Computer Use.app rồi chạy lại --computer-use-permissions.")
			return true, nil
		}
		if err == nil {
			fmt.Printf("helper=%q accessibility=%t ready=%t\n", helper.Name, ax, ready)
		}
		return true, err
	case "--computer-use-test":
		if err := runRoundTrip(); err != nil {
			testResult(err.Error())
			return true, err
		}
		testResult("Đã trở lại cửa sổ ban đầu và xác minh nguyên văn nội dung thử.")
		return true, nil
	default:
		return false, nil
	}
}
