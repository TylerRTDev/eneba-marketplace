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
	"strconv"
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
	if productCount > 60 {
		log.Println("seed already loaded, skipping")
		return nil
	}
	log.Println("seeding database...")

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

	type seedProduct struct {
		name, slug, desc, catSlug, image string
	}
	seedProducts := []seedProduct{
		// ── Games (60+) ──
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
		{"Call of Duty: Black Ops 6", "call-of-duty-bo6", "Tactical military shooter campaign.", "games", "https://cdn.eneba.com/cod-bo6.jpg"},
		{"EA Sports FC 28", "ea-sports-fc-28", "The latest in the football simulation series.", "games", "https://cdn.eneba.com/ea-fc-28.jpg"},
		{"Assassin's Creed Shadows", "assassins-creed-shadows", "Feudal Japan open-world stealth action.", "games", "https://cdn.eneba.com/ac-shadows.jpg"},
		{"Farming Simulator 26", "farming-simulator-26", "Grow your farm empire.", "games", "https://cdn.eneba.com/farming-sim-26.jpg"},
		{"Grand Theft Auto VI", "gta-vi", "The next GTA open-world crime saga.", "games", "https://cdn.eneba.com/gta6.jpg"},
		{"Star Wars Outlaws", "star-wars-outlaws", "Open-world Star Wars scoundrel adventure.", "games", "https://cdn.eneba.com/star-wars-outlaws.jpg"},
		{"God of War Ragnarök", "god-of-war-ragnarok", "Kratos and Atreus journey through the nine realms.", "games", "https://cdn.eneba.com/gow-ragnarok.jpg"},
		{"Spider-Man 3", "spider-man-3", "Swing through NYC as Peter Parker.", "games", "https://cdn.eneba.com/spider-man-3.jpg"},
		{"Final Fantasy VII Rebirth", "ff7-rebirth", "Continuing the FF7 remake saga.", "games", "https://cdn.eneba.com/ff7-rebirth.jpg"},
		{"Tekken 8", "tekken-8", "The next chapter in the legendary fighting franchise.", "games", "https://cdn.eneba.com/tekken-8.jpg"},
		{"Street Fighter 6", "street-fighter-6", "World Tour and classic fighting action.", "games", "https://cdn.eneba.com/sf6.jpg"},
		{"Helldivers 2", "helldivers-2", "Cooperative third-person shooter for democracy.", "games", "https://cdn.eneba.com/helldivers-2.jpg"},
		{"Palworld", "palworld", "Open-world creature collection and survival.", "games", "https://cdn.eneba.com/palworld.jpg"},
		{"Satisfactory", "satisfactory", "First-person factory building automation.", "games", "https://cdn.eneba.com/satisfactory.jpg"},
		{"Factorio", "factorio", "Design and build automated factories.", "games", "https://cdn.eneba.com/factorio.jpg"},
		{"Cities: Skylines II", "cities-skylines-2", "Build and manage your dream city.", "games", "https://cdn.eneba.com/cities-skylines-2.jpg"},
		{"Euro Truck Simulator 2", "euro-truck-sim-2", "Drive trucks across Europe.", "games", "https://cdn.eneba.com/ets2.jpg"},
		{"Microsoft Flight Sim 2024", "ms-flight-sim-2024", "Realistic flight simulation worldwide.", "games", "https://cdn.eneba.com/msfs-2024.jpg"},
		{"RimWorld", "rimworld", "Sci-fi colony management sim.", "games", "https://cdn.eneba.com/rimworld.jpg"},
		{"Kerbal Space Program 2", "ksp-2", "Build rockets and explore space.", "games", "https://cdn.eneba.com/ksp-2.jpg"},
		{"Civilization VII", "civ-7", "Build an empire to stand the test of time.", "games", "https://cdn.eneba.com/civ-7.jpg"},
		{"Age of Empires IV", "age-of-empires-4", "Real-time strategy through history.", "games", "https://cdn.eneba.com/aoe4.jpg"},
		{"Total War: Pharaoh", "total-war-pharaoh", "Command armies in ancient Egypt.", "games", "https://cdn.eneba.com/tw-pharaoh.jpg"},
		{"Warhammer 40K: Space Marine 2", "warhammer-40k-sm2", "Brutal third-person shooter.", "games", "https://cdn.eneba.com/wh40k-sm2.jpg"},
		{"Doom: The Dark Ages", "doom-dark-ages", "Rip and tear through medieval hellscapes.", "games", "https://cdn.eneba.com/doom-dark-ages.jpg"},
		{"Half-Life 3", "half-life-3", "The long-awaited conclusion.", "games", "https://cdn.eneba.com/hl3.jpg"},
		{"Silent Hill f", "silent-hill-f", "Survival horror in 1960s Japan.", "games", "https://cdn.eneba.com/silent-hill-f.jpg"},
		{"Resident Evil 9", "resident-evil-9", "Survival horror returns.", "games", "https://cdn.eneba.com/re9.jpg"},
		{"Alan Wake 2", "alan-wake-2", "Survival horror from Remedy.", "games", "https://cdn.eneba.com/alan-wake-2.jpg"},
		{"Dragon Age: Dreadwolf", "dragon-age-dreadwolf", "Epic fantasy RPG from BioWare.", "games", "https://cdn.eneba.com/dragon-age-dreadwolf.jpg"},
		{"Avowed", "avowed", "First-person fantasy RPG from Obsidian.", "games", "https://cdn.eneba.com/avowed.jpg"},
		{"Starfield", "starfield", "Bethesda's space exploration RPG.", "games", "https://cdn.eneba.com/starfield.jpg"},
		{"Skyrim Special Edition", "skyrim-se", "The Elder Scrolls V enhanced.", "games", "https://cdn.eneba.com/skyrim-se.jpg"},
		{"Fallout 4", "fallout-4", "Post-apocalyptic open-world RPG.", "games", "https://cdn.eneba.com/fallout-4.jpg"},
		{"Divinity Original Sin 2", "divinity-os-2", "Turn-based CRPG masterpiece.", "games", "https://cdn.eneba.com/divinity-os2.jpg"},
		{"Disco Elysium", "disco-elysium", "Detective RPG with deep dialogue.", "games", "https://cdn.eneba.com/disco-elysium.jpg"},
		{"Persona 5 Royal", "persona-5-royal", "Stylish JRPG about phantom thieves.", "games", "https://cdn.eneba.com/p5-royal.jpg"},
		{"Zelda: Tears of the Kingdom", "zelda-totk", "Open-air adventure in Hyrule.", "games", "https://cdn.eneba.com/zelda-totk.jpg"},
		{"Super Mario Wonder", "super-mario-wonder", "2D Mario platforming at its best.", "games", "https://cdn.eneba.com/mario-wonder.jpg"},
		{"Metroid Prime 4", "metroid-prime-4", "First-person sci-fi adventure.", "games", "https://cdn.eneba.com/metroid-prime-4.jpg"},
		{"Splatoon 3", "splatoon-3", "Ink-based multiplayer shooter.", "games", "https://cdn.eneba.com/splatoon-3.jpg"},
		{"Pokémon Legends Z-A", "pokemon-legends-za", "New Pokémon adventure in Lumiose City.", "games", "https://cdn.eneba.com/pokemon-za.jpg"},
		{"Fire Emblem Engage", "fe-engage", "Tactical RPG with emblem rings.", "games", "https://cdn.eneba.com/fe-engage.jpg"},
		{"Xenoblade Chronicles 3", "xenoblade-3", "Epic JRPG spanning two nations.", "games", "https://cdn.eneba.com/xenoblade-3.jpg"},
		{"Forza Motorsport", "forza-motorsport", "Realistic racing simulation.", "games", "https://cdn.eneba.com/forza-motorsport.jpg"},
		{"Halo Infinite", "halo-infinite", "The next Halo campaign and multiplayer.", "games", "https://cdn.eneba.com/halo-infinite.jpg"},
		{"Gears 6", "gears-6", "Third-person cover shooter.", "games", "https://cdn.eneba.com/gears-6.jpg"},
		{"Indiana Jones and the Great Circle", "indiana-jones-great-circle", "First-person adventure with Indy.", "games", "https://cdn.eneba.com/indiana-jones.jpg"},
		{"Hellblade II", "hellblade-2", "Dark Viking psychological thriller.", "games", "https://cdn.eneba.com/hellblade-2.jpg"},
		{"Sniper Elite 6", "sniper-elite-6", "Tactical stealth sniping.", "games", "https://cdn.eneba.com/sniper-elite-6.jpg"},
		{"Rainbow Six Siege", "r6-siege", "Tactical FPS operator-based shooter.", "games", "https://cdn.eneba.com/r6-siege.jpg"},
		// ── Gift Cards ──
		{"Steam Wallet £10", "steam-wallet-10", "£10 Steam wallet credit.", "gift-cards", "https://cdn.eneba.com/steam-gc.jpg"},
		{"Steam Wallet £25", "steam-wallet-25", "£25 Steam wallet credit.", "gift-cards", "https://cdn.eneba.com/steam-gc.jpg"},
		{"Steam Wallet £50", "steam-wallet-50", "£50 Steam wallet credit.", "gift-cards", "https://cdn.eneba.com/steam-gc.jpg"},
		{"Steam Wallet £100", "steam-wallet-100", "£100 Steam wallet credit.", "gift-cards", "https://cdn.eneba.com/steam-gc.jpg"},
		{"PSN Wallet £10", "psn-wallet-10", "£10 PlayStation Store credit.", "gift-cards", "https://cdn.eneba.com/psn-gc.jpg"},
		{"PSN Wallet £25", "psn-wallet-25", "£25 PlayStation Store credit.", "gift-cards", "https://cdn.eneba.com/psn-gc.jpg"},
		{"PSN Wallet £50", "psn-wallet-50", "£50 PlayStation Store credit.", "gift-cards", "https://cdn.eneba.com/psn-gc.jpg"},
		{"Xbox Gift Card £10", "xbox-gc-10", "£10 Xbox/Microsoft store credit.", "gift-cards", "https://cdn.eneba.com/xbox-gc.jpg"},
		{"Xbox Gift Card £50", "xbox-gc-50", "£50 Xbox/Microsoft store credit.", "gift-cards", "https://cdn.eneba.com/xbox-gc.jpg"},
		{"Nintendo eShop £10", "nintendo-eshop-10", "£10 Nintendo eShop credit.", "gift-cards", "https://cdn.eneba.com/nintendo-eshop.jpg"},
		{"Nintendo eShop £50", "nintendo-eshop-50", "£50 Nintendo eShop credit.", "gift-cards", "https://cdn.eneba.com/nintendo-eshop.jpg"},
		{"Google Play £10", "google-play-10", "£10 Google Play credit.", "gift-cards", "https://cdn.eneba.com/google-play.jpg"},
		{"Google Play £25", "google-play-25", "£25 Google Play credit.", "gift-cards", "https://cdn.eneba.com/google-play.jpg"},
		{"Apple Gift Card £10", "apple-gc-10", "£10 Apple/iTunes credit.", "gift-cards", "https://cdn.eneba.com/apple-gc.jpg"},
		{"Apple Gift Card £50", "apple-gc-50", "£50 Apple/iTunes credit.", "gift-cards", "https://cdn.eneba.com/apple-gc.jpg"},
		{"Razer Gold £10", "razer-gold-10", "£10 Razer Gold credit.", "gift-cards", "https://cdn.eneba.com/razer-gold.jpg"},
		{"Razer Gold £25", "razer-gold-25", "£25 Razer Gold credit.", "gift-cards", "https://cdn.eneba.com/razer-gold.jpg"},
		{"Amazon Gift Card £10", "amazon-gc-10", "£10 Amazon credit.", "gift-cards", "https://cdn.eneba.com/amazon-gc.jpg"},
		{"Amazon Gift Card £50", "amazon-gc-50", "£50 Amazon credit.", "gift-cards", "https://cdn.eneba.com/amazon-gc.jpg"},
		{"Netflix Gift Card £25", "netflix-gc-25", "£25 Netflix gift card.", "gift-cards", "https://cdn.eneba.com/netflix-gc.jpg"},
		{"Spotify Gift Card £30", "spotify-gc-30", "£30 Spotify Premium credit.", "gift-cards", "https://cdn.eneba.com/spotify-gc.jpg"},
		// ── Subscriptions (1/3/6/12 months) ──
		{"Xbox Game Pass Core 1mo", "xbox-gp-core-1", "1 month Xbox Game Pass Core.", "subscriptions", "https://cdn.eneba.com/xbox-gp.jpg"},
		{"Xbox Game Pass Core 3mo", "xbox-gp-core-3", "3 months Xbox Game Pass Core.", "subscriptions", "https://cdn.eneba.com/xbox-gp.jpg"},
		{"Xbox Game Pass Core 12mo", "xbox-gp-core-12", "12 months Xbox Game Pass Core.", "subscriptions", "https://cdn.eneba.com/xbox-gp.jpg"},
		{"Xbox Game Pass Ultimate 1mo", "xbox-gp-ultimate-1", "1 month Xbox Game Pass Ultimate.", "subscriptions", "https://cdn.eneba.com/xbox-gp.jpg"},
		{"Xbox Game Pass Ultimate 3mo", "xbox-gp-ultimate-3", "3 months Xbox Game Pass Ultimate.", "subscriptions", "https://cdn.eneba.com/xbox-gp.jpg"},
		{"PlayStation Plus Essential 1mo", "ps-plus-essential-1", "1 month PS Plus Essential.", "subscriptions", "https://cdn.eneba.com/ps-plus.jpg"},
		{"PlayStation Plus Essential 12mo", "ps-plus-essential-12", "12 months PS Plus Essential.", "subscriptions", "https://cdn.eneba.com/ps-plus.jpg"},
		{"PlayStation Plus Extra 1mo", "ps-plus-extra-1", "1 month PS Plus Extra.", "subscriptions", "https://cdn.eneba.com/ps-plus-extra.jpg"},
		{"PlayStation Plus Extra 3mo", "ps-plus-extra-3", "3 months PS Plus Extra.", "subscriptions", "https://cdn.eneba.com/ps-plus-extra.jpg"},
		{"PlayStation Plus Extra 12mo", "ps-plus-extra-12", "12 months PS Plus Extra.", "subscriptions", "https://cdn.eneba.com/ps-plus-extra.jpg"},
		{"Nintendo Switch Online 1mo", "nso-1", "1 month Nintendo Switch Online.", "subscriptions", "https://cdn.eneba.com/nso.jpg"},
		{"Nintendo Switch Online 12mo", "nso-12", "12 months Nintendo Switch Online.", "subscriptions", "https://cdn.eneba.com/nso.jpg"},
		{"Nintendo Switch Online + Expansion 12mo", "nso-expansion-12", "12 months NSO + Expansion Pack.", "subscriptions", "https://cdn.eneba.com/nso-expansion.jpg"},
		{"EA Play 1mo", "ea-play-1", "1 month EA Play.", "subscriptions", "https://cdn.eneba.com/ea-play.jpg"},
		{"EA Play 12mo", "ea-play-12", "12 months EA Play.", "subscriptions", "https://cdn.eneba.com/ea-play.jpg"},
		{"Ubisoft+ 1mo", "ubisoft-plus-1", "1 month Ubisoft+.", "subscriptions", "https://cdn.eneba.com/ubisoft-plus.jpg"},
		// ── DLC ──
		{"Elden Ring: Shadow of the Erdtree", "elden-ring-dlc", "Massive DLC expansion for Elden Ring.", "dlc", "https://cdn.eneba.com/elden-ring-dlc.jpg"},
		{"Cyberpunk 2077: Phantom Liberty", "cyberpunk-phantom-liberty", "Spy-thriller expansion for Cyberpunk 2077.", "dlc", "https://cdn.eneba.com/phantom-liberty.jpg"},
		{"The Witcher 3: Blood and Wine", "witcher-3-baw", "The final expansion for The Witcher 3.", "dlc", "https://cdn.eneba.com/witcher-3-baw.jpg"},
		{"Destiny 2: The Final Shape", "destiny-2-final-shape", "The finale of the Light and Darkness saga.", "dlc", "https://cdn.eneba.com/destiny-2-final-shape.jpg"},
		{"Borderlands 4", "borderlands-4", "New looter-shooter adventure.", "dlc", "https://cdn.eneba.com/borderlands-4.jpg"},
		{"The Sims 4: Lovestruck", "sims-4-lovestruck", "Romance-themed expansion pack.", "dlc", "https://cdn.eneba.com/sims-4-lovestruck.jpg"},
	}

	// Expanded regions and platforms
	regions := []string{"Global", "Europe", "US", "UK", "Turkey", "Argentina", "Latin America"}
	platforms := []string{"Steam", "Windows", "Mac", "Linux", "Xbox", "PSN", "Nintendo"}

	sellerIDs := make(map[string]int64)
	for _, slug := range []string{"gamekey-direct", "digital-store", "keyhub", "gamer-paradise"} {
		var id int64
		db.QueryRow("SELECT id FROM sellers WHERE slug = $1", slug).Scan(&id)
		sellerIDs[slug] = id
	}

	for _, p := range seedProducts {
		var catID int64
		db.QueryRow("SELECT id FROM categories WHERE slug = $1", p.catSlug).Scan(&catID)

		var prodID int64
		db.QueryRow(`INSERT INTO products (name, slug, description, category_id, image_url)
			VALUES ($1, $2, $3, $4, $5)
			ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
			RETURNING id`,
			p.name, p.slug, p.desc, catID, p.image).Scan(&prodID)

		// Determine base price from product type
		var basePrice float64
		if p.catSlug == "gift-cards" {
			// Extract face value from slug: steam-wallet-10 → 10, xbox-gc-50 → 50
			parts := strings.Split(p.slug, "-")
			last := parts[len(parts)-1]
			if val, err := strconv.ParseFloat(last, 64); err == nil {
				basePrice = val - 0.50 // gift cards sold at slight discount
			} else {
				basePrice = 25
			}
		} else if p.catSlug == "subscriptions" {
			// Monthly subs: extract month count from slug
			parts := strings.Split(p.slug, "-")
			last := parts[len(parts)-1]
			months, err := strconv.Atoi(last)
			if err != nil {
				months = 1
			}
			monthly := 9.99
			if strings.Contains(p.slug, "ultimate") {
				monthly = 14.99
			} else if strings.Contains(p.slug, "expansion") {
				monthly = 19.99
			} else if strings.Contains(p.slug, "extra") {
				monthly = 13.99
			} else if strings.Contains(p.slug, "essential") {
				monthly = 6.99
			} else if strings.Contains(p.slug, "ea-play") {
				monthly = 4.99
			} else if strings.Contains(p.slug, "ubisoft") {
				monthly = 17.99
			} else if strings.Contains(p.slug, "nso") {
				monthly = 3.99
			}
			// Discount for longer plans
			discount := 1.0
			if months >= 12 {
				discount = 0.6
			} else if months >= 3 {
				discount = 0.8
			}
			basePrice = monthly * float64(months) * discount
		} else if p.catSlug == "dlc" {
			basePrice = 9.99 + float64(prodID*3%30)
		} else {
			// Games: base price varies
			prices := []float64{59.99, 49.99, 39.99, 29.99, 19.99, 14.99, 9.99}
			basePrice = prices[int(prodID)%len(prices)]
		}

		// Create offers for each seller-region-platform combo
		for _, region := range regions {
			for pi, platform := range platforms {
				if pi > 3 && !strings.Contains(p.slug, "xbox") && !strings.Contains(p.slug, "psn") && !strings.Contains(p.slug, "ps-") && platform == "PSN" {
					continue // Only relevant platforms per product
				}
				if platform == "Nintendo" && !strings.Contains(p.slug, "zelda") && !strings.Contains(p.slug, "mario") && !strings.Contains(p.slug, "nso") && !strings.Contains(p.slug, "eshop") && !strings.Contains(p.slug, "metroid") && !strings.Contains(p.slug, "pokemon") && !strings.Contains(p.slug, "fe-") && !strings.Contains(p.slug, "xenoblade") && !strings.Contains(p.slug, "splatoon") {
					continue
				}
				sellerSlug := []string{"gamekey-direct", "digital-store", "keyhub", "gamer-paradise"}[int(prodID+int64(pi))%4]
				sellerID := sellerIDs[sellerSlug]
				price := basePrice + float64(pi*3%21) - 10.0
				if price < 0.99 {
					price = 0.99
				}
				stock := 5 + int(prodID*int64(pi+1))%60
				if _, err := db.Exec(`INSERT INTO offers (product_id, seller_id, price, region, platform, stock)
					VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING`,
					prodID, sellerID, fmt.Sprintf("%.2f", price), region, platform, stock); err != nil {}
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