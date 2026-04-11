package storage

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"tire-storage/internal/crypto"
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
}

// OrderStore provides CRUD operations for tire storage orders.
type OrderStore struct {
	db            *sql.DB
	encryptionKey []byte
	search        *SearchStore
}

// NewOrderStore creates a new OrderStore with the given database connection and encryption key.
func NewOrderStore(db *sql.DB, key []byte, search *SearchStore) *OrderStore {
	return &OrderStore{
		db:            db,
		encryptionKey: key,
		search:        search,
	}
}

// Create inserts a new order into the database, encrypting personal data fields.
func (s *OrderStore) Create(order *model.Order) error {
	encName, err := crypto.Encrypt(order.ClientName, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt client_name: %w", err)
	}
	encPhone, err := crypto.Encrypt(order.ClientPhone, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt client_phone: %w", err)
	}
	encAddress, err := crypto.Encrypt(order.ClientAddress, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt client_address: %w", err)
	}
	encPlate, err := crypto.Encrypt(order.CarPlate, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt car_plate: %w", err)
	}

	result, err := s.db.Exec(`
		INSERT INTO orders (
			client_name, client_phone, client_address, car_plate,
			tire_name, tire_condition, quantity, with_rims, seasonality,
			received_date, storage_until, price, status, returned_date,
			consent_given, notes, created_by
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		encName, encPhone, encAddress, encPlate,
		order.TireName, order.TireCondition, order.Quantity, order.WithRims, order.Seasonality,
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

// Update updates an existing order, re-encrypting personal data fields.
func (s *OrderStore) Update(order *model.Order) error {
	encName, err := crypto.Encrypt(order.ClientName, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt client_name: %w", err)
	}
	encPhone, err := crypto.Encrypt(order.ClientPhone, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt client_phone: %w", err)
	}
	encAddress, err := crypto.Encrypt(order.ClientAddress, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt client_address: %w", err)
	}
	encPlate, err := crypto.Encrypt(order.CarPlate, s.encryptionKey)
	if err != nil {
		return fmt.Errorf("encrypt car_plate: %w", err)
	}

	_, err = s.db.Exec(`
		UPDATE orders SET
			client_name = ?, client_phone = ?, client_address = ?, car_plate = ?,
			tire_name = ?, tire_condition = ?, quantity = ?, with_rims = ?, seasonality = ?,
			received_date = ?, storage_until = ?, price = ?, status = ?, returned_date = ?,
			consent_given = ?, notes = ?
		WHERE id = ?`,
		encName, encPhone, encAddress, encPlate,
		order.TireName, order.TireCondition, order.Quantity, order.WithRims, order.Seasonality,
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

// GetByID fetches a single order by ID, decrypting personal data fields.
func (s *OrderStore) GetByID(id int) (*model.Order, error) {
	var o model.Order
	var encName, encPhone, encAddress, encPlate []byte

	err := s.db.QueryRow(`
		SELECT id, client_name, client_phone, client_address, car_plate,
			tire_name, tire_condition, quantity, with_rims, seasonality,
			received_date, storage_until, price, status, returned_date,
			consent_given, notes, created_by, created_at, updated_at
		FROM orders WHERE id = ?`, id,
	).Scan(
		&o.ID, &encName, &encPhone, &encAddress, &encPlate,
		&o.TireName, &o.TireCondition, &o.Quantity, &o.WithRims, &o.Seasonality,
		&o.ReceivedDate, &o.StorageUntil, &o.Price, &o.Status, &o.ReturnedDate,
		&o.ConsentGiven, &o.Notes, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("order not found: %d", id)
		}
		return nil, fmt.Errorf("get order: %w", err)
	}

	// Decrypt PD fields
	o.ClientName, err = crypto.Decrypt(encName, s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt client_name: %w", err)
	}
	o.ClientPhone, err = crypto.Decrypt(encPhone, s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt client_phone: %w", err)
	}
	o.ClientAddress, err = crypto.Decrypt(encAddress, s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt client_address: %w", err)
	}
	o.CarPlate, err = crypto.Decrypt(encPlate, s.encryptionKey)
	if err != nil {
		return nil, fmt.Errorf("decrypt car_plate: %w", err)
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
		SELECT orders.id, orders.client_name, orders.client_phone, orders.client_address, orders.car_plate,
			orders.tire_name, orders.tire_condition, orders.quantity, orders.with_rims, orders.seasonality,
			orders.received_date, orders.storage_until, orders.price, orders.status, orders.returned_date,
			orders.consent_given, orders.notes, orders.created_by, orders.created_at, orders.updated_at
		FROM orders %s %s
		ORDER BY orders.id DESC
		LIMIT ? OFFSET ?`, join, whereClause)

	queryArgs := append(args, filter.PageSize, offset)
	rows, err := s.db.Query(dataQuery, queryArgs...)
	if err != nil {
		return nil, 0, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []model.Order
	for rows.Next() {
		var o model.Order
		var encName, encPhone, encAddress, encPlate []byte

		if err := rows.Scan(
			&o.ID, &encName, &encPhone, &encAddress, &encPlate,
			&o.TireName, &o.TireCondition, &o.Quantity, &o.WithRims, &o.Seasonality,
			&o.ReceivedDate, &o.StorageUntil, &o.Price, &o.Status, &o.ReturnedDate,
			&o.ConsentGiven, &o.Notes, &o.CreatedBy, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, 0, fmt.Errorf("scan order: %w", err)
		}

		// Decrypt PD fields
		o.ClientName, err = crypto.Decrypt(encName, s.encryptionKey)
		if err != nil {
			return nil, 0, fmt.Errorf("decrypt client_name: %w", err)
		}
		o.ClientPhone, err = crypto.Decrypt(encPhone, s.encryptionKey)
		if err != nil {
			return nil, 0, fmt.Errorf("decrypt client_phone: %w", err)
		}
		o.ClientAddress, err = crypto.Decrypt(encAddress, s.encryptionKey)
		if err != nil {
			return nil, 0, fmt.Errorf("decrypt client_address: %w", err)
		}
		o.CarPlate, err = crypto.Decrypt(encPlate, s.encryptionKey)
		if err != nil {
			return nil, 0, fmt.Errorf("decrypt car_plate: %w", err)
		}

		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("rows iteration: %w", err)
	}

	return orders, total, nil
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
func (s *OrderStore) UpdateStatus(id int, status string, returnedDate *time.Time) error {
	_, err := s.db.Exec("UPDATE orders SET status = ?, returned_date = ? WHERE id = ?", status, returnedDate, id)
	if err != nil {
		return fmt.Errorf("update status: %w", err)
	}
	return nil
}
