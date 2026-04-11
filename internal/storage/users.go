package storage

import (
	"database/sql"
	"fmt"

	"tire-storage/internal/model"

	"golang.org/x/crypto/bcrypt"
)

// UserStore provides CRUD operations for users.
type UserStore struct {
	db *sql.DB
}

// NewUserStore creates a new UserStore.
func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

// Create inserts a new user with a bcrypt-hashed password.
func (s *UserStore) Create(user *model.User, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	result, err := s.db.Exec(
		"INSERT INTO users (username, password_hash, role, is_active) VALUES (?, ?, ?, ?)",
		user.Username, string(hash), user.Role, user.IsActive,
	)
	if err != nil {
		return fmt.Errorf("insert user: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("get last insert id: %w", err)
	}
	user.ID = int(id)
	user.PasswordHash = string(hash)

	return nil
}

// GetByID fetches a user by ID.
func (s *UserStore) GetByID(id int) (*model.User, error) {
	var u model.User
	err := s.db.QueryRow(
		"SELECT id, username, password_hash, role, is_active, created_at FROM users WHERE id = ?", id,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found: %d", id)
		}
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

// GetByUsername fetches a user by username.
func (s *UserStore) GetByUsername(username string) (*model.User, error) {
	var u model.User
	err := s.db.QueryRow(
		"SELECT id, username, password_hash, role, is_active, created_at FROM users WHERE username = ?", username,
	).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found: %s", username)
		}
		return nil, fmt.Errorf("get user: %w", err)
	}
	return &u, nil
}

// List returns all users.
func (s *UserStore) List() ([]model.User, error) {
	rows, err := s.db.Query("SELECT id, username, password_hash, role, is_active, created_at FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("list users: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan user: %w", err)
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return users, nil
}

// Update updates username, role, and is_active for a user.
func (s *UserStore) Update(user *model.User) error {
	_, err := s.db.Exec(
		"UPDATE users SET username = ?, role = ?, is_active = ? WHERE id = ?",
		user.Username, user.Role, user.IsActive, user.ID,
	)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}
	return nil
}

// UpdatePassword re-hashes and updates the password for a user.
func (s *UserStore) UpdatePassword(id int, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 12)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = s.db.Exec("UPDATE users SET password_hash = ? WHERE id = ?", string(hash), id)
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}
	return nil
}

// CheckPassword compares a plaintext password against the user's bcrypt hash.
func (s *UserStore) CheckPassword(user *model.User, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	return err == nil
}

// Deactivate sets is_active to false for a user.
func (s *UserStore) Deactivate(id int) error {
	_, err := s.db.Exec("UPDATE users SET is_active = 0 WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("deactivate user: %w", err)
	}
	return nil
}
