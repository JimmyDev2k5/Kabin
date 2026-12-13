package orchestrator

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"kabin/internal/store"
	"kabin/internal/worktree"
)

const (
	maxTextPreview  = 256 << 10
	maxMediaPreview = 12 << 20
	maxTurnPreviews = 32 << 20
)

const generatedFileInstructions = `When the user asks you to generate files, save the actual deliverables inside the working directory so Kabin can show them in Chat. If a tool returns a generated file elsewhere, copy the result into the working directory when permitted. Mention a generated file only after you have its result.`

// existingTurnFiles records the paths before the agent starts. Follow-up turns
// share a worktree, so a diff against HEAD would repeat files from previous turns.
func existingTurnFiles(ctx context.Context, dir string) (map[string]bool, error) {
	paths, err := worktree.ListFiles(ctx, dir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	files := make(map[string]bool, len(paths))
	for _, name := range paths {
		info, err := root.Lstat(name)
		if err == nil && info.Mode().IsRegular() {
			files[name] = true
		}
	}
	return files, nil
}

func generatedWorktreeFiles(ctx context.Context, dir string, before map[string]bool) ([]store.GeneratedFilePreview, error) {
	paths, err := worktree.ListFiles(ctx, dir)
	if err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	slices.Sort(paths)
	remaining := maxTurnPreviews
	var files []store.GeneratedFilePreview
	for _, name := range slices.Compact(paths) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if before[name] {
			continue
		}
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() {
			continue
		}
		file := readGeneratedFile(root, name, info, remaining)
		remaining -= len(file.Text) + len(file.Data)
		files = append(files, file)
	}
	return files, nil
}

func readGeneratedFile(root *os.Root, name string, info fs.FileInfo, remaining int) store.GeneratedFilePreview {
	file := store.GeneratedFilePreview{GeneratedFileCard: store.GeneratedFileCard{
		Name: name, Size: info.Size(), MimeType: "application/octet-stream",
	}}
	input, err := root.Open(name)
	if err != nil {
		return file
	}
	defer input.Close()
	opened, err := input.Stat()
	if err != nil || !os.SameFile(info, opened) {
		return file
	}
	data, err := io.ReadAll(io.LimitReader(input, maxTextPreview+1))
	if err != nil {
		return file
	}
	file.MimeType = previewMimeType(data)
	if mediaExtension(file.MimeType) != "" && file.Size <= int64(min(maxMediaPreview, remaining)) {
		rest, err := io.ReadAll(io.LimitReader(input, file.Size+1-int64(len(data))))
		if err == nil && int64(len(data)+len(rest)) == file.Size {
			file.Data = append(data, rest...)
		}
		return file
	}
	if strings.HasPrefix(file.MimeType, "text/") {
		limit := min(len(data), maxTextPreview, remaining)
		for limit > 0 && limit < len(data) && !utf8.RuneStart(data[limit]) {
			limit--
		}
		if utf8.Valid(data[:limit]) && bytes.IndexByte(data, 0) < 0 {
			file.Text = string(data[:limit])
			file.Truncated = int64(limit) < file.Size && limit > 0
		}
	}
	return file
}

func previewMimeType(data []byte) string {
	return strings.TrimSuffix(http.DetectContentType(data), "; charset=utf-8")
}

func mediaExtension(mimeType string) string {
	switch mimeType {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/bmp":
		return ".bmp"
	case "audio/wave":
		return ".wav"
	case "audio/mpeg":
		return ".mp3"
	case "application/ogg":
		return ".ogg"
	case "video/mp4":
		return ".mp4"
	case "video/webm":
		return ".webm"
	default:
		return ""
	}
}

type returnedFiles struct {
	mu     sync.Mutex
	files  []returnedFile
	bytes  int
	closed bool
}

type returnedFile struct {
	store.GeneratedFilePreview
	named bool
}

