package store

import (
	"database/sql"
	"fmt"
)

type SearchResult struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	ImageURL    string  `json:"image_url"`
	MinPrice    float64 `json:"min_price"`
	Platforms   string  `json:"platforms"`
	Similarity  float64 `json:"similarity"`
}

type SearchStore struct {
	db *sql.DB
}

func NewSearchStore(db *sql.DB) *SearchStore {
	return &SearchStore{db: db}
}

func (s *SearchStore) Search(query string, limit int) ([]SearchResult, error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}

	rows, err := s.db.Query(`
		SELECT
			p.id,
			p.name,
			p.slug,
			p.image_url,
			COALESCE(MIN(o.price), 0) AS min_price,
			COALESCE(string_agg(DISTINCT o.platform, ', '), '') AS platforms,
			greatest(
				similarity(p.name, $1),
				word_similarity(p.name, $1),
				strict_word_similarity(p.name, $1)
			) AS sim
		FROM products p
		LEFT JOIN offers o ON o.product_id = p.id
		WHERE
			p.name ILIKE '%' || $1 || '%'
			OR similarity(p.name, $1) > 0.1
			OR word_similarity(p.name, $1) > 0.1
		GROUP BY p.id
		ORDER BY sim DESC, p.name ASC
		LIMIT $2
	`, query, limit)
	if err != nil {
		return nil, fmt.Errorf("search: %w", err)
	}
	defer rows.Close()

	var results []SearchResult
	for rows.Next() {
		var r SearchResult
		if err := rows.Scan(&r.ID, &r.Name, &r.Slug, &r.ImageURL, &r.MinPrice, &r.Platforms, &r.Similarity); err != nil {
			return nil, fmt.Errorf("scan search result: %w", err)
		}
		results = append(results, r)
	}

	if results == nil {
		results = []SearchResult{}
	}

	return results, nil
}