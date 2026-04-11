package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"tire-storage/internal/middleware"
	"tire-storage/internal/model"
	"tire-storage/templates/users"

	"github.com/labstack/echo/v4"
)

// UsersList handles GET /users — lists all users.
func (h *Handler) UsersList(c echo.Context) error {
	usersList, err := h.UserStore.List()
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка загрузки пользователей")
	}

	userID, username, role := middleware.GetUserFromContext(c)
	flash := h.getFlash(c)

	return users.List(usersList, userID, username, role, csrfToken(c), flash).
		Render(c.Request().Context(), c.Response())
}

// UserNew handles GET /users/new — renders empty user form.
func (h *Handler) UserNew(c echo.Context) error {
	_, username, role := middleware.GetUserFromContext(c)
	data := users.UserFormData{
		User:      nil,
		IsEdit:    false,
		Errors:    make(map[string]string),
		CSRFToken: csrfToken(c),
		Username:  username,
		Role:      role,
	}
	return users.Form(data).Render(c.Request().Context(), c.Response())
}

// UserCreate handles POST /users — validates and creates a new user.
func (h *Handler) UserCreate(c echo.Context) error {
	_, username, role := middleware.GetUserFromContext(c)

	newUsername := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")
	passwordConfirm := c.FormValue("password_confirm")
	userRole := c.FormValue("role")

	errors := make(map[string]string)

	if newUsername == "" {
		errors["username"] = "Обязательное поле"
	}
	if password == "" {
		errors["password"] = "Обязательное поле"
	} else if len(password) < 8 {
		errors["password"] = "Минимум 8 символов"
	}
	if passwordConfirm == "" {
		errors["password_confirm"] = "Обязательное поле"
	} else if password != passwordConfirm {
		errors["password_confirm"] = "Пароли не совпадают"
	}
	if userRole != "admin" && userRole != "super_admin" {
		userRole = "admin"
	}

	user := &model.User{
		Username: newUsername,
		Role:     userRole,
		IsActive: true,
	}

	if len(errors) > 0 {
		data := users.UserFormData{
			User:      user,
			IsEdit:    false,
			Errors:    errors,
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		return users.Form(data).Render(c.Request().Context(), c.Response())
	}

	if err := h.UserStore.Create(user, password); err != nil {
		errMsg := "Ошибка создания пользователя"
		if strings.Contains(err.Error(), "UNIQUE") {
			errMsg = "Пользователь с таким логином уже существует"
		}
		data := users.UserFormData{
			User:      user,
			IsEdit:    false,
			Errors:    map[string]string{"general": errMsg},
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		return users.Form(data).Render(c.Request().Context(), c.Response())
	}

	h.setFlash(c, fmt.Sprintf("Пользователь %s создан", user.Username))
	return c.Redirect(http.StatusFound, "/users")
}

// UserEdit handles GET /users/:id/edit — renders user edit form.
func (h *Handler) UserEdit(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	user, err := h.UserStore.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Пользователь не найден")
	}

	_, username, role := middleware.GetUserFromContext(c)
	data := users.UserFormData{
		User:      user,
		IsEdit:    true,
		Errors:    make(map[string]string),
		CSRFToken: csrfToken(c),
		Username:  username,
		Role:      role,
	}
	return users.Form(data).Render(c.Request().Context(), c.Response())
}

// UserUpdate handles POST /users/:id — validates and updates a user.
func (h *Handler) UserUpdate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	user, err := h.UserStore.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Пользователь не найден")
	}

	_, username, role := middleware.GetUserFromContext(c)

	newUsername := strings.TrimSpace(c.FormValue("username"))
	password := c.FormValue("password")
	passwordConfirm := c.FormValue("password_confirm")
	userRole := c.FormValue("role")

	errors := make(map[string]string)

	if newUsername == "" {
		errors["username"] = "Обязательное поле"
	}
	if password != "" {
		if len(password) < 8 {
			errors["password"] = "Минимум 8 символов"
		}
		if password != passwordConfirm {
			errors["password_confirm"] = "Пароли не совпадают"
		}
	}
	if userRole != "admin" && userRole != "super_admin" {
		userRole = "admin"
	}

	user.Username = newUsername
	user.Role = userRole

	if len(errors) > 0 {
		data := users.UserFormData{
			User:      user,
			IsEdit:    true,
			Errors:    errors,
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		return users.Form(data).Render(c.Request().Context(), c.Response())
	}

	if err := h.UserStore.Update(user); err != nil {
		errMsg := "Ошибка обновления"
		if strings.Contains(err.Error(), "UNIQUE") {
			errMsg = "Пользователь с таким логином уже существует"
		}
		data := users.UserFormData{
			User:      user,
			IsEdit:    true,
			Errors:    map[string]string{"general": errMsg},
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		return users.Form(data).Render(c.Request().Context(), c.Response())
	}

	// Update password if provided
	if password != "" {
		if err := h.UserStore.UpdatePassword(id, password); err != nil {
			data := users.UserFormData{
				User:      user,
				IsEdit:    true,
				Errors:    map[string]string{"general": "Ошибка обновления пароля"},
				CSRFToken: csrfToken(c),
				Username:  username,
				Role:      role,
			}
			return users.Form(data).Render(c.Request().Context(), c.Response())
		}
	}

	h.setFlash(c, fmt.Sprintf("Пользователь %s обновлён", user.Username))
	return c.Redirect(http.StatusFound, "/users")
}

// UserDeactivate handles POST /users/:id/deactivate.
func (h *Handler) UserDeactivate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	// Prevent self-deactivation
	currentUserID, _, _ := middleware.GetUserFromContext(c)
	if id == currentUserID {
		return echo.NewHTTPError(http.StatusBadRequest, "Нельзя деактивировать собственную учётную запись")
	}

	if err := h.UserStore.Deactivate(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка деактивации")
	}

	h.setFlash(c, "Пользователь деактивирован")
	return c.Redirect(http.StatusFound, "/users")
}

// UserActivate handles POST /users/:id/activate.
func (h *Handler) UserActivate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	user, err := h.UserStore.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Пользователь не найден")
	}

	user.IsActive = true
	if err := h.UserStore.Update(user); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка активации")
	}

	h.setFlash(c, "Пользователь активирован")
	return c.Redirect(http.StatusFound, "/users")
}
