//go:build !kabin_probe

package probe

import "context"

func StartPanel(context.Context) bool { return false }
