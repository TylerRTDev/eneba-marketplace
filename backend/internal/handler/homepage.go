package handler

import (
	"database/sql"
	"net/http"

	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

type HomepageHandler struct {
	store *store.HomepageStore
}

func NewHomepageHandler(db *sql.DB) *HomepageHandler {
	return &HomepageHandler{
		store: store.NewHomepageStore(db),
	}
}

func (h *HomepageHandler) GetHomepage(w http.ResponseWriter, r *http.Request) {
	blocks, err := h.store.GetBlocks()
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, blocks)
}