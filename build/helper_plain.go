//go:build !dev && !production

package buildassets

import "embed"

// A plain go test or helper build must never require an existing helper.
var Helper embed.FS

const HelperRoot = "unavailable"
