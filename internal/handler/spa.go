package handler

import (
	"io/fs"
	"net/http"
	"os"
	"strings"

	"github.com/labstack/echo/v4"
)

// SPAMiddleware returns Echo middleware that serves a React SPA from the given
// directory. Static assets (JS, CSS, images) are served directly. Any request
// that does not match a file and does not target an API or server-rendered
// route gets index.html (standard SPA client-side routing fallback).
func SPAMiddleware(dir string) echo.MiddlewareFunc {
	fsys := os.DirFS(dir)
	fileServer := http.FileServer(http.FS(fsys))

	// Cache index.html at startup — it never changes at runtime
	indexHTML, _ := os.ReadFile(dir + "/index.html")

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			path := c.Request().URL.Path

			// Let API routes, print route, health, and static assets pass through
			if strings.HasPrefix(path, "/api/") ||
				strings.HasPrefix(path, "/orders/") ||
				strings.HasPrefix(path, "/static/") ||
				path == "/health" {
				return next(c)
			}

			// Strip leading slash for fs.Open
			name := strings.TrimPrefix(path, "/")
			if name == "" {
				name = "index.html"
			}

			// Try to open the requested file from the SPA dist directory
			f, err := fsys.Open(name)
			if err == nil {
				f.Close()
				// Check it is a file, not a directory
				info, statErr := fs.Stat(fsys, name)
				if statErr == nil && !info.IsDir() {
					fileServer.ServeHTTP(c.Response(), c.Request())
					return nil
				}
			}

			// File not found — serve cached index.html (SPA fallback)
			if indexHTML == nil {
				return next(c)
			}
			return c.HTMLBlob(http.StatusOK, indexHTML)
		}
	}
}
