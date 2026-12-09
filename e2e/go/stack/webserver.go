package stack

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
)

// StartWebServer serves a built web app from dir as the stack's web container does (deploy/web/nginx.conf): a
// file by its name, a missing build file as 404, and every other path as the page. It returns the address to give
// a broker as Options.WebURL.
func StartWebServer(t testing.TB, dir string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rel := path.Clean("/" + r.URL.Path)
		file := filepath.Join(dir, filepath.FromSlash(rel))
		hashed := strings.HasPrefix(rel, "/assets/")
		if st, err := os.Stat(file); err != nil || st.IsDir() {
			if hashed {
				http.NotFound(w, r)
				return
			}
			file = filepath.Join(dir, "index.html")
		}
		if hashed {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		http.ServeFile(w, r, file)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}
