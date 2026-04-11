package handler

import (
	"net/http"
	"strconv"
	"time"

	"tire-storage/internal/storage"

	"github.com/labstack/echo/v4"
)

// APIAuditList handles GET /api/audit-log — returns audit log entries with filters and pagination.
func (h *Handler) APIAuditList(c echo.Context) error {
	page, _ := strconv.Atoi(c.QueryParam("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(c.QueryParam("page_size"))
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	dateFromStr := c.QueryParam("date_from")
	dateToStr := c.QueryParam("date_to")
	userIDStr := c.QueryParam("user_id")
	action := c.QueryParam("action")

	filter := storage.AuditFilter{
		Action:   action,
		Page:     page,
		PageSize: pageSize,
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
		return c.JSON(http.StatusInternalServerError, map[string]interface{}{
			"error": "Ошибка загрузки журнала",
		})
	}

	items := make([]map[string]interface{}, 0, len(entries))
	for _, e := range entries {
		item := map[string]interface{}{
			"id":          e.ID,
			"user_id":     e.UserID,
			"username":    e.Username,
			"action":      e.Action,
			"entity_type": e.EntityType,
			"entity_id":   e.EntityID,
			"details":     e.Details,
			"ip_address":  e.IPAddress,
			"created_at":  e.CreatedAt.Format(time.RFC3339),
		}
		items = append(items, item)
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"entries": items,
		"total":   total,
	})
}
