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

type CreditHandler struct {
	creditSvc *services.CreditService
	log       *logrus.Logger
}

func NewCreditHandler(creditSvc *services.CreditService, log *logrus.Logger) *CreditHandler {
	return &CreditHandler{creditSvc: creditSvc, log: log}
}

func (h *CreditHandler) CreateCredit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req models.CreateCreditRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	credit, err := h.creditSvc.CreateCredit(r.Context(), &req, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, credit)
}

func (h *CreditHandler) GetUserCredits(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	credits, err := h.creditSvc.GetUserCredits(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	if credits == nil {
		credits = []*models.Credit{}
	}
	writeJSON(w, http.StatusOK, credits)
}

func (h *CreditHandler) GetSchedule(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	creditID, err := strconv.Atoi(mux.Vars(r)["creditId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	schedule, err := h.creditSvc.GetSchedule(r.Context(), creditID, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	if schedule == nil {
		schedule = []*models.PaymentSchedule{}
	}
	writeJSON(w, http.StatusOK, schedule)
}
