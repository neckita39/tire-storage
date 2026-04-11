package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"tire-storage/internal/model"
)

// OrderFilter defines filter parameters for listing orders.
type OrderFilter struct {
	Search      string
	Status      string
	Seasonality string
	OrderID     *int
	ClientName  string
	ClientPhone string
	CarPlate    string
	Page        int
	PageSize    int
	SortBy      string // "id", "received_date" — default "id"
	SortDir     string // "asc", "desc" — default "desc"
}

// OrderStore provides CRUD operations for tire storage orders.
type OrderStore struct {
	db     *sql.DB
	search *SearchStore
}

// NewOrderStore creates a new OrderStore with the given database connection.
func NewOrderStore(db *sql.DB, search *SearchStore) *OrderStore {
	return &OrderStore{
		db:     db,
		search: search,
	}
}

// Create inserts a new order into the database.
func (s *OrderStore) Create(order *model.Order) error {
	// If received_date is zero, default to now
	if order.ReceivedDate.IsZero() {
		order.ReceivedDate = time.Now().Truncate(24 * time.Hour)
	}

	result, err := s.db.Exec(`
		INSERT INTO orders (
			client_name, client_phone, car_plate,
			tire_name, quantity, with_rims, seasonality,
			received_date, storage_until, price, status, returned_date,
			consent_given, notes, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		order.ClientName, order.ClientPhone, order.CarPlate,
		order.TireName, order.Quantity, order.WithRims, order.Seasonality,
		order.ReceivedDate, order.StorageUntil, order.Price, order.Status, order.ReturnedDate,
		order.ConsentGiven, order.Notes, order.CreatedBy,
	)
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}
	order.ID = int(id)

	// Update search index with decrypted values
	if s.search != nil {
		if err := s.search.UpdateIndex(order.ID, order.ClientName, order.ClientPhone, order.CarPlate, order.TireName); err != nil {
			return fmt.Errorf("update search index: %w", err)
		}
	}

	return nil
}

// Update updates an existing order.
func (s *OrderStore) Update(order *model.Order) error {
	_, err := s.db.Exec(`
		UPDATE orders SET
			client_name = ?, client_phone = ?, car_plate = ?,
			tire_name = ?, quantity = ?, with_rims = ?, seasonality = ?,
			received_date = ?, storage_until = ?, price = ?, status = ?, returned_date = ?,
			consent_given = ?, notes = ?
		WHERE id = ?`,
		order.ClientName, order.ClientPhone, order.CarPlate,
		order.TireName, order.Quantity, order.WithRims, order.Seasonality,
		order.ReceivedDate, order.StorageUntil, order.Price, order.Status, order.ReturnedDate,
		order.ConsentGiven, order.Notes,
		order.ID,
	)
	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	// Update search index with decrypted values
	if s.search != nil {
		if err := s.search.UpdateIndex(order.ID, order.ClientName, order.ClientPhone, order.CarPlate, order.TireName); err != nil {
			return fmt.Errorf("update search index: %w", err)
		}
	}

	return nil
}

// GetByID fetches a single order by ID.
func (s *OrderStore) GetByID(id int) (*model.Order, error) {
	var o model.Order

	err := s.db.QueryRow(`
		SELECT id, client_name, client_phone, car_plate,
			tire_name, quantity, with_rims, seasonality,
			received_date, storage_until, price, status, returned_date,
			consent_given, notes, created_by, created_at, updated_at
		FROM orders WHERE id = ?`, id,
	).Scan(
		&o.ID, &o.ClientName, &o.ClientPhone, &o.CarPlate,
		&o.TireName, &o.Quantity, &o.WithRims, &o.Seasonality,
		&o.ReceivedDate, &o.StorageUntil, &o.Price, &o.Status, &o.ReturnedDate,
		&o.ConsentGiven, &o.Notes, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order not found: %d", id)
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	return &o, nil
}

// List returns orders matching the filter along with the total count.
func (s *OrderStore) List(filter OrderFilter) ([]model.Order, int, error) {
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	offset := (filter.Page - 1) * filter.PageSize

	var (
		where []string
		args  []interface{}
		join  string
	)

	// Determine if we need FTS5 join
	needsFTS := filter.Search != "" || filter.ClientName != "" || filter.ClientPhone != "" || filter.CarPlate != "" || (filter.OrderID != nil)

	if needsFTS {
		join = "INNER JOIN orders_fts ON orders.id = CAST(orders_fts.order_id AS INTEGER)"
	}

	// Universal search: use FTS5 trigram MATCH for substring matching
	if filter.Search != "" {
		// Trigram tokenizer supports plain substring matching
		sanitized := strings.ReplaceAll(filter.Search, `"`, `""`)
		where = append(where, "orders_fts MATCH ?")
		args = append(args, `"`+sanitized+`"`)
	}

	// Field-specific filters via LIKE on FTS5 columns
	if filter.OrderID != nil {
		where = append(where, "orders_fts.order_id = ?")
		args = append(args, fmt.Sprintf("%d", *filter.OrderID))
	}
	if filter.ClientName != "" {
		where = append(where, "orders_fts.client_name LIKE ?")
		args = append(args, "%"+filter.ClientName+"%")
	}
	if filter.ClientPhone != "" {
		where = append(where, "orders_fts.client_phone LIKE ?")
		args = append(args, "%"+filter.ClientPhone+"%")
	}
	if filter.CarPlate != "" {
		where = append(where, "orders_fts.car_plate LIKE ?")
		args = append(args, "%"+filter.CarPlate+"%")
	}

	if filter.Status != "" {
		where = append(where, "orders.status = ?")
		args = append(args, filter.Status)
	}

	if filter.Seasonality != "" {
		where = append(where, "orders.seasonality = ?")
		args = append(args, filter.Seasonality)
	}

	whereClause := ""
	if len(where) > 0 {
		whereClause = "WHERE " + strings.Join(where, " AND ")
	}

	// Count total
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM orders %s %s", join, whereClause)
	var total int
	if err := s.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count orders: %w", err)
	}

	// Fetch rows
	dataQuery := fmt.Sprintf(`
		SELECT orders.id, orders.client_name, orders.client_phone, orders.car_plate,
			orders.tire_name, orders.quantity, orders.with_rims, orders.seasonality,
			orders.received_date, orders.storage_until, orders.price, orders.status, orders.returned_date,
			orders.consent_given, orders.notes, orders.created_by, orders.created_at, orders.updated_at
		FROM orders %s %s
		ORDER BY %s
		LIMIT ? OFFSET ?`, join, whereClause, orderClause(filter))

	queryArgs := append(args, filter.PageSize, offset)
	rows, err := s.db.Query(dataQuery, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order

		if err := rows.Scan(
			&o.ID, &o.ClientName, &o.ClientPhone, &o.CarPlate,
			&o.TireName, &o.Quantity, &o.WithRims, &o.Seasonality,
			&o.ReceivedDate, &o.StorageUntil, &o.Price, &o.Status, &o.ReturnedDate,
			&o.ConsentGiven, &o.Notes, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan order: %w", err)
		}

		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration: %w", err)
	}

	return orders, total, nil
}

