// Package desktop runs the dashboard in a native window (Wails), for people
// who would rather not use a terminal. The window needs CGO and the platform's
// web view, so it is only compiled with -tags desktop (see `make desktop`).
package desktop

import (
	"errors"
	"strings"
)

// ErrNotBuilt is returned by Run in binaries without the window.
var ErrNotBuilt = errors.New("this projector was built without the desktop app: build it with `make desktop`")

// LaunchedFromBundle reports whether executable (os.Args[0]) is how macOS
// starts an .app from Finder or the Dock. A terminal user typing `projector`
// goes through PATH or a symlink instead.
func LaunchedFromBundle(executable string) bool {
	return strings.Contains(executable, ".app/Contents/MacOS/")
}
