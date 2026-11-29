package store

import (
	"database/sql"
	"fmt"
	"strings"
)

type Product struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	CategoryID  *int64 `json:"category_id"`
	ImageURL    string `json:"image_url"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

type ProductWithOffers struct {
	Product
	Offers []Offer `json:"offers"`
}

type Offer struct {
	ID        int64   `json:"id"`
	SellerID  int64   `json:"seller_id"`
	SellerName string `json:"seller_name"`
	Price     float64 `json:"price"`
	Region    string  `json:"region"`
	Platform  string  `json:"platform"`
	Stock     int     `json:"stock"`
}

type Category struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Slug     string `json:"slug"`
	ParentID *int64 `json:"parent_id"`
}

type ProductFilter struct {
	Platform string
	Region   string
	Type     string // category slug
	MinPrice float64
	MaxPrice float64
	Sort     string
	Page     int
	PerPage  int
}

type PaginatedProducts struct {
	Products   []Product `json:"products"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	PerPage    int       `json:"per_page"`
	TotalPages int       `json:"total_pages"`
}

// ── Allowlist for sort params (prevents SQL injection) ──
var sortAllowlist = map[string]string{
	"price_asc":  "MIN(o.price) ASC",
	"price_desc": "MIN(o.price) DESC",
	"newest":     "p.created_at DESC",
	"popular":    "p.id ASC",   // placeholder; would use order count in production
	"name_asc":   "p.name ASC",
	"name_desc":  "p.name DESC",
}

type ProductStore struct {
	db *sql.DB
}

func NewProductStore(db *sql.DB) *ProductStore {
	return &ProductStore{db: db}
}

func (s *ProductStore) List(filter ProductFilter) (*PaginatedProducts, error) {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.PerPage < 1 || filter.PerPage > 100 {
		filter.PerPage = 20
	}

	// Sort clause from allowlist
	sortClause := "p.created_at DESC"
	if filter.Sort != "" {
		if mapped, ok := sortAllowlist[filter.Sort]; ok {
			sortClause = mapped
		}
	}

	var whereClauses []string
	var args []interface{}
	argIdx := 1

	if filter.Platform != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("o.platform = $%d", argIdx))
		args = append(args, filter.Platform)
		argIdx++
	}

	if filter.Region != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("o.region = $%d", argIdx))
		args = append(args, filter.Region)
		argIdx++
	}

	if filter.Type != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("c.slug = $%d", argIdx))
		args = append(args, filter.Type)
		argIdx++
	}

	if filter.MinPrice > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("o.price >= $%d", argIdx))
		args = append(args, filter.MinPrice)
		argIdx++
	}

	if filter.MaxPrice > 0 {
		whereClauses = append(whereClauses, fmt.Sprintf("o.price <= $%d", argIdx))
		args = append(args, filter.MaxPrice)
		argIdx++
	}

	whereSQL := ""
	if len(whereClauses) > 0 {
		whereSQL = "WHERE " + strings.Join(whereClauses, " AND ")
	}

	// Count query
	countQuery := fmt.Sprintf(`
		SELECT COUNT(DISTINCT p.id)
		FROM products p
		JOIN offers o ON o.product_id = p.id
		LEFT JOIN categories c ON c.id = p.category_id
		%s
	`, whereSQL)

	var total int
	if err := s.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, fmt.Errorf("count products: %w", err)
	}

	// List query
	offset := (filter.Page - 1) * filter.PerPage
	listQuery := fmt.Sprintf(`
		SELECT p.id, p.name, p.slug, p.description, p.category_id, p.image_url, p.created_at, p.updated_at
		FROM products p
		JOIN offers o ON o.product_id = p.id
		LEFT JOIN categories c ON c.id = p.category_id
		%s
		GROUP BY p.id
		ORDER BY %s
		LIMIT $%d OFFSET $%d
	`, whereSQL, sortClause, argIdx, argIdx+1)

	args = append(args, filter.PerPage, offset)

	rows, err := s.db.Query(listQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.CategoryID, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	if products == nil {
		products = []Product{}
	}

	totalPages := (total + filter.PerPage - 1) / filter.PerPage

	return &PaginatedProducts{
		Products:   products,
		Total:      total,
		Page:       filter.Page,
		PerPage:    filter.PerPage,
		TotalPages: totalPages,
	}, nil
}

func (s *ProductStore) GetBySlug(slug string) (*ProductWithOffers, error) {
	// Get product
	p := &Product{}
	err := s.db.QueryRow(`
		SELECT id, name, slug, description, category_id, image_url, created_at, updated_at
		FROM products WHERE slug = $1
	`, slug).Scan(&p.ID, &p.Name, &p.Slug, &p.Description, &p.CategoryID, &p.ImageURL, &p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("get product: %w", err)
	}

	// Get offers
	rows, err := s.db.Query(`
		SELECT o.id, o.seller_id, s.name, o.price, o.region, o.platform, o.stock
		FROM offers o
		JOIN sellers s ON s.id = o.seller_id
		WHERE o.product_id = $1
		ORDER BY o.price ASC
	`, p.ID)
	if err != nil {
		return nil, fmt.Errorf("get offers: %w", err)
	}
	defer rows.Close()

	var offers []Offer
	for rows.Next() {
		var o Offer
		if err := rows.Scan(&o.ID, &o.SellerID, &o.SellerName, &o.Price, &o.Region, &o.Platform, &o.Stock); err != nil {
			return nil, fmt.Errorf("scan offer: %w", err)
		}
		offers = append(offers, o)
	}

	if offers == nil {
		offers = []Offer{}
	}

	return &ProductWithOffers{
		Product: *p,
		Offers:  offers,
	}, nil
}

func (s *ProductStore) ListCategories() ([]Category, error) {
	rows, err := s.db.Query(`
		SELECT id, name, slug, parent_id FROM categories ORDER BY name
	`)
	if err != nil {
		return nil, fmt.Errorf("list categories: %w", err)
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.Slug, &c.ParentID); err != nil {
			return nil, fmt.Errorf("scan category: %w", err)
		}
		categories = append(categories, c)
	}

	if categories == nil {
		categories = []Category{}
	}

	return categories, nil
}

func (s *ProductStore) ListPlatforms() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT platform FROM offers ORDER BY platform`)
	if err != nil {
		return nil, fmt.Errorf("list platforms: %w", err)
	}
	defer rows.Close()

	var platforms []string
	for rows.Next() {
		var p string
		if err := rows.Scan(&p); err != nil {
			return nil, fmt.Errorf("scan platform: %w", err)
		}
		platforms = append(platforms, p)
	}
	return platforms, nil
}

func (s *ProductStore) ListRegions() ([]string, error) {
	rows, err := s.db.Query(`SELECT DISTINCT region FROM offers ORDER BY region`)
	if err != nil {
		return nil, fmt.Errorf("list regions: %w", err)
	}
	defer rows.Close()

	var regions []string
	for rows.Next() {
		var r string
		if err := rows.Scan(&r); err != nil {
			return nil, fmt.Errorf("scan region: %w", err)
		}
		regions = append(regions, r)
	}
	return regions, nil
}