package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"tire-storage/internal/middleware"
	"tire-storage/internal/model"
	"tire-storage/internal/storage"
	"tire-storage/templates/orders"

	"github.com/labstack/echo/v4"
)

// isHTMX returns true if the request was made by HTMX.
func isHTMX(c echo.Context) bool {
	return c.Request().Header.Get("HX-Request") == "true"
}

// hxTrigger sets the HX-Trigger response header with the given events as JSON.
func hxTrigger(c echo.Context, events map[string]interface{}) {
	b, _ := json.Marshal(events)
	c.Response().Header().Set("HX-Trigger", string(b))
}

// OrdersList handles GET /orders — lists orders with filters, search, and pagination.
// For HTMX requests, returns only the rows partial.
func (h *Handler) OrdersList(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize != 20 && pageSize != 50 && pageSize != 100 {
		pageSize = 20
	}

	filter := storage.OrderFilter{
		Search:      strings.TrimSpace(c.QueryParam("search")),
		Status:      c.QueryParam("status"),
		Seasonality: c.QueryParam("seasonality"),
		ClientName:  strings.TrimSpace(c.QueryParam("client_name")),
		ClientPhone: strings.TrimSpace(c.QueryParam("client_phone")),
		CarPlate:    strings.TrimSpace(c.QueryParam("car_plate")),
		Page:        page,
		PageSize:    pageSize,
	}

	// Parse order_id filter
	if oidStr := strings.TrimSpace(c.QueryParam("order_id")); oidStr != "" {
		if oid, err := strconv.Atoi(oidStr); err == nil {
			filter.OrderID = &oid
		}
	}

	ordersList, total, err := h.OrderStore.List(filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка загрузки записей")
	}

	// Get stats for header
	totalAll, stored, returned, _ := h.OrderStore.CountByStatus()

	// HTMX partial response
	if c.Request().Header.Get("HX-Request") == "true" {
		return orders.Rows(ordersList, total, page, pageSize, filter.Search, filter.Status, filter.Seasonality,
			filter.ClientName, filter.ClientPhone, filter.CarPlate, intPtrToStr(filter.OrderID), csrfToken(c)).
			Render(c.Request().Context(), c.Response())
	}

	_, username, role := middleware.GetUserFromContext(c)
	flash := h.getFlash(c)

	return orders.List(ordersList, total, page, pageSize, filter.Search, filter.Status, filter.Seasonality,
		username, role, csrfToken(c), flash, totalAll, stored, returned,
		filter.ClientName, filter.ClientPhone, filter.CarPlate, intPtrToStr(filter.OrderID)).
		Render(c.Request().Context(), c.Response())
}

func intPtrToStr(p *int) string {
	if p == nil {
		return ""
	}
	return fmt.Sprintf("%d", *p)
}

// OrderNew handles GET /orders/new — renders empty order form.
// For HTMX requests, returns just the form partial (for slide-over panel).
func (h *Handler) OrderNew(c echo.Context) error {
	_, username, role := middleware.GetUserFromContext(c)
	data := orders.OrderFormData{
		Order:     nil,
		IsEdit:    false,
		Errors:    make(map[string]string),
		CSRFToken: csrfToken(c),
		Username:  username,
		Role:      role,
	}
	if isHTMX(c) {
		return orders.FormPartial(data).Render(c.Request().Context(), c.Response())
	}
	return orders.Form(data).Render(c.Request().Context(), c.Response())
}

