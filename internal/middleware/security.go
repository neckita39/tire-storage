package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

// CSRFMiddleware generates a CSRF token per session and validates it on
// state-changing requests (POST, PUT, PATCH, DELETE). The token is stored
// in the session and made available to templates via c.Set("csrf_token", ...).
// Templates should include it as: <input type="hidden" name="_csrf" value="{{.csrf_token}}">
func CSRFMiddleware(store *sessions.CookieStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			sess, err := store.Get(c.Request(), sessionName)
			if err != nil {
				// If session is corrupt, continue without CSRF (login page etc.)
				sess, _ = store.New(c.Request(), sessionName)
			}

			// Ensure a CSRF token exists in the session
			token, ok := sess.Values["csrf_token"].(string)
			if !ok || token == "" {
				token, err = generateCSRFToken()
				if err != nil {
					return echo.NewHTTPError(http.StatusInternalServerError, "Failed to generate CSRF token")
				}
				sess.Values["csrf_token"] = token
				if saveErr := sess.Save(c.Request(), c.Response()); saveErr != nil {
					return echo.NewHTTPError(http.StatusInternalServerError, "Failed to save session")
				}
			}

			// Make the token available to templates
			c.Set("csrf_token", token)

			// Validate token on state-changing methods
			method := c.Request().Method
			if method == http.MethodPost || method == http.MethodPut ||
				method == http.MethodPatch || method == http.MethodDelete {

				// Skip CSRF check for API endpoints if needed
				// (currently no API endpoints, but ready for the future)

				submitted := c.FormValue("_csrf")
				if submitted == "" {
					submitted = c.Request().Header.Get("X-CSRF-Token")
				}

				if submitted != token {
					return echo.NewHTTPError(http.StatusForbidden, "Недействительный CSRF-токен")
				}
			}

			return next(c)
		}
	}
}

// generateCSRFToken creates a cryptographically random hex string.
func generateCSRFToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// SecurityHeaders returns middleware that sets common security headers.
func SecurityHeaders() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			h := c.Response().Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
			h.Set("X-XSS-Protection", "0")

			err := next(c)

			// Set Cache-Control: no-store for authenticated pages
			if c.Get("user_id") != nil {
				h.Set("Cache-Control", "no-store")
			}

			return err
		}
	}
}

// rateLimiterEntry tracks request counts per IP.
type rateLimiterEntry struct {
	count     int
	windowEnd time.Time
}

// RateLimiter returns middleware that limits requests per IP address.
// If the number of requests exceeds the limit within the window, it returns 429.
func RateLimiter(requests int, window time.Duration) echo.MiddlewareFunc {
	var mu sync.Mutex
	entries := make(map[string]*rateLimiterEntry)

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			ip := c.RealIP()

			mu.Lock()
			entry, ok := entries[ip]
			now := time.Now()

			if !ok || now.After(entry.windowEnd) {
				// New window
				entries[ip] = &rateLimiterEntry{
					count:     1,
					windowEnd: now.Add(window),
				}
				mu.Unlock()
				return next(c)
			}

			entry.count++
			if entry.count > requests {
				mu.Unlock()
				return c.String(http.StatusTooManyRequests, "Слишком много запросов. Попробуйте позже.")
			}

			mu.Unlock()
			return next(c)
		}
	}
}
