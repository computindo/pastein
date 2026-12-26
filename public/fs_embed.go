//go:build fs_embed

package public

import (
	"embed"
	"io/fs"
)

//go:embed all:.vite assets icons sw.js manifest.webmanifest
var embedFS embed.FS

var FS fs.FS

func init() {
	FS = embedFS
}
