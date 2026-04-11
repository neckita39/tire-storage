package handler

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"tire-storage/internal/middleware"
	"tire-storage/internal/model"
	"tire-storage/internal/storage"

	"github.com/labstack/echo/v4"
)

// carPlateRE validates Russian car plate format: А123БВ39
var carPlateRE = regexp.MustCompile(`^[АВЕКМНОРСТУХавекмнорстух]\d{3}[АВЕКМНОРСТУХавекмнорстух]{2}\d{2,3}$`)

// orderJSON converts an Order to a JSON-friendly map.
// Dates are formatted as "YYYY-MM-DD" strings (or null).
// Timestamps are formatted as RFC3339 strings.
// Price stays as int (kopecks) or null.
func orderJSON(o *model.Order) map[string]interface{} {
	var receivedDate interface{}
	if !o.ReceivedDate.IsZero() {
		receivedDate = o.ReceivedDate.Format("2006-01-02")
	}

	m := map[string]interface{}{
		"id":            o.ID,
		"client_name":   o.ClientName,
		"client_phone":  o.ClientPhone,
		"car_plate":     o.CarPlate,
		"tire_name":     o.TireName,
		"quantity":      o.Quantity,
		"with_rims":     o.WithRims,
		"seasonality":   o.Seasonality,
		"received_date": receivedDate,
		"storage_until": nil,
		"price":         nil,
		"status":        o.Status,
		"returned_date": nil,
		"consent_given": o.ConsentGiven,
		"notes":         o.Notes,
		"created_by":    o.CreatedBy,
		"created_at":    o.CreatedAt.Format(time.RFC3339),
		"updated_at":    o.UpdatedAt.Format(time.RFC3339),
	}

	if o.StorageUntil != nil {
		m["storage_until"] = o.StorageUntil.Format("2006-01-02")
	}
	if o.Price != nil {
		m["price"] = *o.Price
	}
	if o.ReturnedDate != nil {
		m["returned_date"] = o.ReturnedDate.Format("2006-01-02")
	}

	return m
}

// APIOrdersList handles GET /api/orders — lists orders with filters and pagination.
func (h *Handler) APIOrdersList(c echo.Context) error {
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
		SortBy:      c.QueryParam("sort_by"),
		SortDir:     c.QueryParam("sort_dir"),
	}

	// Parse order_id filter
	if oidStr := strings.TrimSpace(c.QueryParam("order_id")); oidStr != "" {
		if oid, err := strconv.Atoi(oidStr); err == nil {
			filter.OrderID = &oid
		}
	}

	ordersList, total, err := h.OrderStore.List(filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка загрузки записей",
		})
	}

	// Get stats for header
	_, stored, returned, _ := h.OrderStore.CountByStatus()

	items := make([]map[string]interface{}, 0, len(ordersList))
	for i := range ordersList {
		items = append(items, orderJSON(&ordersList[i]))
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"orders":   items,
		"total":    total,
		"stored":   stored,
		"returned": returned,
	})
}

// APIOrderGet handles GET /api/orders/:id — returns a single order.
func (h *Handler) APIOrderGet(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	order, err := h.OrderStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Запись не найдена",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"order": orderJSON(order),
	})
}

// apiOrderRequest represents the JSON body for creating/updating an order.
type apiOrderRequest struct {
	ClientName   string `json:"client_name"`
	ClientPhone  string `json:"client_phone"`
	CarPlate     string `json:"car_plate"`
	TireName     string `json:"tire_name"`
	Quantity     int    `json:"quantity"`
	WithRims     bool   `json:"with_rims"`
	Seasonality  string `json:"seasonality"`
	ReceivedDate string `json:"received_date"`
	StorageUntil string `json:"storage_until"`
	Price        *int   `json:"price"`
	Notes        string `json:"notes"`
}

