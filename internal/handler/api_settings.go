package handler

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

// apiSettingsRequest is the JSON body for PUT /api/settings.
type apiSettingsRequest struct {
	CompanyName    string `json:"company_name"`
	CompanyINN     string `json:"company_inn"`
	CompanyAddress string `json:"company_address"`
	CompanyPhone   string `json:"company_phone"`
	CompanyEmail   string `json:"company_email"`
}

// APISettingsGet handles GET /api/settings — returns all settings.
func (h *Handler) APISettingsGet(c echo.Context) error {
	settings, err := h.SettingsStore.GetAll()
	if err != nil {
		settings = make(map[string]string)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"settings": map[string]interface{}{
			"company_name":    settings["company_name"],
			"company_inn":     settings["company_inn"],
			"company_address": settings["company_address"],
			"company_phone":   settings["company_phone"],
			"company_email":   settings["company_email"],
		},
	})
}

// APISettingsSave handles PUT /api/settings — validates and saves all settings.
func (h *Handler) APISettingsSave(c echo.Context) error {
	var req apiSettingsRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат запроса",
		})
	}

	fields := map[string]string{
		"company_name":    strings.TrimSpace(req.CompanyName),
		"company_inn":     strings.TrimSpace(req.CompanyINN),
		"company_address": strings.TrimSpace(req.CompanyAddress),
		"company_phone":   strings.TrimSpace(req.CompanyPhone),
		"company_email":   strings.TrimSpace(req.CompanyEmail),
	}

	errs := make(map[string]string)
	if fields["company_name"] == "" {
		errs["company_name"] = "Обязательное поле"
	}
	if fields["company_inn"] == "" {
		errs["company_inn"] = "Обязательное поле"
	}
	if fields["company_address"] == "" {
		errs["company_address"] = "Обязательное поле"
	}

	if len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "Validation failed",
			"fields": errs,
		})
	}

	for key, value := range fields {
		if err := h.SettingsStore.Set(key, value); err != nil {
			c.Logger().Errorf("SettingsSave key=%s: %v", key, err)
			return c.JSON(http.StatusInternalServerError, map[string]interface{}{
				"error": "Ошибка сохранения",
			})
		}
	}

	h.logAudit(c, "update", "settings", nil, "")

	return c.JSON(http.StatusOK, map[string]interface{}{
		"settings": map[string]interface{}{
			"company_name":    fields["company_name"],
			"company_inn":     fields["company_inn"],
			"company_address": fields["company_address"],
			"company_phone":   fields["company_phone"],
			"company_email":   fields["company_email"],
		},
	})
}
