package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/tylerrtdev/eneba-marketplace/internal/middleware"
	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

type CartHandler struct {
	cartStore   *store.CartStore
	orderStore  *store.OrderStore
}

func NewCartHandler(db *sql.DB) *CartHandler {
	return &CartHandler{
		cartStore:  store.NewCartStore(db),
		orderStore: store.NewOrderStore(db),
	}
}

type addToCartRequest struct {
	OfferID int64 `json:"offer_id"`
}

func (h *CartHandler) AddItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req addToCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	item, err := h.cartStore.AddItem(userID, req.OfferID)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "not found") || strings.Contains(msg, "out of stock") {
			respondError(w, msg, http.StatusBadRequest)
			return
		}
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusCreated, item)
}

func (h *CartHandler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	itemID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, "invalid item id", http.StatusBadRequest)
		return
	}

	if err := h.cartStore.RemoveItem(userID, itemID); err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CartHandler) GetCart(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	items, err := h.cartStore.GetCart(userID)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Calculate total
	var total float64
	for _, item := range items {
		total += item.Price
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": total,
	})
}

// ── Checkout ──

func (h *CartHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	order, err := h.orderStore.Checkout(userID)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "empty") || strings.Contains(msg, "out of stock") {
			respondError(w, msg, http.StatusBadRequest)
			return
		}
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusCreated, order)
}

// ── Orders ──

func (h *CartHandler) ListOrders(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	orders, err := h.orderStore.ListOrders(userID)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, orders)
}

func (h *CartHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	currentUserID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	orderID, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		respondError(w, "invalid order id", http.StatusBadRequest)
		return
	}

	order, err := h.orderStore.GetOrder(orderID)
	if err != nil {
		respondError(w, "order not found", http.StatusNotFound)
		return
	}

	// Ownership check
	if order.UserID != currentUserID {
		respondError(w, "order not found", http.StatusNotFound)
		return
	}

	respondJSON(w, http.StatusOK, order)
}