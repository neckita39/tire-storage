package handler

import (
	"tire-storage/internal/config"
	"tire-storage/internal/middleware"
	"tire-storage/internal/storage"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

const flashSessionName = "tire_flash"

// Handler holds dependencies for all HTTP handlers.
type Handler struct {
	OrderStore    *storage.OrderStore
	UserStore     *storage.UserStore
	AuditStore    *storage.AuditStore
	SettingsStore *storage.SettingsStore
	SearchStore   *storage.SearchStore
	SessionStore  *sessions.CookieStore
	LoginLimiter  *middleware.LoginLimiter
	Config        *config.Config
}

// setFlash stores a flash message in the session.
func (h *Handler) setFlash(c echo.Context, message string) {
	sess, err := h.SessionStore.Get(c.Request(), flashSessionName)
	if err != nil {
		sess, _ = h.SessionStore.New(c.Request(), flashSessionName)
	}
	sess.AddFlash(message)
	sess.Save(c.Request(), c.Response())
}

// getFlash retrieves and clears flash messages from the session.
func (h *Handler) getFlash(c echo.Context) string {
	sess, err := h.SessionStore.Get(c.Request(), flashSessionName)
	if err != nil {
		return ""
	}
	flashes := sess.Flashes()
	if len(flashes) == 0 {
		return ""
	}
	sess.Save(c.Request(), c.Response())
	if msg, ok := flashes[0].(string); ok {
		return msg
	}
	return ""
}

// csrfToken gets the CSRF token from the echo context.
func csrfToken(c echo.Context) string {
	if token, ok := c.Get("csrf_token").(string); ok {
		return token
	}
	return ""
}
