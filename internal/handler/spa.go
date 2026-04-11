package handler

import (
	"io/fs"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// SPAHandler returns an echo handler that serves files from fsys.
// If the requested file is not found, it falls back to serving index.html
// (standard SPA behavior for client-side routing).
func SPAHandler(fsys fs.FS) echo.HandlerFunc {
	fileServer := http.FileServer(http.FS(fsys))

	return func(c echo.Context) error {
		path := c.Request().URL.Path

		// Strip leading slash for fs.Open
		name := strings.TrimPrefix(path, "/")
		if name == "" {
			name = "index.html"
		}

		// Try to open the requested file
		f, err := fsys.Open(name)
		if err == nil {
			f.Close()
			// File exists — serve it directly
			fileServer.ServeHTTP(c.Response(), c.Request())
			return nil
		}

		// File not found — serve index.html (SPA fallback)
		c.Request().URL.Path = "/"
		fileServer.ServeHTTP(c.Response(), c.Request())
		return nil
	}
}
