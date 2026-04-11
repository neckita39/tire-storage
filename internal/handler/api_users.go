package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"tire-storage/internal/middleware"
	"tire-storage/internal/model"

	"github.com/labstack/echo/v4"
)

// userJSON converts a User to a JSON-friendly map (excluding password hash).
func userJSON(u *model.User) map[string]interface{} {
	return map[string]interface{}{
		"id":         u.ID,
		"username":   u.Username,
		"role":       u.Role,
		"is_active":  u.IsActive,
		"created_at": u.CreatedAt.Format(time.RFC3339),
	}
}

// APIUsersList handles GET /api/users — returns all users.
func (h *Handler) APIUsersList(c echo.Context) error {
	usersList, err := h.UserStore.List()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка загрузки пользователей",
		})
	}

	items := make([]map[string]interface{}, 0, len(usersList))
	for i := range usersList {
		items = append(items, userJSON(&usersList[i]))
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"users": items,
	})
}

// apiUserCreateRequest is the JSON body for POST /api/users.
type apiUserCreateRequest struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

// APIUserCreate handles POST /api/users — creates a new user (always role "admin").
func (h *Handler) APIUserCreate(c echo.Context) error {
	var req apiUserCreateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат запроса",
		})
	}

	errs := make(map[string]string)

	username := strings.TrimSpace(req.Username)
	if username == "" {
		errs["username"] = "Обязательное поле"
	}
	if req.Password == "" {
		errs["password"] = "Обязательное поле"
	} else if len(req.Password) < 8 {
		errs["password"] = "Минимум 8 символов"
	}
	if req.PasswordConfirm == "" {
		errs["password_confirm"] = "Обязательное поле"
	} else if req.Password != req.PasswordConfirm {
		errs["password_confirm"] = "Пароли не совпадают"
	}

	if len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "Validation failed",
			"fields": errs,
		})
	}

	user := &model.User{
		Username: username,
		Role:     "admin",
		IsActive: true,
	}

	if err := h.UserStore.Create(user, req.Password); err != nil {
		errMsg := "Ошибка создания пользователя"
		if strings.Contains(err.Error(), "UNIQUE") {
			errMsg = "Пользователь с таким логином уже существует"
		}
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": errMsg,
		})
	}

	h.logAudit(c, "create", "user", &user.ID, "")

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"user": userJSON(user),
	})
}

// apiUserUpdateRequest is the JSON body for PUT /api/users/:id.
type apiUserUpdateRequest struct {
	Username        string `json:"username"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"password_confirm"`
}

// APIUserUpdate handles PUT /api/users/:id — updates a user (+ password if provided).
func (h *Handler) APIUserUpdate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	user, err := h.UserStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Пользователь не найден",
		})
	}

	var req apiUserUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат запроса",
		})
	}

	errs := make(map[string]string)

	username := strings.TrimSpace(req.Username)
	if username == "" {
		errs["username"] = "Обязательное поле"
	}
	if req.Password != "" {
		if len(req.Password) < 8 {
			errs["password"] = "Минимум 8 символов"
		}
		if req.Password != req.PasswordConfirm {
			errs["password_confirm"] = "Пароли не совпадают"
		}
	}

	if len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "Validation failed",
			"fields": errs,
		})
	}

	user.Username = username
	// Keep existing role — admin users can't change roles via this endpoint

	if err := h.UserStore.Update(user); err != nil {
		errMsg := "Ошибка обновления"
		if strings.Contains(err.Error(), "UNIQUE") {
			errMsg = "Пользователь с таким логином уже существует"
		}
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": errMsg,
		})
	}

	// Update password if provided
	if req.Password != "" {
		if err := h.UserStore.UpdatePassword(id, req.Password); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": "Ошибка обновления пароля",
			})
		}
	}

	h.logAudit(c, "update", "user", &id, "")

	// Re-fetch to get updated data
	updated, err := h.UserStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"user": userJSON(user),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": userJSON(updated),
	})
}

// APIUserDeactivate handles PATCH /api/users/:id/deactivate — deactivates a user.
func (h *Handler) APIUserDeactivate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	// Prevent self-deactivation
	currentUserID, _, _ := middleware.GetUserFromContext(c)
	if id == currentUserID {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Нельзя деактивировать собственную учётную запись",
		})
	}

	if err := h.UserStore.Deactivate(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка деактивации",
		})
	}

	h.logAudit(c, "update", "user", &id, "deactivated")

	user, err := h.UserStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка загрузки пользователя",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": userJSON(user),
	})
}

// APIUserActivate handles PATCH /api/users/:id/activate — activates a user.
func (h *Handler) APIUserActivate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	user, err := h.UserStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Пользователь не найден",
		})
	}

	user.IsActive = true
	if err := h.UserStore.Update(user); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка активации",
		})
	}

	h.logAudit(c, "update", "user", &id, "activated")

	return c.JSON(http.StatusOK, map[string]interface{}{
		"user": userJSON(user),
	})
}
