// Package probe contains opt-in diagnostics for the packaged desktop app.
package probe

import (
	"fmt"

	"kabin/internal/computeruse/helper"
)

// RunDiagnostic handles commands that do not need the main Wails window.
func RunDiagnostic(args []string) (bool, error) {
	if len(args) != 1 {
		return false, nil
	}
	switch args[0] {
	case "--computer-use-permissions":
		var agent helper.Device
		ax, ready, err := agent.Status()
		agent.Shutdown()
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
