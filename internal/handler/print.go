package handler

import (
	"net/http"
	"strconv"

	"tire-storage/templates/orders"

	"github.com/labstack/echo/v4"
)

// OrderPrint handles GET /orders/:id/print — renders the print page.
func (h *Handler) OrderPrint(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	order, err := h.OrderStore.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Запись не найдена")
	}

	// Get company settings
	settings, _ := h.SettingsStore.GetAll()

	data := orders.PrintData{
		Order:        order,
		CompanyName:  settings["company_name"],
		CompanyINN:   settings["company_inn"],
		CompanyAddr:  settings["company_address"],
		CompanyPhone: settings["company_phone"],
		CompanyEmail: settings["company_email"],
	}

	return orders.Print(data).Render(c.Request().Context(), c.Response())
}
