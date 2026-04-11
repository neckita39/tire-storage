package handler

import (
	"net/http"

	"tire-storage/internal/middleware"

	"github.com/labstack/echo/v4"
)

// apiLoginRequest is the JSON body for POST /api/login.
type apiLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// APILogin authenticates a user and creates a session.
// POST /api/login
func (h *Handler) APILogin(c echo.Context) error {
	var req apiLoginRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат запроса",
		})
	}

	ip := c.RealIP()

	// Check rate limiter
	if h.LoginLimiter.IsBlocked(ip) {
		return c.JSON(http.StatusTooManyRequests, map[string]interface{}{
			"error": "Слишком много попыток входа. Попробуйте позже.",
		})
	}

	// Validate input
	if req.Username == "" || req.Password == "" {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Введите логин и пароль",
		})
	}

	// Look up user
	user, err := h.UserStore.GetByUsername(req.Username)
	if err != nil {
		h.LoginLimiter.RecordFailure(ip)
		h.logAudit(c, "login_failed", "session", nil, "")
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": "Неверный логин или пароль",
		})
	}

	// Check if active
	if !user.IsActive {
		h.LoginLimiter.RecordFailure(ip)
		h.logAudit(c, "login_failed", "session", nil, "")
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": "Учётная запись деактивирована",
		})
	}

	// Check password
	if !h.UserStore.CheckPassword(user, req.Password) {
		h.LoginLimiter.RecordFailure(ip)
		h.logAudit(c, "login_failed", "session", nil, "")
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": "Неверный логин или пароль",
		})
	}

	// Success
	h.LoginLimiter.RecordSuccess(ip)

	if err := middleware.CreateSession(c, h.SessionStore, user); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка создания сессии",
		})
	}

	h.logAuditForUser(user, c, "login", "session", nil, "")

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":       user.ID,
			"username": user.Username,
			"role":     user.Role,
		},
	})
}

// APILogout destroys the current session.
// POST /api/logout
func (h *Handler) APILogout(c echo.Context) error {
	h.logAudit(c, "logout", "session", nil, "")
	middleware.DestroySession(c, h.SessionStore)
	return c.NoContent(http.StatusNoContent)
}

// APIMe returns the current authenticated user.
// GET /api/me
func (h *Handler) APIMe(c echo.Context) error {
	userID, username, role := middleware.GetUserFromContext(c)
	if userID == 0 {
		return c.JSON(http.StatusUnauthorized, map[string]interface{}{
			"error": "Не авторизован",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": map[string]interface{}{
			"id":       userID,
			"username": username,
			"role":     role,
		},
	})
}
