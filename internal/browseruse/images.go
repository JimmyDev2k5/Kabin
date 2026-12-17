package browseruse

import (
	"errors"
	"io"
	"net/http"

	"os"
	"path/filepath"

	"kabin/internal/store"
)

const maxDownloadedImage = 12 << 20

type downloadedImage struct {
	TaskID     string `json:"taskId"`
	DownloadID int    `json:"downloadId"`
	Origin     string `json:"origin"`
	Path       string `json:"path"`
	Size       int64  `json:"size"`
}

func readDownloadedImage(item downloadedImage) (store.GeneratedFilePreview, error) {
	var preview store.GeneratedFilePreview
	if item.Size <= 0 || item.Size > maxDownloadedImage || !localDownload(item.Path) {
		return preview, errors.New("Kabin chỉ nhập ảnh tải xuống tối đa 12 MiB từ ổ đĩa cục bộ.")
	}
	info, err := os.Lstat(item.Path)
	if err != nil || !info.Mode().IsRegular() || info.Size() != item.Size {
		return preview, errors.New("File ảnh không còn ở trạng thái Chrome ghi nhận khi tải xong.")
	}
	file, err := os.Open(item.Path)
	if err != nil {
		return preview, errors.New("Không mở được file ảnh tải về.")
	}
	defer file.Close()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) || opened.Size() != item.Size {
		return preview, errors.New("File ảnh đã thay đổi trong lúc mở.")
	}
	data, err := io.ReadAll(io.LimitReader(file, item.Size+1))
	if err != nil || int64(len(data)) != item.Size {
		return preview, errors.New("Không đọc được đầy đủ file ảnh tải về.")
	}
	mime := http.DetectContentType(data)
	switch mime {
	case "image/png", "image/jpeg", "image/gif", "image/webp", "image/bmp":
		return store.GeneratedFilePreview{GeneratedFileCard: store.GeneratedFileCard{
			Name: filepath.Base(item.Path), Size: item.Size, MimeType: mime,
		}, Data: data}, nil
	default:
		return preview, errors.New("Định dạng ảnh tải xuống chưa hỗ trợ xem trước.")
	}
}
