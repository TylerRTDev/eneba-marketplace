package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	_ "github.com/lib/pq"

	"github.com/tylerrtdev/eneba-marketplace/internal/handler"
	"github.com/tylerrtdev/eneba-marketplace/internal/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	db, err := connectDB()
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	if db != nil {
		defer db.Close()
		// Run migrations automatically on startup
		if err := runMigrations(db); err != nil {
			log.Printf("migration: %v", err)
		}
		// Seed data (idempotent)
		if err := runSeed(db); err != nil {
			log.Printf("seed: %v", err)
		}
	}

	authHandler := handler.NewAuthHandler(db)
	productHandler := handler.NewProductHandler(db)
	searchHandler := handler.NewSearchHandler(db)
	homepageHandler := handler.NewHomepageHandler(db)
	cartHandler := handler.NewCartHandler(db)
	accountHandler := handler.NewAccountHandler(db)
	loginLimiter := middleware.NewRateLimiter(5, 1*time.Minute)
	registerLimiter := middleware.NewRateLimiter(3, 1*time.Hour)

	mux := http.NewServeMux()

	// Public routes
	mux.HandleFunc("GET /api/health", handleHealth(db))
	mux.Handle("POST /api/auth/register", registerLimiter.Handler(http.HandlerFunc(authHandler.Register)))
	mux.Handle("POST /api/auth/login", loginLimiter.Handler(http.HandlerFunc(authHandler.Login)))
	mux.HandleFunc("POST /api/auth/refresh", authHandler.Refresh)
	mux.HandleFunc("GET /api/products", productHandler.List)
	mux.HandleFunc("GET /api/products/{slug}", productHandler.GetBySlug)
	mux.HandleFunc("GET /api/categories", productHandler.ListCategories)
	mux.HandleFunc("GET /api/filter-options", productHandler.FilterOptions)
	mux.HandleFunc("GET /api/search", searchHandler.Search)
	mux.HandleFunc("GET /api/homepage", homepageHandler.GetHomepage)

	// Cart & Checkout (protected)
	mux.Handle("POST /api/cart/add", middleware.JWTAuth(http.HandlerFunc(cartHandler.AddItem)))
	mux.Handle("DELETE /api/cart/items/{id}", middleware.JWTAuth(http.HandlerFunc(cartHandler.RemoveItem)))
	mux.Handle("GET /api/cart", middleware.JWTAuth(http.HandlerFunc(cartHandler.GetCart)))
	mux.Handle("POST /api/checkout", middleware.JWTAuth(http.HandlerFunc(cartHandler.Checkout)))
	mux.Handle("GET /api/orders", middleware.JWTAuth(http.HandlerFunc(cartHandler.ListOrders)))
	mux.Handle("GET /api/orders/{id}", middleware.JWTAuth(http.HandlerFunc(cartHandler.GetOrder)))
	mux.Handle("PUT /api/auth/password", middleware.JWTAuth(http.HandlerFunc(accountHandler.ChangePassword)))

	// Stripe webhook (no auth — signed via Stripe signature)
	mux.HandleFunc("POST /api/stripe/webhook", cartHandler.StripeWebhook)

	// Protected routes
	mux.Handle("GET /api/auth/me", middleware.JWTAuth(http.HandlerFunc(authHandler.Me)))

	// SPA fallback for production (serves index.html for non-API routes)
	frontendDist := os.Getenv("FRONTEND_DIST")
	if frontendDist != "" {
		mux.HandleFunc("GET /{path...}", func(w http.ResponseWriter, r *http.Request) {
			// Let API routes pass through
			if strings.HasPrefix(r.URL.Path, "/api") || strings.HasPrefix(r.URL.Path, ".") {
				http.NotFound(w, r)
				return
			}
			// Try exact file, fallback to index.html for SPA
			path := frontendDist + r.URL.Path
			if _, err := os.Stat(path); err == nil {
				http.ServeFile(w, r, path)
			} else {
				http.ServeFile(w, r, frontendDist+"/index.html")
			}
		})
		log.Printf("serving frontend from %s", frontendDist)
	}

	// Wrap with CORS middleware
	handler := middleware.CORS(mux)

	addr := ":" + port
	log.Printf("server starting on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func connectDB() (*sql.DB, error) {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Println("DATABASE_URL not set — running without database")
		return nil, nil
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		db.Close()
		return nil, err
	}
	log.Println("connected to database")
	return db, nil
}

func runMigrations(db *sql.DB) error {
	// Create schema_migrations table if not exists
	if _, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`); err != nil {
		return err
	}

	migrationsDir := os.Getenv("MIGRATIONS_DIR")
	if migrationsDir == "" {
		migrationsDir = "migrations"
	}
	files, err := filepath.Glob(filepath.Join(migrationsDir, "*.up.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, f := range files {
		filename := filepath.Base(f)

		var count int
		db.QueryRow("SELECT COUNT(*) FROM schema_migrations WHERE filename = $1", filename).Scan(&count)
		if count > 0 {
			continue
		}

		sql, err := os.ReadFile(f)
		if err != nil {
			return err
		}

		tx, err := db.Begin()
		if err != nil {
			return err
		}

		if _, err := tx.Exec(string(sql)); err != nil {
			tx.Rollback()
			return err
		}
		if _, err := tx.Exec("INSERT INTO schema_migrations (filename) VALUES ($1)", filename); err != nil {
			tx.Rollback()
			return err
		}
		tx.Commit()
		log.Printf("migrated: %s", filename)
	}
	return nil
}

func runSeed(db *sql.DB) error {
	// Check if seed has already run
	var productCount int
	db.QueryRow("SELECT COUNT(*) FROM products").Scan(&productCount)
	if productCount > 0 {
		return nil
	}

	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Games', 'games') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Gift Cards', 'gift-cards') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('DLC', 'dlc') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Subscriptions', 'subscriptions') ON CONFLICT (slug) DO NOTHING`); err != nil {}

	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('GameKey Direct', 'gamekey-direct') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('Digital Store', 'digital-store') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('KeyHub', 'keyhub') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('Gamer Paradise', 'gamer-paradise') ON CONFLICT (slug) DO NOTHING`); err != nil {}

	log.Println("seed data loaded (if not already present)")
	return nil
}

func handleHealth(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		status := "ok"
		if db != nil {
			if err := db.Ping(); err != nil {
				status = "degraded: db unreachable"
			}
		} else {
			status = "degraded: no db"
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": status,
		})
	}
}