package handler

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/stripe/stripe-go/v79/webhook"
	"github.com/tylerrtdev/eneba-marketplace/internal/middleware"
	"github.com/tylerrtdev/eneba-marketplace/internal/service"
	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

type CartHandler struct {
	cartStore     *store.CartStore
	orderStore    *store.OrderStore
	stripeService *service.StripeService
}

func NewCartHandler(db *sql.DB) *CartHandler {
	return &CartHandler{
		cartStore:     store.NewCartStore(db),
		orderStore:    store.NewOrderStore(db),
		stripeService: service.NewStripeService(),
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
		if strings.Contains(msg, "not found") || strings.Contains(msg, "out of stock") || strings.Contains(msg, "Maximum") {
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
		total += item.Price * float64(item.Quantity)
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"items": items,
		"total": total,
	})
}

func (h *CartHandler) IncrementItem(w http.ResponseWriter, r *http.Request) {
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

	// Re-add to trigger increment logic
	// Get the offer_id from the cart item first
	cartItems, err := h.cartStore.GetCart(userID)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	var offerID int64
	for _, ci := range cartItems {
		if ci.ID == itemID {
			offerID = ci.OfferID
			break
		}
	}
	if offerID == 0 {
		respondError(w, "item not found", http.StatusNotFound)
		return
	}

	// Check limit
	qty, _ := h.cartStore.GetItemQuantity(userID, offerID)
	if qty >= 5 {
		respondError(w, "Maximum 5 items per product", http.StatusBadRequest)
		return
	}

	_, err = h.cartStore.AddItem(userID, offerID)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *CartHandler) DecrementItem(w http.ResponseWriter, r *http.Request) {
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

	if err := h.cartStore.DecrementItem(userID, itemID); err != nil {
		respondError(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// ── Stripe Checkout ──

func (h *CartHandler) Checkout(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	// Create order as pending
	order, err := h.orderStore.CreatePendingOrder(userID)
	if err != nil {
		msg := err.Error()
		if strings.Contains(msg, "empty") || strings.Contains(msg, "out of stock") {
			respondError(w, msg, http.StatusBadRequest)
			return
		}
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	successURL := fmt.Sprintf("%s/checkout/success?order_id=%d", getBaseURL(r), order.ID)
	cancelURL := fmt.Sprintf("%s/cart", getBaseURL(r))

	result, err := h.stripeService.CreateCheckoutSession(order.ID, order.Total, successURL, cancelURL)
	if err != nil {
		respondError(w, "payment service error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, result)
}

func (h *CartHandler) StripeWebhook(w http.ResponseWriter, r *http.Request) {
	const maxBodyBytes = int64(65536)
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)

	payload, err := io.ReadAll(r.Body)
	if err != nil {
		respondError(w, "read body", http.StatusBadRequest)
		return
	}

	sigHeader := r.Header.Get("Stripe-Signature")
	if sigHeader == "" {
		respondError(w, "missing stripe signature", http.StatusBadRequest)
		return
	}

	whsec := os.Getenv("STRIPE_WEBHOOK_SECRET")

	// The SDK pins API version 2024-06-20, but Stripe sends events with
	// 2025-05-28.basil (or later). Without IgnoreAPIVersionMismatch,
	// ConstructEvent rejects the event even though the signature is valid.
	// Signature and timestamp verification are still enforced.
	event, err := webhook.ConstructEventWithOptions(payload, sigHeader, whsec,
		webhook.ConstructEventOptions{IgnoreAPIVersionMismatch: true})
	if err != nil {
		respondError(w, "invalid signature", http.StatusBadRequest)
		return
	}

	if event.Type == "checkout.session.completed" {
		var session struct {
			ID       string            `json:"id"`
			Metadata map[string]string `json:"metadata"`
		}
		if err := json.Unmarshal(event.Data.Raw, &session); err != nil {
			respondError(w, "parse event", http.StatusBadRequest)
			return
		}

		orderIDStr := session.Metadata["order_id"]
		if orderIDStr == "" {
			respondError(w, "no order_id in metadata", http.StatusBadRequest)
			return
		}

		orderID, err := strconv.ParseInt(orderIDStr, 10, 64)
		if err != nil {
			respondError(w, "invalid order_id", http.StatusBadRequest)
			return
		}

		// Complete order: mark as paid, generate keys, clear cart
		if err := h.orderStore.CompleteOrder(orderID); err != nil {
			respondError(w, "complete order", http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"received": "true"})
}

func getBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return scheme + "://" + r.Host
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