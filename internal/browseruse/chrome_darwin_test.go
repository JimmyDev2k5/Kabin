package browseruse

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDarwinLocalFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "hình mẫu.png")
	png := []byte("\x89PNG\r\n\x1a\n")
	if err := os.WriteFile(path, png, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := readDownloadedImage(downloadedImage{Path: path, Size: int64(len(png))}); err != nil {
		t.Fatal(err)
	}
	if localDownload("relative.png") {
		t.Fatal("accepted relative download")
	}
	if got, decision := evaluateUploadAction(path, nil, `Tải "`+path+`" lên`); !decision.allowed || got != path {
		t.Fatal("quoted upload rejected")
	}
	for _, prompt := range []string{"https://example.org" + path, "file://" + path, "không có tệp"} {
		if _, decision := evaluateUploadAction(path, nil, prompt); decision.allowed {
			t.Fatalf("unrequested upload for %q", prompt)
		}
	}
	if paths := promptPaths("open https://example.org/tmp/foo.png và /tmp/file.png"); len(paths) != 1 || paths[0] != "/tmp/file.png" {
		t.Fatal(paths)
	}
}
