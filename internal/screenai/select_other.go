//go:build !darwin && !windows

package screenai

import (
	"context"
	"errors"
)

func selectRegion(context.Context, string) error { return errors.New("unsupported platform") }