// orderClause builds a safe ORDER BY clause from filter params.
func orderClause(f OrderFilter) string {
	col := "orders.id"
	switch f.SortBy {
	case "received_date":
		col = "orders.received_date"
	}
	dir := "DESC"
	if f.SortDir == "asc" {
		dir = "ASC"
	}
	return col + " " + dir
}

// CountByStatus returns the total count and stored count for orders.
func (s *OrderStore) CountByStatus() (total int, stored int, returned int, err error) {
	err = s.db.QueryRow("SELECT COUNT(*) FROM orders").Scan(&total)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("count total: %w", err)
	}
	err = s.db.QueryRow("SELECT COUNT(*) FROM orders WHERE status = 'stored'").Scan(&stored)
	if err != nil {
		return 0, 0, 0, fmt.Errorf("count stored: %w", err)
	}
	returned = total - stored
	return total, stored, returned, nil
}

// UpdateStatus updates the status and returned_date of an order.
// When marking as returned, also sets storage_until if it was not previously set.
func (s *OrderStore) UpdateStatus(id int, status string, returnedDate *time.Time) error {
	_, err := s.db.Exec(`
		UPDATE orders SET status = ?, returned_date = ?,
			storage_until = CASE WHEN storage_until IS NULL AND ? = 'returned' THEN ? ELSE storage_until END
		WHERE id = ?`, status, returnedDate, status, returnedDate, id)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	return nil
}

func (s *OrderStore) Delete(id int) error {
	result, err := s.db.Exec("DELETE FROM orders WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete order: %w", err)
	}
	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("order %d not found", id)
	}
	if err := s.search.DeleteIndex(id); err != nil {
		fmt.Printf("warning: failed to delete FTS index for order %d: %v\n", id, err)
	}
	return nil
}
