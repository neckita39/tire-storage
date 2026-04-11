package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"tire-storage/internal/model"
)

// AuditFilter defines filter parameters for listing audit entries.
type AuditFilter struct {
	DateFrom time.Time
	DateTo   time.Time
	UserID   *int
	Action   string
	Page     int
	PageSize int
}

// AuditStore provides insert and query operations for the audit log.
type AuditStore struct {
	db *sql.DB
}

// NewAuditStore creates a new AuditStore.
func NewAuditStore(db *sql.DB) *AuditStore {
	return &AuditStore{db: db}
}

// Log inserts a new audit entry.
func (s *AuditStore) Log(entry *model.AuditEntry) error {
	result, err := s.db.Exec(
		`INSERT INTO audit_log (user_id, action, entity_type, entity_id, details, ip_address)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		entry.UserID, entry.Action, entry.EntityType, entry.EntityID, entry.Details, entry.IPAddress,
	)
	if err != nil {
		return fmt.Errorf("insert audit entry: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}
	entry.ID = int(id)

	return nil
}

// List returns audit entries matching the filter along with the total count.
// Joins with the users table to populate the Username field.
func (s *AuditStore) List(filter AuditFilter) ([]model.AuditEntry, int, error) {
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	offset := (filter.Page - 1) * filter.PageSize

	var where []string
	var args []interface{}

	if !filter.DateFrom.IsZero() {
		where = append(where, "audit_log.created_at >= ?")
		args = append(args, filter.DateFrom)
	}
	if !filter.DateTo.IsZero() {
		where = append(where, "audit_log.created_at <= ?")
		args = append(args, filter.DateTo)
	}
	if filter.UserID != nil {
		where = append(where, "audit_log.user_id = ?")
		args = append(args, *filter.UserID)
	}
	if filter.Action != "" {
		where = append(where, "audit_log.action = ?")
		args = append(args, filter.Action)
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM audit_log %s", whereClause)
	var total int
	if err := s.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count audit entries: %w", err)
	}

	// Fetch rows with join to users for username
	dataQuery := fmt.Sprintf(`
		SELECT audit_log.id, audit_log.user_id, COALESCE(users.username, ''), audit_log.action,
			audit_log.entity_type, audit_log.entity_id, audit_log.details,
			audit_log.ip_address, audit_log.created_at
		FROM audit_log
		LEFT JOIN users ON audit_log.user_id = users.id
		%s
		ORDER BY audit_log.id DESC
		LIMIT ? OFFSET ?`, whereClause)

	queryArgs := append(args, filter.PageSize, offset)
	rows, err := s.db.Query(dataQuery, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list audit entries: %w", err)
	}
	defer rows.Close()

	var entries []model.AuditEntry
	for rows.Next() {
		var e model.AuditEntry
		if err := rows.Scan(
			&e.ID, &e.UserID, &e.Username, &e.Action,
			&e.EntityType, &e.EntityID, &e.Details,
			&e.IPAddress, &e.CreatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan audit entry: %w", err)
		}
		entries = append(entries, e)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration: %w", err)
	}

	return entries, total, nil
}
