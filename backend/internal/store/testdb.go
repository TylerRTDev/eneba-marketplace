package store

import (
	"database/sql"
	"os"
	"testing"

	_ "github.com/lib/pq"
)

type TestDB struct {
	DB *sql.DB
}

func NewTestDB(t *testing.T) *TestDB {
	t.Helper()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/eneba?sslmode=disable"
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		t.Fatalf("connect to test DB: %v", err)
	}

	if err := db.Ping(); err != nil {
		t.Fatalf("ping test DB: %v", err)
	}

	// Clean test data between runs
	cleanupTestData(db)

	t.Cleanup(func() {
		db.Close()
	})

	return &TestDB{DB: db}
}

func cleanupTestData(db *sql.DB) {
	db.Exec(`DELETE FROM cart_items`)
	db.Exec(`DELETE FROM order_items`)
	db.Exec(`DELETE FROM orders`)
	db.Exec(`DELETE FROM users`)
}