// capture takes embedded files from ACP reply chunks before they reach the
// activity log. URIs supply a display name and are never opened or fetched.
func (r *returnedFiles) capture(payload string) bool {
	var update struct {
		Type    string `json:"sessionUpdate"`
		Content struct {
			Type     string `json:"type"`
			URI      string `json:"uri"`
			Data     string `json:"data"`
			Resource struct {
				URI  string  `json:"uri"`
				Text *string `json:"text"`
				Blob string  `json:"blob"`
			} `json:"resource"`
		} `json:"content"`
	}
	if !strings.Contains(payload, `"agent_message_chunk"`) || json.Unmarshal([]byte(payload), &update) != nil || update.Type != "agent_message_chunk" {
		return false
	}
	content := update.Content
	if content.Type != "image" && content.Type != "audio" && content.Type != "resource" {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return true
	}
	file := store.GeneratedFilePreview{}
	uri := content.URI
	if content.Type == "resource" {
		uri, content.Data = content.Resource.URI, content.Resource.Blob
	}
	if content.Resource.Text != nil {
		file.Size = int64(len(*content.Resource.Text))
		file.MimeType = "text/plain"
		limit := min(len(*content.Resource.Text), maxTextPreview, maxTurnPreviews-r.bytes)
		for limit > 0 && limit < len(*content.Resource.Text) && !utf8.RuneStart((*content.Resource.Text)[limit]) {
			limit--
		}
		file.Text = (*content.Resource.Text)[:limit]
		file.Truncated = int64(limit) < file.Size && limit > 0
	} else {
		size := base64.StdEncoding.DecodedLen(len(content.Data))
		file.Size = int64(size)
		file.MimeType = "application/octet-stream"
		if size <= maxMediaPreview+2 && size <= maxTurnPreviews-r.bytes+2 {
			data, err := base64.StdEncoding.DecodeString(content.Data)
			if err != nil || len(data) == 0 {
				return true
			}
			file.Size = int64(len(data))
			file.MimeType = previewMimeType(data)
			if mediaExtension(file.MimeType) != "" && len(data) <= min(maxMediaPreview, maxTurnPreviews-r.bytes) {
				file.Data = data
			}
		}
	}
	if ref, err := url.Parse(uri); err == nil && ref.Path != "" && !strings.HasSuffix(ref.Path, "/") {
		file.Name = filepath.Base(path.Base(ref.Path))
	}
	named := file.Name != "" && file.Name != "." && file.Name != ".."
	if !named {
		file.Name = fmt.Sprintf("%s-%d%s", content.Type, len(r.files)+1, mediaExtension(file.MimeType))
	}
	for _, previous := range r.files {
		if (previous.Name == file.Name || !previous.named && !named) && samePreview(previous.GeneratedFilePreview, file) {
			return true
		}
	}
	r.bytes += len(file.Data) + len(file.Text)
	r.files = append(r.files, returnedFile{GeneratedFilePreview: file, named: named})
	return true
}

func (r *returnedFiles) take() []returnedFile {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	returned := r.files
	r.files = nil
	return returned
}

func samePreview(a, b store.GeneratedFilePreview) bool {
	return a.Size == b.Size && a.Text == b.Text && bytes.Equal(a.Data, b.Data)
}

func mergeGeneratedFiles(files []store.GeneratedFilePreview, returned []returnedFile) []store.GeneratedFilePreview {
	remaining := maxTurnPreviews
	for _, file := range files {
		remaining -= len(file.Data) + len(file.Text)
	}
	for _, result := range returned {
		file := result.GeneratedFilePreview
		if slices.ContainsFunc(files, func(existing store.GeneratedFilePreview) bool {
			return (file.Name == path.Base(existing.Name) || !result.named && len(file.Data) > 0) && samePreview(existing, file)
		}) {
			continue
		}
		if len(file.Data)+len(file.Text) > remaining {
			file.Data, file.Text, file.Truncated = nil, "", false
		}
		remaining -= len(file.Data) + len(file.Text)
		files = append(files, file)
	}
	return files
}
