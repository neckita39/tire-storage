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
// Uses rowid = orderID so we can retrieve the order ID from contentless FTS5 results.
func (s *SearchStore) UpdateIndex(orderID int, clientName, clientPhone, carPlate, tireName string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Delete old entry by rowid
	if _, err := tx.Exec("DELETE FROM orders_fts WHERE rowid = ?", orderID); err != nil {
		return fmt.Errorf("delete old index: %w", err)
	}

	// Insert new entry with explicit rowid = orderID.
	// The order_id column is also set for completeness, though contentless FTS5
	// won't return column values — we rely on rowid for identification.
	if _, err := tx.Exec(
		"INSERT INTO orders_fts (rowid, order_id, client_name, client_phone, car_plate, tire_name) VALUES (?, ?, ?, ?, ?, ?)",
		orderID, fmt.Sprintf("%d", orderID), clientName, clientPhone, carPlate, tireName,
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
	if _, err := s.db.Exec("DELETE FROM orders_fts WHERE rowid = ?", orderID); err != nil {
		return fmt.Errorf("delete index: %w", err)
	}
	return nil
}

// Search returns order IDs matching the FTS5 query.
// Uses rowid to retrieve order IDs since contentless FTS5 tables don't store column values.
func (s *SearchStore) Search(query string) ([]int, error) {
	rows, err := s.db.Query("SELECT rowid FROM orders_fts WHERE orders_fts MATCH ?", query)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()

	var ids []int
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan order id: %w", err)
		}
		ids = append(ids, id)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return ids, nil
}
