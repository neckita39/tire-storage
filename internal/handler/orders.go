package handler

import (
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
	return orders.Form(data).Render(c.Request().Context(), c.Response())
}

// OrderCreate handles POST /orders — validates and creates a new order.
func (h *Handler) OrderCreate(c echo.Context) error {
	userID, username, role := middleware.GetUserFromContext(c)

	order, errors := h.parseOrderForm(c)
	order.CreatedBy = userID
	order.Status = "stored"

	if len(errors) > 0 {
		data := orders.OrderFormData{
			Order:     order,
			IsEdit:    false,
			Errors:    errors,
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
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
		return orders.Form(data).Render(c.Request().Context(), c.Response())
	}

	action := c.FormValue("action")
	if action == "save_and_print" {
		return c.Redirect(http.StatusFound, fmt.Sprintf("/orders/%d/print", order.ID))
	}

	h.setFlash(c, "Запись успешно создана")
	return c.Redirect(http.StatusFound, "/orders")
}

// OrderEdit handles GET /orders/:id/edit — renders order edit form.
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
	return orders.Form(data).Render(c.Request().Context(), c.Response())
}

// OrderUpdate handles POST /orders/:id — validates and updates an order.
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

	order, errors := h.parseOrderForm(c)
	order.ID = id
	order.Status = existing.Status
	order.ReturnedDate = existing.ReturnedDate
	order.CreatedBy = existing.CreatedBy

	if len(errors) > 0 {
		data := orders.OrderFormData{
			Order:     order,
			IsEdit:    true,
			Errors:    errors,
			CSRFToken: csrfToken(c),
			Username:  username,
			Role:      role,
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
		return orders.Form(data).Render(c.Request().Context(), c.Response())
	}

	action := c.FormValue("action")
	if action == "save_and_print" {
		return c.Redirect(http.StatusFound, fmt.Sprintf("/orders/%d/print", order.ID))
	}

	h.setFlash(c, fmt.Sprintf("Запись №%d обновлена", order.ID))
	return c.Redirect(http.StatusFound, "/orders")
}

// OrderUpdateStatus handles POST /orders/:id/status — marks order as returned.
func (h *Handler) OrderUpdateStatus(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Неверный ID")
	}

	now := time.Now()
	if err := h.OrderStore.UpdateStatus(id, "returned", &now); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка обновления статуса")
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
