package storage

import (
	"database/sql"
	"fmt"
)

// SearchStore manages the FTS5 search index for orders.
type SearchStore struct {
	db *sql.DB
}

// NewSearchStore creates a new SearchStore.
func NewSearchStore(db *sql.DB) *SearchStore {
	return &SearchStore{db: db}
}

// UpdateIndex replaces the FTS5 entry for the given order with decrypted values.
// For trigram tokenizer, we use order_id column to store the ID as text.
func (s *SearchStore) UpdateIndex(orderID int, clientName, clientPhone, carPlate, tireName string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Delete old entry by order_id
	if _, err := tx.Exec("DELETE FROM orders_fts WHERE order_id = ?", fmt.Sprintf("%d", orderID)); err != nil {
		return fmt.Errorf("delete old index: %w", err)
	}

	// Insert new entry
	if _, err := tx.Exec(
		"INSERT INTO orders_fts (order_id, client_name, client_phone, car_plate, tire_name) VALUES (?, ?, ?, ?, ?)",
		fmt.Sprintf("%d", orderID), clientName, clientPhone, carPlate, tireName,
	); err != nil {
		return fmt.Errorf("insert index: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}

	return nil
}

// DeleteIndex removes the FTS5 entry for the given order.
func (s *SearchStore) DeleteIndex(orderID int) error {
	if _, err := s.db.Exec("DELETE FROM orders_fts WHERE order_id = ?", fmt.Sprintf("%d", orderID)); err != nil {
		return fmt.Errorf("delete index: %w", err)
	}
	return nil
}

// Search returns order IDs matching the FTS5 trigram query.
func (s *SearchStore) Search(query string) ([]int, error) {
	rows, err := s.db.Query("SELECT order_id FROM orders_fts WHERE orders_fts MATCH ?", query)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var idStr string
		if err := rows.Scan(&idStr); err != nil {
			return nil, fmt.Errorf("scan order id: %w", err)
		}
		var id int
		if _, err := fmt.Sscanf(idStr, "%d", &id); err != nil {
			continue
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return ids, nil
}
