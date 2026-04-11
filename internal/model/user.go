package model

import "time"

// User represents a system user (admin or super_admin).
type User struct {
	ID           int
	Username     string
	PasswordHash string
	Role         string // "super_admin" or "admin"
	IsActive     bool
	CreatedAt    time.Time
}

// IsSuperAdmin returns true if the user has the super_admin role.
func (u *User) IsSuperAdmin() bool {
	return u.Role == "super_admin"
}
