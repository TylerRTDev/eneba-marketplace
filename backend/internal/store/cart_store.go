package store

import (
	"database/sql"
	"fmt"
)

type CartItem struct {
	ID          int64   `json:"id"`
	OfferID     int64   `json:"offer_id"`
	ProductID   int64   `json:"product_id"`
	ProductName string  `json:"product_name"`
	SellerName  string  `json:"seller_name"`
	Price       float64 `json:"price"`
	Platform    string  `json:"platform"`
	Region      string  `json:"region"`
	Quantity    int     `json:"quantity"`
}

type CartStore struct {
	db *sql.DB
}

func NewCartStore(db *sql.DB) *CartStore {
	return &CartStore{db: db}
}

func (s *CartStore) AddItem(userID, offerID int64) (*CartItem, error) {
	var stock int
	err := s.db.QueryRow(`SELECT stock FROM offers WHERE id = $1`, offerID).Scan(&stock)
	if err != nil {
		return nil, fmt.Errorf("offer not found")
	}
	if stock < 1 {
		return nil, fmt.Errorf("offer out of stock")
	}

	// Check current quantity before attempting to increment
	var curQty int
	s.db.QueryRow(`SELECT quantity FROM cart_items WHERE user_id = $1 AND offer_id = $2`, userID, offerID).Scan(&curQty)
	if curQty >= 5 {
		return nil, fmt.Errorf("Maximum 5 items per product")
	}

	var itemID int64
	err = s.db.QueryRow(`
		INSERT INTO cart_items (user_id, offer_id, quantity)
		VALUES ($1, $2, 1)
		ON CONFLICT (user_id, offer_id) DO UPDATE SET quantity =
		  cart_items.quantity + 1
		RETURNING id
	`, userID, offerID).Scan(&itemID)
	if err != nil {
		return nil, fmt.Errorf("add to cart: %w", err)
	}

	return s.getItem(itemID)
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
		SELECT ci.id, ci.offer_id, p.id, p.name, sel.name, o.price, o.platform, o.region, ci.quantity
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
		if err := rows.Scan(&ci.ID, &ci.OfferID, &ci.ProductID, &ci.ProductName, &ci.SellerName, &ci.Price, &ci.Platform, &ci.Region, &ci.Quantity); err != nil {
			return nil, fmt.Errorf("scan cart item: %w", err)
		}
		items = append(items, ci)
	}

	if items == nil {
		items = []CartItem{}
	}

	return items, nil
}

func (s *CartStore) ClearCart(userID int64) error {
	_, err := s.db.Exec(`DELETE FROM cart_items WHERE user_id = $1`, userID)
	return err
}

func (s *CartStore) getItem(itemID int64) (*CartItem, error) {
	var ci CartItem
	err := s.db.QueryRow(`
		SELECT ci.id, ci.offer_id, p.id, p.name, sel.name, o.price, o.platform, o.region, ci.quantity
		FROM cart_items ci
		JOIN offers o ON o.id = ci.offer_id
		JOIN products p ON p.id = o.product_id
		JOIN sellers sel ON sel.id = o.seller_id
		WHERE ci.id = $1
	`, itemID).Scan(&ci.ID, &ci.OfferID, &ci.ProductID, &ci.ProductName, &ci.SellerName, &ci.Price, &ci.Platform, &ci.Region, &ci.Quantity)
	if err != nil {
		return nil, fmt.Errorf("get cart item: %w", err)
	}
	return &ci, nil
}

func (s *CartStore) GetItemQuantity(userID, offerID int64) (int, error) {
	var qty int
	err := s.db.QueryRow(
		`SELECT COALESCE(quantity, 0) FROM cart_items WHERE user_id = $1 AND offer_id = $2`,
		userID, offerID,
	).Scan(&qty)
	if err != nil {
		return 0, nil
	}
	return qty, nil
}

func (s *CartStore) DecrementItem(userID, itemID int64) error {
	res, err := s.db.Exec(`
		UPDATE cart_items SET quantity = GREATEST(quantity - 1, 0)
		WHERE id = $1 AND user_id = $2 AND quantity > 1
	`, itemID, userID)
	if err != nil {
		return fmt.Errorf("decrement cart: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		_, err = s.db.Exec(`DELETE FROM cart_items WHERE id = $1 AND user_id = $2`, itemID, userID)
		return err
	}
	return nil
}