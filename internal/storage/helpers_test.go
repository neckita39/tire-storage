package storage

import (
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
)

// testDB creates an in-memory SQLite database with migrations applied.
func testDB(t *testing.T) *sql.DB {
	t.Helper()

	db, err := New(":memory:")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}

	// Find migrations directory relative to this test file
	migrationsDir := findMigrationsDir(t)

	if err := RunMigrations(db, migrationsDir); err != nil {
		db.Close()
		t.Fatalf("run migrations: %v", err)
	}

	t.Cleanup(func() {
		db.Close()
	})

	return db
}

// findMigrationsDir locates the migrations directory.
func findMigrationsDir(t *testing.T) string {
	t.Helper()

	// Try relative paths from the test working directory
	candidates := []string{
		"../../migrations",
		"migrations",
	}

	for _, dir := range candidates {
		abs, err := filepath.Abs(dir)
		if err != nil {
			continue
		}
		if _, err := os.Stat(abs); err == nil {
			return abs
		}
	}

	t.Fatal("migrations directory not found")
	return ""
}

// testEncryptionKey returns a fixed 32-byte key for tests.
func testEncryptionKey() []byte {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		panic("generate test key: " + err.Error())
	}
	return key
}

// createTestUser inserts a test user and returns its ID.
func createTestUser(t *testing.T, db *sql.DB) int {
	t.Helper()
	result, err := db.Exec(
		"INSERT INTO users (username, password_hash, role, is_active) VALUES (?, ?, ?, ?)",
		"testuser", "$2a$12$dummy_hash_for_test_only_padding", "admin", true,
	)
	if err != nil {
		t.Fatalf("create test user: %v", err)
	}
	id, _ := result.LastInsertId()
	return int(id)
}
