package store

import (
	"database/sql"
	"fmt"
)

type CartItem struct {
	ID         int64   `json:"id"`
	OfferID    int64   `json:"offer_id"`
	ProductID  int64   `json:"product_id"`
	ProductName string `json:"product_name"`
	SellerName string `json:"seller_name"`
	Price      float64 `json:"price"`
	Platform   string  `json:"platform"`
	Region     string  `json:"region"`
}

type CartStore struct {
	db *sql.DB
}

func NewCartStore(db *sql.DB) *CartStore {
	return &CartStore{db: db}
}

func (s *CartStore) AddItem(userID, offerID int64) (*CartItem, error) {
	// Verify offer exists and has stock
	var stock int
	err := s.db.QueryRow(`SELECT stock FROM offers WHERE id = $1`, offerID).Scan(&stock)
	if err != nil {
		return nil, fmt.Errorf("offer not found")
	}
	if stock < 1 {
		return nil, fmt.Errorf("offer out of stock")
	}

	// Insert cart item (using offers table as cart — simplified)
	var item CartItem
	err = s.db.QueryRow(`
		INSERT INTO cart_items (user_id, offer_id)
		VALUES ($1, $2)
		ON CONFLICT (user_id, offer_id) DO NOTHING
		RETURNING id
	`, userID, offerID).Scan(&item.ID)
	if err != nil {
		return nil, fmt.Errorf("add to cart: %w", err)
	}

	// Fetch full item details
	return s.getItem(item.ID)
}

func (s *CartStore) RemoveItem(userID, itemID int64) error {
	res, err := s.db.Exec(
		`DELETE FROM cart_items WHERE id = $1 AND user_id = $2`,
		itemID, userID,
	)
	if err != nil {
		return fmt.Errorf("remove cart item: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return fmt.Errorf("cart item not found")
	}
	return nil
}

func (s *CartStore) GetCart(userID int64) ([]CartItem, error) {
	rows, err := s.db.Query(`
		SELECT ci.id, ci.offer_id, p.id, p.name, sel.name, o.price, o.platform, o.region
		FROM cart_items ci
		JOIN offers o ON o.id = ci.offer_id
		JOIN products p ON p.id = o.product_id
		JOIN sellers sel ON sel.id = o.seller_id
		WHERE ci.user_id = $1
		ORDER BY ci.created_at DESC
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("get cart: %w", err)
	}
	defer rows.Close()

	var items []CartItem
	for rows.Next() {
		var ci CartItem
		if err := rows.Scan(&ci.ID, &ci.OfferID, &ci.ProductID, &ci.ProductName, &ci.SellerName, &ci.Price, &ci.Platform, &ci.Region); err != nil {
			return nil, fmt.Errorf("scan cart item: %w", err)
		}
		items = append(items, ci)
	}

	if items == nil {
		items = []CartItem{}
	}

	return items, nil
}

func (s *CartStore) getItem(itemID int64) (*CartItem, error) {
	var ci CartItem
	err := s.db.QueryRow(`
		SELECT ci.id, ci.offer_id, p.id, p.name, sel.name, o.price, o.platform, o.region
		FROM cart_items ci
		JOIN offers o ON o.id = ci.offer_id
		JOIN products p ON p.id = o.product_id
		JOIN sellers sel ON sel.id = o.seller_id
		WHERE ci.id = $1
	`, itemID).Scan(&ci.ID, &ci.OfferID, &ci.ProductID, &ci.ProductName, &ci.SellerName, &ci.Price, &ci.Platform, &ci.Region)
	if err != nil {
		return nil, fmt.Errorf("get cart item: %w", err)
	}
	return &ci, nil
}

func (s *CartStore) ClearCart(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM cart_items WHERE user_id = $1`, userID)
	return err
}