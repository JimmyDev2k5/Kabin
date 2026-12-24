package screenai

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
)

func Capture(ctx context.Context) (string, error) {
	return capture(ctx, selectRegion)
}

func capture(ctx context.Context, selectRegion func(context.Context, string) error) (string, error) {
	dir, err := os.MkdirTemp("", "kabin-snip-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(dir)
	path := filepath.Join(dir, "selection.png")
	if err := selectRegion(ctx, path); err != nil {
		return "", err
	}
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if info.Size() > 10<<20 {
		return "", errors.New("attachmentLimit")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(data), nil
}
