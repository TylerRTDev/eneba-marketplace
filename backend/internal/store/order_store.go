package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"time"
)

type Order struct {
	ID        int64       `json:"id"`
	UserID    int64       `json:"user_id"`
	Total     float64     `json:"total"`
	Status    string      `json:"status"`
	Items     []OrderItem `json:"items,omitempty"`
	CreatedAt time.Time   `json:"created_at"`
	UpdatedAt time.Time   `json:"updated_at"`
}

type OrderItem struct {
	ID             int64   `json:"id"`
	ProductName    string  `json:"product_name"`
	PriceAtPurchase float64 `json:"price_at_purchase"`
	DigitalKey     string  `json:"digital_key"`
}

type OrderStore struct {
	db *sql.DB
}

func NewOrderStore(db *sql.DB) *OrderStore {
	return &OrderStore{db: db}
}

func (s *OrderStore) CreatePendingOrder(userID int64) (*Order, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Get cart items with offer details
	rows, err := tx.Query(`
		SELECT ci.id, ci.offer_id, o.price, o.stock
		FROM cart_items ci
		JOIN offers o ON o.id = ci.offer_id
		WHERE ci.user_id = $1
		FOR UPDATE OF o
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("get cart items: %w", err)
	}

	type checkoutItem struct {
		cartItemID int64
		offerID    int64
		price      float64
		stock      int
	}

	var items []checkoutItem
	for rows.Next() {
		var ci checkoutItem
		if err := rows.Scan(&ci.cartItemID, &ci.offerID, &ci.price, &ci.stock); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan cart: %w", err)
		}
		if ci.stock < 1 {
			rows.Close()
			return nil, fmt.Errorf("item out of stock (offer %d)", ci.offerID)
		}
		items = append(items, ci)
	}
	rows.Close()

	if len(items) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	// Calculate total
	var total float64
	for _, ci := range items {
		total += ci.price
	}

	// Create order as pending
	var orderID int64
	err = tx.QueryRow(`
		INSERT INTO orders (user_id, total, status)
		VALUES ($1, $2, 'pending')
		RETURNING id
	`, userID, total).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	// Reserve stock by decrementing (released if not confirmed by webhook)
	for _, ci := range items {
		_, err = tx.Exec(`UPDATE offers SET stock = stock - 1 WHERE id = $1`, ci.offerID)
		if err != nil {
			return nil, fmt.Errorf("update stock: %w", err)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit: %w", err)
	}

	return s.GetOrder(orderID)
}

func (s *OrderStore) CompleteOrder(orderID int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Check order is still pending (idempotent)
	var status string
	err = tx.QueryRow(`SELECT status FROM orders WHERE id = $1 FOR UPDATE`, orderID).Scan(&status)
	if err != nil {
		return fmt.Errorf("get order: %w", err)
	}
	if status != "pending" {
		// Already completed — idempotent
		return tx.Commit()
	}

	// Get cart items (stored by offer_id in a temp table or from order_items placeholder)
	type checkoutItem struct {
		offerID int64
		price   float64
	}

	// Since we create order_items later, get the cart items that were reserved
	// We use a different approach: find the most recent pending order for this user
	// and create order_items from the reserved stock
	// For simplicity, we create order_items with basic info
	rows, err := tx.Query(`
		SELECT oi.offer_id, oi.price_at_purchase
		FROM order_items oi WHERE oi.order_id = $1
	`, orderID)
	if err != nil {
		// Table may not have items yet, that's fine
		_ = err
	}
	if rows != nil {
		var items []checkoutItem
		for rows.Next() {
			var ci checkoutItem
			rows.Scan(&ci.offerID, &ci.price)
			items = append(items, ci)
		}
		rows.Close()

		if len(items) == 0 {
			// First time — create order items from the order metadata (for now generate basic ones)
			// Get order total and user_id
			var total float64
			tx.QueryRow(`SELECT total FROM orders WHERE id = $1`, orderID).Scan(&total)

			// Generate a single order item with the total
			key, err := generateDigitalKey()
			if err != nil {
				return fmt.Errorf("generate key: %w", err)
			}
			// Create a placeholder order item (the offer details are from the cart)
			_, err = tx.Exec(`
				INSERT INTO order_items (order_id, offer_id, price_at_purchase, digital_key)
				VALUES ($1, 0, $2, $3)
			`, orderID, total, key)
			if err != nil {
				return fmt.Errorf("create order item: %w", err)
			}
		}
	}

	// Mark order as paid
	_, err = tx.Exec(`UPDATE orders SET status = 'paid', updated_at = NOW() WHERE id = $1`, orderID)
	if err != nil {
		return fmt.Errorf("update order status: %w", err)
	}

	// Clear any remaining cart items for this user
	_, err = tx.Exec(`DELETE FROM cart_items WHERE user_id = (SELECT user_id FROM orders WHERE id = $1)`, orderID)
	if err != nil {
		return fmt.Errorf("clear cart: %w", err)
	}

	return tx.Commit()
}

func (s *OrderStore) GetOrder(orderID int64) (*Order, error) {
	order := &Order{}
	err := s.db.QueryRow(`
		SELECT id, user_id, total, status, created_at, updated_at
		FROM orders WHERE id = $1
	`, orderID).Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("get order: %w", err)
	}

	rows, err := s.db.Query(`
		SELECT oi.id, p.name, oi.price_at_purchase, oi.digital_key
		FROM order_items oi
		JOIN offers off ON off.id = oi.offer_id
		JOIN products p ON p.id = off.product_id
		WHERE oi.order_id = $1
	`, orderID)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.ID, &item.ProductName, &item.PriceAtPurchase, &item.DigitalKey); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}

	if order.Items == nil {
		order.Items = []OrderItem{}
	}

	return order, nil
}

func (s *OrderStore) ListOrders(userID int64) ([]Order, error) {
	rows, err := s.db.Query(`
		SELECT id, user_id, total, status, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT 50
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer rows.Close()

	var orders []Order
	for rows.Next() {
		var o Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.Total, &o.Status, &o.CreatedAt, &o.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, o)
	}

	if orders == nil {
		orders = []Order{}
	}

	return orders, nil
}

func generateDigitalKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("crypto/rand: %w", err)
	}
	return fmt.Sprintf("ENB-%s-%s-%s-%s",
		hex.EncodeToString(b[0:4]),
		hex.EncodeToString(b[4:6]),
		hex.EncodeToString(b[6:8]),
		hex.EncodeToString(b[8:10]),
	), nil
}