package web

import (
	"bytes"
	"io/fs"
	"log"
	"net/http"
)

// noUIPage is served by binaries built without the frontend, such as those
// from a plain `go build` or `go install`.
const noUIPage = `<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>projector</title></head>
<body>
<h1>The dashboard is not included in this build</h1>
<p>Install a release of projector, or run <code>make build</code> in its repository (needs Node).</p>
</body>
</html>
`

// WithUI sets the built frontend: index.html and what it loads from /assets/.
func WithUI(ui fs.FS) Option { return func(s *Server) { s.ui = ui } }

// pageRoutes serves the frontend. The page itself is never cached, so it always
// matches the binary; assets have content hashes in their names.
func (s *Server) pageRoutes(mux *http.ServeMux) {
	page := []byte(noUIPage)
	if s.ui != nil {
		built, err := fs.ReadFile(s.ui, "index.html")
		if err != nil {
			panic(err) // the embedded tree is fixed at build time
		}
		page = built
		files := http.FileServerFS(s.ui)
		mux.Handle("GET /assets/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			files.ServeHTTP(w, r)
		}))
		mux.Handle("GET /icon.svg", files)
	}
	page = bytes.Replace(page, []byte("</head>"), []byte(s.extraHead+"</head>"), 1)

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if _, err := w.Write(page); err != nil {
			log.Printf("write response: %v", err)
		}
	})
}
