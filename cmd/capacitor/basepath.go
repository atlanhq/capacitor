package main

import (
	"net/http"
	"strings"
)

// withBasePath serves h under basePath (ATLAN PATCH).
//
// An empty basePath returns h unchanged, so default behaviour is identical to
// upstream. Otherwise:
//   - "<basePath>"            redirects to "<basePath>/"
//   - "<basePath>/<rest>"     is served by h as "/<rest>"
//   - anything else           is 404
func withBasePath(basePath string, h http.Handler) http.Handler {
	basePath = "/" + strings.Trim(basePath, "/")
	if basePath == "/" {
		return h
	}

	mux := http.NewServeMux()
	mux.Handle(basePath+"/", http.StripPrefix(basePath, h))
	mux.HandleFunc(basePath, func(w http.ResponseWriter, r *http.Request) {
		target := basePath + "/"
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently)
	})
	return mux
}
