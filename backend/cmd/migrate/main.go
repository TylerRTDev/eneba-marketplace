package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/lib/pq"
)

func main() {
	cmd := "up"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer db.Close()

	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		log.Fatalf("create migrations table: %v", err)
	}

	migrationsDir := "migrations"
	if _, err := os.Stat(migrationsDir); os.IsNotExist(err) {
		log.Fatalf("migrations directory not found: %s", migrationsDir)
	}

	switch cmd {
	case "up":
		runUp(db, migrationsDir)
	case "down":
		runDown(db, migrationsDir)
	default:
		log.Fatalf("unknown command: %s (use 'up' or 'down')", cmd)
	}
}

func runUp(db *sql.DB, dir string) {
	files, err := filepath.Glob(filepath.Join(dir, "*.up.sql"))
	if err != nil {
		log.Fatalf("list migrations: %v", err)
	}
	sort.Strings(files)

	for _, f := range files {
		filename := filepath.Base(f)

		var count int
		db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE filename = $1", filename).Scan(&count)
		if count > 0 {
			log.Printf("SKIP %s (already applied)", filename)
			continue
		}

		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			log.Fatalf("read %s: %v", f, err)
		}

		tx, err := db.Begin()
		if err != nil {
			log.Fatalf("begin tx: %v", err)
		}

		if _, err := tx.Exec(string(sqlBytes)); err != nil {
			tx.Rollback()
			log.Fatalf("apply %s: %v", filename, err)
		}

		if _, err := tx.Exec("INSERT INTO schema_migrations (filename) VALUES ($1)", filename); err != nil {
			tx.Rollback()
			log.Fatalf("track %s: %v", filename, err)
		}

		if err := tx.Commit(); err != nil {
			log.Fatalf("commit %s: %v", filename, err)
		}

		log.Printf("OK   %s", filename)
	}
}

func runDown(db *sql.DB, dir string) {
	files, err := filepath.Glob(filepath.Join(dir, "*.down.sql"))
	if err != nil {
		log.Fatalf("list migrations: %v", err)
	}
	sort.Sort(sort.Reverse(sort.StringSlice(files)))

	for _, f := range files {
		filename := strings.Replace(filepath.Base(f), ".down.sql", ".up.sql", 1)

		var count int
		db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE filename = $1", filename).Scan(&count)
		if count == 0 {
			log.Printf("SKIP %s (not applied)", filename)
			continue
		}

		sqlBytes, err := os.ReadFile(f)
		if err != nil {
			log.Fatalf("read %s: %v", f, err)
		}

		tx, err := db.Begin()
		if err != nil {
			log.Fatalf("begin tx: %v", err)
		}

		if _, err := tx.Exec(string(sqlBytes)); err != nil {
			tx.Rollback()
			log.Fatalf("revert %s: %v", filename, err)
		}

		if _, err := tx.Exec("DELETE FROM schema_migrations WHERE filename = $1", filename); err != nil {
			tx.Rollback()
			log.Fatalf("untrack %s: %v", filename, err)
		}

		if err := tx.Commit(); err != nil {
			log.Fatalf("commit %s: %v", filename, err)
		}

		log.Printf("OK   %s (reverted)", filename)
	}

	fmt.Println("Migration down complete. Run 'up' to re-apply.")
}