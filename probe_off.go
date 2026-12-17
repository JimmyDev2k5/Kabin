//go:build !kabin_probe

package main

import "context"

func startProbe(context.Context) bool { return false }
