package handler

import (
	"net/http"
	"strings"

	"tire-storage/internal/middleware"
	"tire-storage/templates"

	"github.com/labstack/echo/v4"
)

// SettingsPage handles GET /settings — renders settings form.
func (h *Handler) SettingsPage(c echo.Context) error {
	settings, err := h.SettingsStore.GetAll()
	if err != nil {
		settings = make(map[string]string)
	}

	_, username, role := middleware.GetUserFromContext(c)
	flash := h.getFlash(c)

	return templates.Settings(settings, make(map[string]string), username, role, csrfToken(c), flash).
		Render(c.Request().Context(), c.Response())
}

// SettingsSave handles POST /settings — validates and saves settings.
func (h *Handler) SettingsSave(c echo.Context) error {
	_, username, role := middleware.GetUserFromContext(c)

	fields := map[string]string{
		"company_name":    strings.TrimSpace(c.FormValue("company_name")),
		"company_inn":     strings.TrimSpace(c.FormValue("company_inn")),
		"company_address": strings.TrimSpace(c.FormValue("company_address")),
		"company_phone":   strings.TrimSpace(c.FormValue("company_phone")),
		"company_email":   strings.TrimSpace(c.FormValue("company_email")),
	}

	errors := make(map[string]string)
	if fields["company_name"] == "" {
		errors["company_name"] = "Обязательное поле"
	}
	if fields["company_inn"] == "" {
		errors["company_inn"] = "Обязательное поле"
	}
	if fields["company_address"] == "" {
		errors["company_address"] = "Обязательное поле"
	}

	if len(errors) > 0 {
		return templates.Settings(fields, errors, username, role, csrfToken(c), "").
			Render(c.Request().Context(), c.Response())
	}

	for key, value := range fields {
		if err := h.SettingsStore.Set(key, value); err != nil {
			return templates.Settings(fields, map[string]string{"general": "Ошибка сохранения: " + err.Error()}, username, role, csrfToken(c), "").
				Render(c.Request().Context(), c.Response())
		}
	}

	h.setFlash(c, "Настройки сохранены")
	return c.Redirect(http.StatusFound, "/settings")
}
