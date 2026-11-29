package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/lib/pq"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("connect: %v", err)
	}
	defer db.Close()

	categories := []struct{ name, slug string }{
		{"Games", "games"},
		{"DLC", "dlc"},
		{"Gift Cards", "gift-cards"},
		{"E-money Prepaid", "e-money-prepaid"},
		{"Game Points", "game-points"},
		{"Subscriptions", "subscriptions"},
	}

	for _, c := range categories {
		_, err := db.Exec("INSERT INTO categories (name, slug) VALUES ($1, $2) ON CONFLICT (slug) DO NOTHING", c.name, c.slug)
		if err != nil {
			log.Printf("skip category %s: %v", c.slug, err)
		}
	}

	sellers := []struct{ name, slug string }{
		{"GameKey Direct", "gamekey-direct"},
		{"Digital Store", "digital-store"},
		{"KeyHub", "keyhub"},
		{"Gamer's Paradise", "gamers-paradise"},
	}

	sellerIDs := make(map[string]int64)
	for _, s := range sellers {
		var id int64
		err := db.QueryRow(
			"INSERT INTO sellers (name, slug) VALUES ($1, $2) ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name RETURNING id",
			s.name, s.slug,
		).Scan(&id)
		if err != nil {
			log.Printf("skip seller %s: %v", s.slug, err)
			continue
		}
		sellerIDs[s.slug] = id
	}

	products := []struct {
		name, slug, desc      string
		categorySlug, imageURL string
		regions, platforms     []string
	}{
		{"Minecraft: Java Edition", "minecraft-java-edition", "The original survival sandbox game.", "games", "https://via.placeholder.com/200x150?text=Minecraft", []string{"Global", "Europe", "US"}, []string{"Windows", "Mac", "Linux"}},
		{"Elden Ring", "elden-ring", "A fantasy action-RPG from FromSoftware.", "games", "https://via.placeholder.com/200x150?text=Elden+Ring", []string{"Global", "Europe"}, []string{"Steam"}},
		{"Stardew Valley", "stardew-valley", "Grow your farm and build a life.", "games", "https://via.placeholder.com/200x150?text=Stardew+Valley", []string{"Global"}, []string{"Windows", "Mac", "Linux"}},
		{"Cyberpunk 2077", "cyberpunk-2077", "An open-world action-adventure from CD Projekt Red.", "games", "https://via.placeholder.com/200x150?text=Cyberpunk+2077", []string{"Global", "Europe", "US"}, []string{"Steam", "GOG"}},
		{"Hollow Knight", "hollow-knight", "A hand-drawn metroidvania.", "games", "https://via.placeholder.com/200x150?text=Hollow+Knight", []string{"Global"}, []string{"Windows", "Mac", "Linux"}},
		{"The Witcher 3: Wild Hunt", "the-witcher-3", "A story-driven RPG of a monster hunter.", "games", "https://via.placeholder.com/200x150?text=Witcher+3", []string{"Global", "Europe"}, []string{"Steam", "GOG"}},
		{"Red Dead Redemption 2", "red-dead-redemption-2", "An epic tale of outlaw Arthur Morgan.", "games", "https://via.placeholder.com/200x150?text=RDR2", []string{"Global"}, []string{"Steam", "Rockstar"}},
		{"Baldur's Gate 3", "baldurs-gate-3", "A CRPG based on D&D 5th edition.", "games", "https://via.placeholder.com/200x150?text=BG3", []string{"Global"}, []string{"Steam", "GOG"}},
		{"Portal 2", "portal-2", "The award-winning puzzle-platformer.", "games", "https://via.placeholder.com/200x150?text=Portal+2", []string{"Global", "Europe"}, []string{"Windows", "Mac", "Linux"}},
		{"Hades", "hades", "Defy the god of death as you hack and slash.", "games", "https://via.placeholder.com/200x150?text=Hades", []string{"Global"}, []string{"Windows", "Mac"}},
	}

	productIDs := make(map[string]int64)
	for _, p := range products {
		var catID int64
		err := db.QueryRow("SELECT id FROM categories WHERE slug = $1", p.categorySlug).Scan(&catID)
		if err != nil {
			log.Printf("category not found %s: %v", p.categorySlug, err)
			continue
		}

		var prodID int64
		err = db.QueryRow(
			`INSERT INTO products (name, slug, description, category_id, image_url)
			 VALUES ($1, $2, $3, $4, $5)
			 ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name
			 RETURNING id`,
			p.name, p.slug, p.desc, catID, p.imageURL,
		).Scan(&prodID)
		if err != nil {
			log.Printf("skip product %s: %v", p.slug, err)
			continue
		}
		productIDs[p.slug] = prodID

		for _, sellerSlug := range []string{"gamekey-direct", "digital-store", "keyhub", "gamers-paradise"} {
			sellerID := sellerIDs[sellerSlug]
			for _, region := range p.regions {
				for _, platform := range p.platforms {
					price := 9.99 + float64(int(prodID)*3%41) + float64(int(sellerID)*2%10)/1.99
					stock := 5 + int(prodID*int64(sellerID))%50
					_, err := db.Exec(
						`INSERT INTO offers (product_id, seller_id, price, region, platform, stock)
						 VALUES ($1, $2, $3, $4, $5, $6)`,
						prodID, sellerID, fmt.Sprintf("%.2f", price), region, platform, stock,
					)
					if err != nil {
						log.Printf("skip offer for product %d seller %d: %v", prodID, sellerID, err)
					}
				}
			}
		}
	}

	fmt.Println("Seed data loaded successfully.")
}