// parseAPIOrder validates the JSON order request and returns an Order plus any validation errors.
func (h *Handler) parseAPIOrder(req *apiOrderRequest) (*model.Order, map[string]string) {
	errs := make(map[string]string)

	order := &model.Order{
		ClientName:  strings.TrimSpace(req.ClientName),
		ClientPhone: strings.TrimSpace(req.ClientPhone),
		CarPlate:    strings.TrimSpace(req.CarPlate),
		TireName:    strings.TrimSpace(req.TireName),
		Seasonality: req.Seasonality,
		Notes:       strings.TrimSpace(req.Notes),
		ConsentGiven: true, // Auto-set consent
		WithRims:    req.WithRims,
	}

	// Required fields
	if order.ClientName == "" {
		errs["client_name"] = "ФИО клиента — обязательное поле"
	}
	if order.ClientPhone == "" {
		errs["client_phone"] = "Введите номер в формате +7 (XXX) XXX-XX-XX"
	} else {
		// Phone normalization: strip non-digits, validate RU format, normalize to +7XXXXXXXXXX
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
			errs["client_phone"] = "Введите номер в формате +7 (XXX) XXX-XX-XX"
		}
	}
	if order.CarPlate == "" {
		errs["car_plate"] = "Номер авто в формате А123БВ39 (русские буквы)"
	} else if !carPlateRE.MatchString(order.CarPlate) {
		errs["car_plate"] = "Номер авто в формате А123БВ39 (русские буквы)"
	}
	if order.TireName == "" {
		errs["tire_name"] = "Название шин — обязательное поле"
	}

	// Quantity
	if req.Quantity < 1 {
		errs["quantity"] = "Количество должно быть больше 0"
	} else {
		order.Quantity = req.Quantity
	}

	// Received date — optional, defaults to today
	if req.ReceivedDate == "" {
		order.ReceivedDate = time.Now().Truncate(24 * time.Hour)
	} else {
		rd, err := time.Parse("2006-01-02", req.ReceivedDate)
		if err != nil {
			errs["received_date"] = "Неверный формат даты"
		} else {
			order.ReceivedDate = rd
		}
	}

	// Storage until (optional)
	if req.StorageUntil != "" {
		su, err := time.Parse("2006-01-02", req.StorageUntil)
		if err != nil {
			errs["storage_until"] = "Неверный формат даты"
		} else {
			order.StorageUntil = &su
		}
	}

	// Price (optional, in kopecks from the API)
	if req.Price != nil {
		if *req.Price < 0 {
			errs["price"] = "Неверная сумма"
		} else {
			kopecks := *req.Price
			order.Price = &kopecks
		}
	}

	return order, errs
}

// APIOrderCreate handles POST /api/orders — creates a new order.
func (h *Handler) APIOrderCreate(c echo.Context) error {
	userID, _, _ := middleware.GetUserFromContext(c)

	var req apiOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат запроса",
		})
	}

	order, errs := h.parseAPIOrder(&req)
	order.CreatedBy = userID
	order.Status = "stored"

	if len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "Validation failed",
			"fields": errs,
		})
	}

	if err := h.OrderStore.Create(order); err != nil {
		c.Logger().Errorf("OrderCreate: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка сохранения",
		})
	}

	h.logAudit(c, "create", "order", &order.ID, "")

	// Re-fetch to get created_at/updated_at populated by the DB
	created, err := h.OrderStore.GetByID(order.ID)
	if err != nil {
		// Order was created but we can't re-fetch — return what we have
		return c.JSON(http.StatusCreated, map[string]interface{}{
			"order": orderJSON(order),
		})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"order": orderJSON(created),
	})
}

// APIOrderUpdate handles PUT /api/orders/:id — updates an existing order.
func (h *Handler) APIOrderUpdate(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	existing, err := h.OrderStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Запись не найдена",
		})
	}

	var req apiOrderRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный формат запроса",
		})
	}

	order, errs := h.parseAPIOrder(&req)
	order.ID = id
	order.Status = existing.Status
	order.ReturnedDate = existing.ReturnedDate
	order.CreatedBy = existing.CreatedBy

	if len(errs) > 0 {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error":  "Validation failed",
			"fields": errs,
		})
	}

	if err := h.OrderStore.Update(order); err != nil {
		c.Logger().Errorf("OrderUpdate: %v", err)
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка сохранения",
		})
	}

	h.logAudit(c, "update", "order", &id, "")

	updated, err := h.OrderStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"order": orderJSON(order),
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"order": orderJSON(updated),
	})
}

// APIOrderUpdateStatus handles PATCH /api/orders/:id/status — marks order as returned.
func (h *Handler) APIOrderUpdateStatus(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	// Verify order exists
	if _, err := h.OrderStore.GetByID(id); err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Запись не найдена",
		})
	}

	now := time.Now()
	if err := h.OrderStore.UpdateStatus(id, "returned", &now); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка обновления статуса",
		})
	}

	h.logAudit(c, "update", "order", &id, "status changed to returned")

	order, err := h.OrderStore.GetByID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка загрузки записи",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"order": orderJSON(order),
	})
}

// APIOrderDelete handles DELETE /api/orders/:id — deletes an order.
func (h *Handler) APIOrderDelete(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"error": "Неверный ID",
		})
	}

	// Verify order exists
	if _, err := h.OrderStore.GetByID(id); err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{
			"error": "Запись не найдена",
		})
	}

	if err := h.OrderStore.Delete(id); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка удаления",
		})
	}

	h.logAudit(c, "delete", "order", &id, "")

	return c.NoContent(http.StatusNoContent)
}