// OrderCreate handles POST /orders — validates and creates a new order.
// For HTMX requests: on validation error returns FormPartial; on success returns 204 + HX-Trigger headers.
func (h *Handler) OrderCreate(c echo.Context) error {
	userID, username, role := middleware.GetUserFromContext(c)

	order, errs := h.parseOrderForm(c)
	order.CreatedBy = userID
	order.Status = "stored"

	if len(errs) > 0 {
		data := orders.OrderFormData{
			Order:     order,
			IsEdit:    false,
			Errors:    errs,
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		if isHTMX(c) {
			return orders.FormPartial(data).Render(c.Request().Context(), c.Response())
		}
		return orders.Form(data).Render(c.Request().Context(), c.Response())
	}

	if err := h.OrderStore.Create(order); err != nil {
		data := orders.OrderFormData{
			Order:  order,
			IsEdit: false,
			Errors: map[string]string{"general": "Ошибка сохранения: " + err.Error()},
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		if isHTMX(c) {
			return orders.FormPartial(data).Render(c.Request().Context(), c.Response())
		}
		return orders.Form(data).Render(c.Request().Context(), c.Response())
	}

	action := c.FormValue("action")
	if action == "save_and_print" {
		if isHTMX(c) {
			c.Response().Header().Set("HX-Redirect", fmt.Sprintf("/orders/%d/print", order.ID))
			return c.NoContent(http.StatusNoContent)
		}
		return c.Redirect(http.StatusFound, fmt.Sprintf("/orders/%d/print", order.ID))
	}

	if isHTMX(c) {
		hxTrigger(c, map[string]interface{}{
			"closePanel":   true,
			"refreshTable": true,
			"showToast":    map[string]string{"message": fmt.Sprintf("Запись №%d создана", order.ID)},
		})
		return c.NoContent(http.StatusNoContent)
	}

	h.setFlash(c, "Запись успешно создана")
	return c.Redirect(http.StatusFound, "/orders")
}

// OrderEdit handles GET /orders/:id/edit — renders order edit form.
// For HTMX requests, returns just the form partial (for slide-over panel).
func (h *Handler) OrderEdit(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	order, err := h.OrderStore.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Запись не найдена")
	}

	_, username, role := middleware.GetUserFromContext(c)
	flash := h.getFlash(c)

	data := orders.OrderFormData{
		Order:     order,
		IsEdit:    true,
		Errors:    make(map[string]string),
		CSRFToken: csrfToken(c),
		Username:  username,
		Role:      role,
		Flash:     flash,
	}
	if isHTMX(c) {
		return orders.FormPartial(data).Render(c.Request().Context(), c.Response())
	}
	return orders.Form(data).Render(c.Request().Context(), c.Response())
}

// OrderUpdate handles POST /orders/:id — validates and updates an order.
// For HTMX requests: on validation error returns FormPartial; on success returns 204 + HX-Trigger headers.
func (h *Handler) OrderUpdate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	existing, err := h.OrderStore.GetByID(id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Запись не найдена")
	}

	_, username, role := middleware.GetUserFromContext(c)

	order, errs := h.parseOrderForm(c)
	order.ID = id
	order.Status = existing.Status
	order.ReturnedDate = existing.ReturnedDate
	order.CreatedBy = existing.CreatedBy

	if len(errs) > 0 {
		data := orders.OrderFormData{
			Order:     order,
			IsEdit:    true,
			Errors:    errs,
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		if isHTMX(c) {
			return orders.FormPartial(data).Render(c.Request().Context(), c.Response())
		}
		return orders.Form(data).Render(c.Request().Context(), c.Response())
	}

	if err := h.OrderStore.Update(order); err != nil {
		data := orders.OrderFormData{
			Order:  order,
			IsEdit: true,
			Errors: map[string]string{"general": "Ошибка сохранения: " + err.Error()},
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
		}
		if isHTMX(c) {
			return orders.FormPartial(data).Render(c.Request().Context(), c.Response())
		}
		return orders.Form(data).Render(c.Request().Context(), c.Response())
	}

	action := c.FormValue("action")
	if action == "save_and_print" {
		if isHTMX(c) {
			c.Response().Header().Set("HX-Redirect", fmt.Sprintf("/orders/%d/print", order.ID))
			return c.NoContent(http.StatusNoContent)
		}
		return c.Redirect(http.StatusFound, fmt.Sprintf("/orders/%d/print", order.ID))
	}

	if isHTMX(c) {
		hxTrigger(c, map[string]interface{}{
			"closePanel":   true,
			"refreshTable": true,
			"showToast":    map[string]string{"message": fmt.Sprintf("Запись №%d обновлена", order.ID)},
		})
		return c.NoContent(http.StatusNoContent)
	}

	h.setFlash(c, fmt.Sprintf("Запись №%d обновлена", order.ID))
	return c.Redirect(http.StatusFound, "/orders")
}

// OrderUpdateStatus handles POST /orders/:id/status — marks order as returned.
// For HTMX requests from the table: returns the updated row HTML.
// For HTMX requests from the slide-over panel: returns 204 + HX-Trigger headers.
func (h *Handler) OrderUpdateStatus(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	now := time.Now()
	if err := h.OrderStore.UpdateStatus(id, "returned", &now); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка обновления статуса")
	}

	if isHTMX(c) {
		// Check if request came from the table row (hx-target="closest tr") or the panel
		hxTarget := c.Request().Header.Get("HX-Target")
		if hxTarget == "slide-panel-content" {
			// Request from the slide-over panel form
			hxTrigger(c, map[string]interface{}{
				"closePanel":   true,
				"refreshTable": true,
				"showToast":    map[string]string{"message": fmt.Sprintf("Запись №%d отмечена как выданная", id)},
			})
			return c.NoContent(http.StatusNoContent)
		}
		// Request from inline table button — return updated row
		order, err := h.OrderStore.GetByID(id)
		if err != nil {
			return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка загрузки записи")
		}
		hxTrigger(c, map[string]interface{}{
			"showToast": map[string]string{"message": fmt.Sprintf("Запись №%d отмечена как выданная", id)},
		})
		return orders.OrderRow(*order, csrfToken(c)).Render(c.Request().Context(), c.Response())
	}

	h.setFlash(c, fmt.Sprintf("Запись №%d отмечена как выданная", id))
	return c.Redirect(http.StatusFound, "/orders")
}

