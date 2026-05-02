package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"bank-api/internal/models"
	"bank-api/internal/services"
	"bank-api/pkg/apierr"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type CardHandler struct {
	cardSvc *services.CardService
	log     *logrus.Logger
}

func NewCardHandler(cardSvc *services.CardService, log *logrus.Logger) *CardHandler {
	return &CardHandler{cardSvc: cardSvc, log: log}
}

func (h *CardHandler) IssueCard(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req models.CreateCardRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	card, err := h.cardSvc.IssueCard(r.Context(), &req, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, card)
}

func (h *CardHandler) GetCards(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	cards, err := h.cardSvc.GetCards(r.Context(), accountID, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	if cards == nil {
		cards = []*models.CardResponse{}
	}
	writeJSON(w, http.StatusOK, cards)
}

func (h *CardHandler) PayWithCard(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	cardID, err := strconv.Atoi(mux.Vars(r)["cardId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	var req models.CardPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	if err := h.cardSvc.PayWithCard(r.Context(), cardID, userID, req.Amount, req.Description); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
