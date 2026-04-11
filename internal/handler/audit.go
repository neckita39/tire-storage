package handler

import (
	"net/http"
	"strconv"
	"time"

	"tire-storage/internal/middleware"
	"tire-storage/internal/storage"
	"tire-storage/templates"

	"github.com/labstack/echo/v4"
)

// AuditLog handles GET /audit-log — renders audit log with filters and pagination.
func (h *Handler) AuditLog(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	dateFromStr := c.QueryParam("date_from")
	dateToStr := c.QueryParam("date_to")
	userIDStr := c.QueryParam("user_id")
	action := c.QueryParam("action")

	filter := storage.AuditFilter{
		Action:   action,
		Page:     page,
		PageSize: 20,
	}

	if dateFromStr != "" {
		if t, err := time.Parse("2006-01-02", dateFromStr); err == nil {
			filter.DateFrom = t
		}
	}
	if dateToStr != "" {
		if t, err := time.Parse("2006-01-02", dateToStr); err == nil {
			// Set to end of day
			filter.DateTo = t.Add(23*time.Hour + 59*time.Minute + 59*time.Second)
		}
	}
	if userIDStr != "" {
		if uid, err := strconv.Atoi(userIDStr); err == nil {
			filter.UserID = &uid
		}
	}

	entries, total, err := h.AuditStore.List(filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Ошибка загрузки журнала")
	}

	// Get all users for the filter dropdown
	usersList, _ := h.UserStore.List()

	_, username, role := middleware.GetUserFromContext(c)

	data := templates.AuditPageData{
		Entries:   entries,
		Total:     total,
		Page:      page,
		PageSize:  20,
		DateFrom:  dateFromStr,
		DateTo:    dateToStr,
		UserID:    userIDStr,
		Action:    action,
		Users:     usersList,
		Username:  username,
		Role:      role,
		CSRFToken: csrfToken(c),
	}

	return templates.Audit(data).Render(c.Request().Context(), c.Response())
}
