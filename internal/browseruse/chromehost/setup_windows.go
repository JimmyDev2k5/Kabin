package chromehost

import (
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const chromeRegistry = `Software\Google\Chrome\NativeMessagingHosts\` + hostID

func chromeRegistration(dir string) (string, bool, error) {
	registered := false
	file := filepath.Join(dir, hostID+".json")
	for _, view := range []uint32{registry.WOW64_32KEY, registry.WOW64_64KEY} {
		key, err := registry.OpenKey(registry.CURRENT_USER, chromeRegistry, registry.QUERY_VALUE|view)
		if errors.Is(err, registry.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", false, err
		}
		value, _, err := key.GetStringValue("")
		key.Close()
		registered = true
		if err != nil || !strings.EqualFold(file, value) {
			return "", false, errRegistration
		}
	}
	return file, registered, nil
}
func hostInUse(err error) bool {
	var rename *os.LinkError
	return errors.As(err, &rename) && rename.Op == "rename" &&
		(errors.Is(err, windows.ERROR_SHARING_VIOLATION) || errors.Is(err, windows.ERROR_ACCESS_DENIED))
}
func registerChrome(path string) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, chromeRegistry, registry.SET_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return err
	}
	defer k.Close()
	return k.SetStringValue("", path)
}
func showChromeSetup(folder string) {
	for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		root := os.Getenv(key)
		if !filepath.IsAbs(root) {
			continue
		}
		chrome := filepath.Join(root, "Google", "Chrome", "Application", "chrome.exe")
		if cmd := exec.Command(chrome, "chrome://extensions/"); cmd.Start() == nil {
			go cmd.Wait()
			break
		}
	}
	if root := os.Getenv("SystemRoot"); filepath.IsAbs(root) {
		if cmd := exec.Command(filepath.Join(root, "explorer.exe"), "/select,", folder); cmd.Start() == nil {
			go cmd.Wait()
		}
	}
}
