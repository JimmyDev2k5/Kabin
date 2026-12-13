package browseruse

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"kabin/internal/store"
)

const maxDownloadedImage = 12 << 20

var taskIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

type downloadedImage struct {
	TaskID     string `json:"taskId"`
	DownloadID int    `json:"downloadId"`
	Origin     string `json:"origin"`
	Path       string `json:"path"`
	Size       int64  `json:"size"`
}

func importImage(message request) error {
	item := message.Download
	if item == nil || !taskIDPattern.MatchString(item.TaskID) || item.DownloadID < 0 ||
		len(message.Prompt) > 8000 || message.Agent != "codex" && message.Agent != "agy" {
		return errors.New("Dữ liệu ảnh tải xuống không hợp lệ.")
	}
	origin, err := url.Parse(item.Origin)
	if err != nil || origin.User != nil || origin.Hostname() == "" || origin.Path != "" ||
		origin.Scheme != "https" && origin.Scheme != "http" || len(origin.Host) > 256 {
		return errors.New("Website của ảnh tải xuống không hợp lệ.")
	}
	file, err := readDownloadedImage(*item)
	if err != nil {
		return err
	}
	databasePath, err := store.DefaultDBPath()
	if err != nil {
		return errors.New("Không tìm được dữ liệu Chat Kabin.")
	}
	db, err := store.Open(databasePath)
	if err != nil {
		return errors.New("Không mở được dữ liệu Chat Kabin.")
	}
	defer db.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.ImportBrowserImage(ctx, "", item.TaskID, item.DownloadID, origin.Host, message.Prompt, message.Agent, file); err != nil {
		return errors.New("Không lưu được ảnh vào Chat Kabin. File vẫn nằm trong thư mục tải xuống của Chrome.")
	}
	return nil
}

func readDownloadedImage(item downloadedImage) (store.GeneratedFilePreview, error) {
	var preview store.GeneratedFilePreview
	volume := filepath.VolumeName(item.Path)
	if !filepath.IsAbs(item.Path) || len(volume) != 2 || volume[1] != ':' || item.Size <= 0 || item.Size > maxDownloadedImage {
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
