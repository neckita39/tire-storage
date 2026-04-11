package handler

import (
	"tire-storage/internal/config"
	"tire-storage/internal/middleware"
	"tire-storage/internal/model"
	"tire-storage/internal/storage"

	"github.com/gorilla/sessions"
	"github.com/labstack/echo/v4"
)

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

// logAudit creates an audit entry using the currently authenticated user from context.
func (h *Handler) logAudit(c echo.Context, action, entityType string, entityID *int, details string) {
	userID, _, _ := middleware.GetUserFromContext(c)
	entry := &model.AuditEntry{
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		IPAddress:  c.RealIP(),
	}
	if userID > 0 {
		entry.UserID = &userID
	}
	h.AuditStore.Log(entry)
}

// logAuditForUser creates an audit entry for a specific user (useful during login).
func (h *Handler) logAuditForUser(user *model.User, c echo.Context, action, entityType string, entityID *int, details string) {
	entry := &model.AuditEntry{
		UserID:     &user.ID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		Details:    details,
		IPAddress:  c.RealIP(),
	}
	h.AuditStore.Log(entry)
}
