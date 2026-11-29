// Package web holds caisson's HTML views (templ) and static assets.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var static embed.FS

// StaticHandler serves the embedded files in static/ (mount it at /static/).
func StaticHandler() http.Handler {
	sub, _ := fs.Sub(static, "static") // the directory is embedded, so this can't fail
	files := http.FileServerFS(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=3600")
		files.ServeHTTP(w, r)
	})
}
