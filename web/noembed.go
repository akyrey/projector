//go:build !embedui

package ui

import "io/fs"

// UI returns nil: this binary was built without the embedded frontend.
func UI() fs.FS { return nil }
