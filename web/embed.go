//go:build embedui

// Package ui holds the built frontend, embedded when building with
// -tags embedui (see Makefile). Without the tag, UI() returns nil and the
// server shows a placeholder page, so `go test ./...` needs no Node build.
package ui

import (
	"embed"
	"io/fs"
)

//go:embed all:build
var build embed.FS

// UI returns the built frontend.
func UI() fs.FS {
	sub, err := fs.Sub(build, "build")
	if err != nil {
		panic(err)
	}
	return sub
}
