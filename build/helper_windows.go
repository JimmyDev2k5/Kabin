//go:build dev || production

package buildassets

import "embed"

//go:embed all:.computer-use/windows/app
var Helper embed.FS

const HelperRoot = ".computer-use/windows/app"
