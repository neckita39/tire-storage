package handler

import (
	"tire-storage/templates"

	"github.com/labstack/echo/v4"
)

// PrivacyPolicy handles GET /privacy-policy — renders privacy policy page (public, no auth).
func (h *Handler) PrivacyPolicy(c echo.Context) error {
	settings, _ := h.SettingsStore.GetAll()
	if settings == nil {
		settings = make(map[string]string)
	}

	return templates.PrivacyPolicy(
		settings["company_name"],
		settings["company_inn"],
		settings["company_address"],
		settings["company_phone"],
		settings["company_email"],
	).Render(c.Request().Context(), c.Response())
}
