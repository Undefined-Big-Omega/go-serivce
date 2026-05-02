package handlers

import (
	"encoding/json"
	"net/http"

	"bank-api/internal/models"
	"bank-api/internal/services"
	"bank-api/pkg/apierr"

	"github.com/sirupsen/logrus"
)

type AuthHandler struct {
	authSvc *services.AuthService
	log     *logrus.Logger
}

func NewAuthHandler(authSvc *services.AuthService, log *logrus.Logger) *AuthHandler {
	return &AuthHandler{authSvc: authSvc, log: log}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	user, err := h.authSvc.Register(r.Context(), &req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	resp, err := h.authSvc.Login(r.Context(), &req)
	if err != nil {
		writeError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, resp)
}
