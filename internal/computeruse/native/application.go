package native

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"kabin/internal/uicontrol"
)

// Application paths come only from platform discovery or the native picker.
// Neither the model nor a UI control supplies a launch path or arguments.
type Application struct {
	Key, Name, Path string
}

var ErrApplication = errors.New("Không thể mở hoặc xác minh ứng dụng. Kiểm tra quyền, vị trí cài đặt và cửa sổ đang hoạt động.")

func CustomApplication(path string) (Application, error) {
	if !filepath.IsAbs(path) || strings.HasPrefix(path, `\\`) || strings.ContainsAny(path, "\r\n\x00") {
		return Application{}, ErrApplication
	}
	path, err := filepath.EvalSymlinks(path)
	if err != nil || strings.HasPrefix(path, `\\`) || !customAllowed(path) {
		return Application{}, ErrApplication
	}
	if self, err := os.Executable(); err == nil && (strings.EqualFold(self, path) || strings.HasPrefix(self, path+string(filepath.Separator))) {
		return Application{}, ErrApplication
	}
	name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	return Application{Key: "other", Name: name, Path: path}, nil
}

func (a Application) Matches(w uicontrol.Window) bool {
	return w.PID != 0 && a.Key == w.Key && a.Path != "" && appPathMatches(a, w)
}
