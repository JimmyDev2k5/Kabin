package chromehost

import (
	"os"
	"os/exec"
	"path/filepath"
)

func chromeRegistration(_ string) (string, bool, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", false, err
	}
	return filepath.Join(base, "Google", "Chrome", "NativeMessagingHosts", hostID+".json"), true, nil
}
func hostInUse(error) bool        { return false }
func registerChrome(string) error { return nil }
func showChromeSetup(folder string) {
	// The UI also shows the folder and URL if Chrome is not installed.
	_ = exec.Command("/usr/bin/open", "-b", "com.google.Chrome", "chrome://extensions/").Run()
	_ = exec.Command("/usr/bin/open", "-R", folder).Run()
}
