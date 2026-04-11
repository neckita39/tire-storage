package middleware

import (
	"log"
	"strconv"
	"strings"

	"tire-storage/internal/model"
	"tire-storage/internal/storage"

	"github.com/labstack/echo/v4"
)

// routeAction maps a request to an audit action and entity type based on
// the HTTP method and URL path pattern.
type routeAction struct {
	action     string
	entityType string
}

// AuditMiddleware logs user actions to the audit store based on route and method.
// It captures user_id from the session context, IP from c.RealIP(), and
// entity_id from URL parameters when available.
func AuditMiddleware(auditStore *storage.AuditStore) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			// Execute the handler first
			err := next(c)

			// Determine what action to log based on the route
			ra := resolveAction(c)
			if ra == nil {
				return err
			}

			// Build audit entry
			entry := &model.AuditEntry{
				Action:     ra.action,
				EntityType: ra.entityType,
				IPAddress:  c.RealIP(),
			}

			// User ID from context (set by RequireAuth middleware)
			if uid, ok := c.Get("user_id").(int); ok && uid > 0 {
				entry.UserID = &uid
			}

			// Entity ID from URL parameters
			if idStr := c.Param("id"); idStr != "" {
				if id, parseErr := strconv.Atoi(idStr); parseErr == nil {
					entry.EntityID = &id
				}
			}

			// Special handling for login: check response status to determine success/failure
			if ra.entityType == "session" && ra.action == "login" {
				status := c.Response().Status
				if status != 200 && status != 302 {
					entry.Action = "login_failed"
				}
			}

			// Log asynchronously to avoid blocking the response
			go func() {
				if logErr := auditStore.Log(entry); logErr != nil {
					log.Printf("audit: failed to log action %s on %s: %v", entry.Action, entry.EntityType, logErr)
				}
			}()

			return err
		}
	}
}

// resolveAction determines the audit action and entity type based on the
// request method and path. Returns nil if the route should not be audited.
func resolveAction(c echo.Context) *routeAction {
	method := c.Request().Method
	path := c.Path() // Echo route pattern (e.g., /orders/:id)

	// Normalize path: remove trailing slash
	path = strings.TrimRight(path, "/")

	switch {
	// Login
	case method == "POST" && path == "/login":
		return &routeAction{action: "login", entityType: "session"}

	// Orders
	case method == "POST" && path == "/orders":
		return &routeAction{action: "create", entityType: "order"}
	case method == "POST" && (path == "/orders/:id" || path == "/orders/:id/edit"):
		return &routeAction{action: "update", entityType: "order"}
	case method == "GET" && path == "/orders/:id/print":
		return &routeAction{action: "print", entityType: "order"}
	case method == "POST" && path == "/orders/:id/delete":
		return &routeAction{action: "delete", entityType: "order"}

	// Users
	case method == "POST" && path == "/users":
		return &routeAction{action: "create", entityType: "user"}
	case method == "POST" && (path == "/users/:id" || path == "/users/:id/edit"):
		return &routeAction{action: "update", entityType: "user"}
	case method == "POST" && path == "/users/:id/delete":
		return &routeAction{action: "delete", entityType: "user"}

	// Settings
	case method == "POST" && path == "/settings":
		return &routeAction{action: "update", entityType: "settings"}

	default:
		return nil
	}
}
