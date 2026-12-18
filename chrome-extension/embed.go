package chromeextension

import "embed"

// Only runtime assets. Never execute a script from the user's download folder.
//
//go:embed manifest.json *.js *.css *.html icons/*.png
var Files embed.FS
