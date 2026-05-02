package handlers

import (
	"net/http"
	"strconv"

	"bank-api/internal/services"
	"bank-api/pkg/apierr"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

type AnalyticsHandler struct {
	analyticsSvc *services.AnalyticsService
	log          *logrus.Logger
}

func NewAnalyticsHandler(analyticsSvc *services.AnalyticsService, log *logrus.Logger) *AnalyticsHandler {
	return &AnalyticsHandler{analyticsSvc: analyticsSvc, log: log}
}

func (h *AnalyticsHandler) GetMonthlyAnalytics(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	analytics, err := h.analyticsSvc.GetMonthlyAnalytics(r.Context(), accountID, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetCreditAnalytics(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	analytics, err := h.analyticsSvc.GetCreditAnalytics(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, analytics)
}

func (h *AnalyticsHandler) GetBalanceForecast(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	days := 30
	if d, err := strconv.Atoi(r.URL.Query().Get("days")); err == nil && d > 0 {
		days = d
	}

	forecast, err := h.analyticsSvc.GetBalanceForecast(r.Context(), accountID, userID, days)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, forecast)
}
