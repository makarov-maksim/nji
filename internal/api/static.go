package api

import (
	"io/fs"
	"net/http"
	"strings"

	"lp.ag-media.ru/web"
)

func SPAHandler() http.Handler {
	dist, _ := fs.Sub(web.DistFS, "dist")
	fileServer := http.FileServer(http.FS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Serve API requests normally (they won't reach here due to routing)
		// For static files, try to serve; if not found, serve index.html (SPA)
		path := r.URL.Path
		if path == "/" || strings.HasPrefix(path, "/api") {
			fileServer.ServeHTTP(w, r)
			return
		}
		// Try static file first
		if _, err := fs.Stat(dist, strings.TrimPrefix(path, "/")); err != nil {
			// Not found — serve index.html for SPA routing
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}
