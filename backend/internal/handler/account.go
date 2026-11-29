package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/tylerrtdev/eneba-marketplace/internal/middleware"
	"github.com/tylerrtdev/eneba-marketplace/internal/service"
	"github.com/tylerrtdev/eneba-marketplace/internal/store"
)

type AccountHandler struct {
	userStore   *store.UserStore
	authService *service.AuthService
}

func NewAccountHandler(db *sql.DB) *AccountHandler {
	return &AccountHandler{
		userStore:   store.NewUserStore(db),
		authService: service.NewAuthService(),
	}
}

type passwordChangeRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

func (h *AccountHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r)
	if !ok {
		respondError(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req passwordChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.NewPassword) < 8 {
		respondError(w, "new password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	user, err := h.userStore.GetByID(userID)
	if err != nil {
		respondError(w, "user not found", http.StatusNotFound)
		return
	}

	if !h.authService.CheckPassword(req.CurrentPassword, user.PasswordHash) {
		respondError(w, "current password is incorrect", http.StatusUnauthorized)
		return
	}

	newHash, err := h.authService.HashPassword(req.NewPassword)
	if err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	// Update password in database
	if err := h.userStore.UpdatePassword(userID, newHash); err != nil {
		respondError(w, "internal error", http.StatusInternalServerError)
		return
	}

	respondJSON(w, http.StatusOK, map[string]string{"status": "password changed"})
}