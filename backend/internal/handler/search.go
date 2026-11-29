package handler

import (
	"database/sql"
	"net/http"

	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

type SearchHandler struct {
	store *store.SearchStore
}

func NewSearchHandler(db *sql.DB) *SearchHandler {
	return &SearchHandler{
		store: store.NewSearchStore(db),
	}
}

func (h *SearchHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	if q == "" {
		respondError(w, "query parameter 'q' is required", http.StatusBadRequest)
		return
	}

	results, err := h.store.Search(q, 20)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, results)
}