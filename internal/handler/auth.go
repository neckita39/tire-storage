package handler

import (
	"net/http"

	"tire-storage/internal/middleware"
	"tire-storage/internal/model"
	"tire-storage/templates"

	"github.com/labstack/echo/v4"
)

// LoginPage renders the login page.
func (h *Handler) LoginPage(c echo.Context) error {
	return templates.Login("", csrfToken(c)).Render(c.Request().Context(), c.Response())
}

// LoginSubmit processes the login form.
func (h *Handler) LoginSubmit(c echo.Context) error {
	username := c.FormValue("username")
	password := c.FormValue("password")
	ip := c.RealIP()

	// Check rate limiter
	if h.LoginLimiter.IsBlocked(ip) {
		return templates.Login("Слишком много попыток входа. Попробуйте позже.", csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	// Validate input
	if username == "" || password == "" {
		return templates.Login("Введите логин и пароль", csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	// Look up user
	user, err := h.UserStore.GetByUsername(username)
	if err != nil {
		h.LoginLimiter.RecordFailure(ip)
		h.logAudit(c, "login_failed", "session", nil, "")
		return templates.Login("Неверный логин или пароль", csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	// Check if active
	if !user.IsActive {
		h.LoginLimiter.RecordFailure(ip)
		h.logAudit(c, "login_failed", "session", nil, "")
		return templates.Login("Учётная запись деактивирована", csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	// Check password
	if !h.UserStore.CheckPassword(user, password) {
		h.LoginLimiter.RecordFailure(ip)
		h.logAudit(c, "login_failed", "session", nil, "")
		return templates.Login("Неверный логин или пароль", csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	// Success
	h.LoginLimiter.RecordSuccess(ip)

	if err := middleware.CreateSession(c, h.SessionStore, user); err != nil {
		return templates.Login("Ошибка создания сессии", csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	h.logAuditForUser(user, c, "login", "session", nil, "")

	return c.Redirect(http.StatusFound, "/orders")
}

// Logout destroys the session and redirects to login.
func (h *Handler) Logout(c echo.Context) error {
	h.logAudit(c, "logout", "session", nil, "")

	middleware.DestroySession(c, h.SessionStore)
	return c.Redirect(http.StatusFound, "/login")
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
