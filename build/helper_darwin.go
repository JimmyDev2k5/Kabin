//go:build dev || production

package buildassets

import "embed"

//go:embed all:.computer-use/darwin/app.app
var Helper embed.FS

const HelperRoot = ".computer-use/darwin/app.app"
