package storage

import (
	"testing"

	"tire-storage/internal/model"
)

func TestUserStore_CreateAndGetByUsername(t *testing.T) {
	db := testDB(t)
	store := NewUserStore(db)

	user := &model.User{
		Username: "admin",
		Role:     "super_admin",
		IsActive: true,
	}

	if err := store.Create(user, "secretpassword"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if user.ID == 0 {
		t.Fatal("expected user ID to be set after Create")
	}
	if user.PasswordHash == "" {
		t.Fatal("expected PasswordHash to be set after Create")
	}
	// Verify it's a bcrypt hash (starts with $2a$ or $2b$)
	if len(user.PasswordHash) < 4 || (user.PasswordHash[:4] != "$2a$" && user.PasswordHash[:4] != "$2b$") {
		t.Errorf("PasswordHash doesn't look like bcrypt: %q", user.PasswordHash[:10])
	}

	// GetByUsername
	got, err := store.GetByUsername("admin")
	if err != nil {
		t.Fatalf("GetByUsername: %v", err)
	}
	if got.ID != user.ID {
		t.Errorf("ID = %d, want %d", got.ID, user.ID)
	}
	if got.Username != "admin" {
		t.Errorf("Username = %q, want %q", got.Username, "admin")
	}
	if got.Role != "super_admin" {
		t.Errorf("Role = %q, want %q", got.Role, "super_admin")
	}
	if !got.IsActive {
		t.Error("IsActive should be true")
	}
}

func TestUserStore_CheckPassword(t *testing.T) {
	db := testDB(t)
	store := NewUserStore(db)

	user := &model.User{
		Username: "testadmin",
		Role:     "admin",
		IsActive: true,
	}

	if err := store.Create(user, "correctpassword"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	got, err := store.GetByUsername("testadmin")
	if err != nil {
		t.Fatalf("GetByUsername: %v", err)
	}

	// Correct password
	if !store.CheckPassword(got, "correctpassword") {
		t.Error("CheckPassword should return true for correct password")
	}

	// Wrong password
	if store.CheckPassword(got, "wrongpassword") {
		t.Error("CheckPassword should return false for wrong password")
	}
}

func TestUserStore_Deactivate(t *testing.T) {
	db := testDB(t)
	store := NewUserStore(db)

	user := &model.User{
		Username: "deactivateme",
		Role:     "admin",
		IsActive: true,
	}

	if err := store.Create(user, "password123"); err != nil {
		t.Fatalf("Create: %v", err)
	}

	if err := store.Deactivate(user.ID); err != nil {
		t.Fatalf("Deactivate: %v", err)
	}

	got, err := store.GetByID(user.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.IsActive {
		t.Error("IsActive should be false after Deactivate")
	}
}
