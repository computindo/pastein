//go:build !fs_embed

package public

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

var FS fs.FS

func init() {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		FS = os.DirFS(".")
		return
	}
	FS = os.DirFS(filepath.Dir(file))
}
