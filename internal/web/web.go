// Package web holds caisson's HTML views (templ) and static assets.
package web

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"io/fs"
	"net/http"
	"sync"
)

//go:embed static
var static embed.FS

// assetHashes maps each file in static/ to a short hash of its contents.
var assetHashes = sync.OnceValue(func() map[string]string {
	hashes := make(map[string]string)
	sub, _ := fs.Sub(static, "static")
	_ = fs.WalkDir(sub, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(sub, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		hashes[path] = hex.EncodeToString(sum[:])[:12]
		return nil
	})
	return hashes
})

// Asset returns the URL for a file in static/, e.g. Asset("app.css") is
// "/static/app.css?v=3f2a…". The version changes whenever the file does, so
// browsers can cache it for good yet never see a stale copy.
func Asset(name string) string {
	if h, ok := assetHashes()[name]; ok {
		return "/static/" + name + "?v=" + h
	}
	return "/static/" + name
}

// StaticHandler serves the embedded files in static/ (mount it at /static/
// with http.StripPrefix). Requests for the current version (from Asset) are
// cached for a year; anything else must be revalidated.
func StaticHandler() http.Handler {
	sub, _ := fs.Sub(static, "static") // the directory is embedded, so this can't fail
	files := http.FileServerFS(sub)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if v := r.URL.Query().Get("v"); v != "" && v == assetHashes()[r.URL.Path] {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		files.ServeHTTP(w, r)
	})
}
