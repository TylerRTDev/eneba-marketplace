package store

import (
	"database/sql"
	"fmt"
)

type HomepageBlock struct {
	Type    string        `json:"type"`
	Title   string        `json:"title"`
	Content interface{}   `json:"content"`
	Enabled bool          `json:"enabled"`
}

type BannerSlide struct {
	ImageURL string `json:"image_url"`
	Link     string `json:"link"`
	Title    string `json:"title"`
}

type HomepageStore struct {
	db *sql.DB
}

func NewHomepageStore(db *sql.DB) *HomepageStore {
	return &HomepageStore{db: db}
}

func (s *HomepageStore) GetBlocks() ([]HomepageBlock, error) {
	var blocks []HomepageBlock

	// Block 1: Banner slides
	bannerProducts, err := s.getFeaturedProducts()
	if err != nil {
		return nil, fmt.Errorf("banner products: %w", err)
	}
	var slides []BannerSlide
	for _, p := range bannerProducts {
		slides = append(slides, BannerSlide{
			ImageURL: p.ImageURL,
			Link:     "/products/" + p.Slug,
			Title:    p.Name,
		})
	}
	blocks = append(blocks, HomepageBlock{
		Type:    "banner",
		Title:   "Featured",
		Content: slides,
		Enabled: true,
	})

	// Block 2: Best sellers (most offers)
	bestSellers, err := s.getProductsByOffers(8)
	if err != nil {
		return nil, fmt.Errorf("best sellers: %w", err)
	}
	blocks = append(blocks, HomepageBlock{
		Type:    "product_list",
		Title:   "Best Sellers",
		Content: bestSellers,
		Enabled: true,
	})

	// Block 3: Deals (cheapest offers, min price < 10)
	deals, err := s.getDeals(8)
	if err != nil {
		return nil, fmt.Errorf("deals: %w", err)
	}
	blocks = append(blocks, HomepageBlock{
		Type:    "product_list",
		Title:   "Deals",
		Content: deals,
		Enabled: true,
	})

	// Block 4: Popular gift cards (category slug = "gift-cards")
	giftCards, err := s.getProductsByCategory("gift-cards", 8)
	if err != nil {
		return nil, fmt.Errorf("gift cards: %w", err)
	}
	blocks = append(blocks, HomepageBlock{
		Type:    "product_list",
		Title:   "Popular Gift Cards",
		Content: giftCards,
		Enabled: true,
	})

	// Block 5: Upcoming games (newest products)
	upcoming, err := s.getNewestProducts(8)
	if err != nil {
		return nil, fmt.Errorf("upcoming: %w", err)
	}
	blocks = append(blocks, HomepageBlock{
		Type:    "product_list",
		Title:   "Upcoming Games",
		Content: upcoming,
		Enabled: true,
	})

	return blocks, nil
}

func (s *HomepageStore) getFeaturedProducts() ([]Product, error) {
	rows, err := s.db.Query(`
		SELECT id, name, slug, description, category_id, image_url, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
		LIMIT 5
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProducts(rows)
}

func (s *HomepageStore) getProductsByOffers(limit int) ([]Product, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.slug, p.description, p.category_id, p.image_url, p.created_at, p.updated_at
		FROM products p
		JOIN offers o ON o.product_id = p.id
		GROUP BY p.id
		ORDER BY COUNT(o.id) DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProducts(rows)
}

func (s *HomepageStore) getDeals(limit int) ([]Product, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.slug, p.description, p.category_id, p.image_url, p.created_at, p.updated_at
		FROM products p
		JOIN offers o ON o.product_id = p.id
		GROUP BY p.id
		HAVING MIN(o.price) < 15
		ORDER BY MIN(o.price) ASC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProducts(rows)
}

func (s *HomepageStore) getProductsByCategory(categorySlug string, limit int) ([]Product, error) {
	rows, err := s.db.Query(`
		SELECT p.id, p.name, p.slug, p.description, p.category_id, p.image_url, p.created_at, p.updated_at
		FROM products p
		JOIN categories c ON c.id = p.category_id
		WHERE c.slug = $1
		ORDER BY p.created_at DESC
		LIMIT $2
	`, categorySlug, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProducts(rows)
}

func (s *HomepageStore) getNewestProducts(limit int) ([]Product, error) {
	rows, err := s.db.Query(`
		SELECT id, name, slug, description, category_id, image_url, created_at, updated_at
		FROM products
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanProducts(rows)
}

func scanProducts(rows *sql.Rows) ([]Product, error) {
	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.CategoryID, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, p)
	}
	if products == nil {
		products = []Product{}
	}
	return products, nil
}