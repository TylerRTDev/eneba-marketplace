package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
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
	mux.Handle("POST /api/cart/items/{id}/increment", middleware.JWTAuth(http.HandlerFunc(cartHandler.IncrementItem)))
	mux.Handle("POST /api/cart/items/{id}/decrement", middleware.JWTAuth(http.HandlerFunc(cartHandler.DecrementItem)))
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

	// Categories
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Games', 'games') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Gift Cards', 'gift-cards') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('DLC', 'dlc') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO categories (name, slug) VALUES ('Subscriptions', 'subscriptions') ON CONFLICT (slug) DO NOTHING`); err != nil {}

	// Sellers
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('GameKey Direct', 'gamekey-direct') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('Digital Store', 'digital-store') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('KeyHub', 'keyhub') ON CONFLICT (slug) DO NOTHING`); err != nil {}
	if _, err := db.Exec(`INSERT INTO sellers (name, slug) VALUES ('Gamer Paradise', 'gamer-paradise') ON CONFLICT (slug) DO NOTHING`); err != nil {}

	// Products with offers
	type seedProduct struct {
		name, slug, desc, catSlug, image string
	}
	seedProducts := []seedProduct{
		{"Minecraft", "minecraft", "The world's best-selling sandbox game.", "games", "https://cdn.eneba.com/minecraft.jpg"},
		{"Elden Ring", "elden-ring", "A fantasy action-RPG from FromSoftware.", "games", "https://cdn.eneba.com/elden-ring.jpg"},
		{"Stardew Valley", "stardew-valley", "Grow your farm and build a life.", "games", "https://cdn.eneba.com/stardew-valley.jpg"},
		{"Cyberpunk 2077", "cyberpunk-2077", "Open-world action-adventure from CD Projekt Red.", "games", "https://cdn.eneba.com/cyberpunk-2077.jpg"},
		{"Hollow Knight", "hollow-knight", "A hand-drawn metroidvania adventure.", "games", "https://cdn.eneba.com/hollow-knight.jpg"},
		{"The Witcher 3", "the-witcher-3", "Story-driven RPG of a monster hunter.", "games", "https://cdn.eneba.com/witcher-3.jpg"},
		{"Red Dead Redemption 2", "red-dead-redemption-2", "Epic tale of outlaw Arthur Morgan.", "games", "https://cdn.eneba.com/rdr2.jpg"},
		{"Baldur's Gate 3", "baldurs-gate-3", "CRPG based on D&D 5th edition.", "games", "https://cdn.eneba.com/baldurs-gate-3.jpg"},
		{"Portal 2", "portal-2", "The award-winning puzzle-platformer.", "games", "https://cdn.eneba.com/portal-2.jpg"},
		{"Hades", "hades", "Defy the god of death as you hack and slash.", "games", "https://cdn.eneba.com/hades.jpg"},
		{"Steam Gift Card", "steam-gift-card", "Add funds to your Steam wallet.", "gift-cards", "https://cdn.eneba.com/steam-gift-card.jpg"},
		{"PlayStation Gift Card", "playstation-gift-card", "Add funds to your PSN wallet.", "gift-cards", "https://cdn.eneba.com/psn-gift-card.jpg"},
	}

	regions := []string{"Global", "Europe", "US"}
	platforms := []string{"Steam", "Windows", "Mac", "Linux"}

	// Get seller IDs
	sellerIDs := make(map[string]int64)
	for _, slug := range []string{"gamekey-direct", "digital-store", "keyhub", "gamer-paradise"} {
		var id int64
		db.QueryRow("SELECT id FROM sellers WHERE slug = $1", slug).Scan(&id)
		sellerIDs[slug] = id
	}

	for _, p := range seedProducts {
		// Get or create category
		var catID int64
		db.QueryRow("SELECT id FROM categories WHERE slug = $1", p.catSlug).Scan(&catID)

		// Insert product
		var prodID int64
		db.QueryRow(`INSERT INTO products (name, slug, description, category_id, image_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
			RETURNING id`,
			p.name, p.slug, p.desc, catID, p.image).Scan(&prodID)

		// Create offers for each seller-region-platform combo
		sellerIndex := 0
		for _, region := range regions {
			for _, platform := range platforms {
				sellerSlug := []string{"gamekey-direct", "digital-store", "keyhub", "gamer-paradise"}[sellerIndex % 4]
				sellerID := sellerIDs[sellerSlug]
				price := 9.99 + float64(sellerIndex*3%41) + float64(prodID*2%10)/1.99
				stock := 5 + int(prodID*int64(sellerID))%50
				if _, err := db.Exec(`INSERT INTO offers (product_id, seller_id, price, region, platform, stock)
					VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`,
					prodID, sellerID, fmt.Sprintf("%.2f", price), region, platform, stock); err != nil {}
				sellerIndex++
			}
		}
	}

	log.Println("seed data loaded")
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