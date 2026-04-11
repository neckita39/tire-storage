package model

import "time"

// AuditEntry represents a record in the audit log.
type AuditEntry struct {
	ID         int
	UserID     *int
	Username   string // joined from users table for display
	Action     string // "create", "update", "delete", "view", "print", "login", "login_failed"
	EntityType string // "order", "user", "session"
	EntityID   *int
	Details    string // JSON
	IPAddress  string
	CreatedAt  time.Time
}

// ActionDisplay returns the Russian text for the action.
func (a *AuditEntry) ActionDisplay() string {
	switch a.Action {
	case "create":
		return "Создание"
	case "update":
		return "Изменение"
	case "delete":
		return "Удаление"
	case "view":
		return "Просмотр"
	case "print":
		return "Печать"
	case "login":
		return "Вход"
	case "login_failed":
		return "Неудачный вход"
	default:
		return a.Action
	}
}
