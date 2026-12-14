package httpapi

import (
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gin-gonic/gin"
)

// serveFrontend serves the embedded React build and falls back to index.html
// for client-side routes. API paths are never swallowed by the fallback.
func (s *Server) serveFrontend(r *gin.Engine) {
	r.NoRoute(func(c *gin.Context) {
		reqPath := c.Request.URL.Path
		if strings.HasPrefix(reqPath, "/api/") || reqPath == "/healthz" {
			writeError(c, http.StatusNotFound, "not_found", "endpoint not found")
			return
		}

		if s.webFS != nil {
			name := strings.TrimPrefix(path.Clean(reqPath), "/")
			if name != "" && name != "." {
				if f, err := s.webFS.Open(name); err == nil {
					_ = f.Close()
					serveFile(c, s.webFS, name)
					return
				}
			}
			index, err := fs.ReadFile(s.webFS, "index.html")
			if err == nil {
				c.Header("Cache-Control", "no-cache")
				c.Data(http.StatusOK, "text/html; charset=utf-8", index)
				return
			}
		}

		c.String(http.StatusServiceUnavailable,
			"Teamboard frontend is not built. Run `npm install && npm run build` in web/ (or use the Vite dev server).")
	})
}

func serveFile(c *gin.Context, fsys fs.FS, name string) {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		writeError(c, http.StatusNotFound, "not_found", "file not found")
		return
	}
	contentType := mime.TypeByExtension(path.Ext(name))
	if contentType == "" {
		contentType = http.DetectContentType(data)
	}
	if strings.HasPrefix(name, "assets/") {
		// Vite fingerprints asset names, so they can be cached forever.
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "no-cache")
	}
	c.Data(http.StatusOK, contentType, data)
}