func (h *Handler) OrderDelete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	if err := h.OrderStore.Delete(id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка удаления")
	}

	h.logAudit(c, "delete", "order", &id, "")

	if isHTMX(c) {
		hxTrigger(c, map[string]interface{}{
			"showToast": map[string]string{"message": fmt.Sprintf("Запись №%d удалена", id)},
		})
		// Return 200 with empty body — row will be removed by hx-swap="delete"
		return c.String(http.StatusOK, "")
	}

	h.setFlash(c, fmt.Sprintf("Запись №%d удалена", id))
	return c.Redirect(http.StatusFound, "/orders")
}

// parseOrderForm extracts and validates order data from the form.
func (h *Handler) parseOrderForm(c echo.Context) (*model.Order, map[string]string) {
	errors := make(map[string]string)

	order := &model.Order{
		ClientName:    strings.TrimSpace(c.FormValue("client_name")),
		ClientPhone:   strings.TrimSpace(c.FormValue("client_phone")),
		ClientAddress: strings.TrimSpace(c.FormValue("client_address")),
		CarPlate:      strings.TrimSpace(c.FormValue("car_plate")),
		TireName:      strings.TrimSpace(c.FormValue("tire_name")),
		TireCondition: strings.TrimSpace(c.FormValue("tire_condition")),
		Seasonality:   c.FormValue("seasonality"),
		Notes:         strings.TrimSpace(c.FormValue("notes")),
		ConsentGiven:  true, // Auto-set consent
		WithRims:      c.FormValue("with_rims") == "true",
	}

	// Required fields
	if order.ClientName == "" {
		errors["client_name"] = "Обязательное поле"
	}
	if order.ClientPhone == "" {
		errors["client_phone"] = "Обязательное поле"
	} else {
		digits := strings.Map(func(r rune) rune {
			if r >= '0' && r <= '9' {
				return r
			}
			return -1
		}, order.ClientPhone)
		if len(digits) == 11 && (digits[0] == '7' || digits[0] == '8') {
			order.ClientPhone = "+7" + digits[1:]
		} else if len(digits) == 10 {
			order.ClientPhone = "+7" + digits
		} else {
			errors["client_phone"] = "Введите номер в формате +7 (XXX) XXX-XX-XX"
		}
	}
	if order.CarPlate == "" {
		errors["car_plate"] = "Обязательное поле"
	}
	if order.TireName == "" {
		errors["tire_name"] = "Обязательное поле"
	}

	// Quantity
	qtyStr := c.FormValue("quantity")
	if qtyStr == "" {
		errors["quantity"] = "Обязательное поле"
	} else {
		qty, err := strconv.Atoi(qtyStr)
		if err != nil || qty < 1 {
			errors["quantity"] = "Должно быть положительным числом"
		} else {
			order.Quantity = qty
		}
	}

	// Received date
	rdStr := c.FormValue("received_date")
	if rdStr == "" {
		errors["received_date"] = "Обязательное поле"
	} else {
		rd, err := time.Parse("2006-01-02", rdStr)
		if err != nil {
			errors["received_date"] = "Неверный формат даты"
		} else {
			order.ReceivedDate = rd
		}
	}

	// Storage until (optional)
	suStr := c.FormValue("storage_until")
	if suStr != "" {
		su, err := time.Parse("2006-01-02", suStr)
		if err != nil {
			errors["storage_until"] = "Неверный формат даты"
		} else {
			order.StorageUntil = &su
		}
	}

	// Price (optional, in rubles — store as kopecks)
	priceStr := c.FormValue("price")
	if priceStr != "" {
		priceRub, err := strconv.Atoi(priceStr)
		if err != nil || priceRub < 0 {
			errors["price"] = "Неверная сумма"
		} else {
			kopecks := priceRub * 100
			order.Price = &kopecks
		}
	}

	return order, errors
}
