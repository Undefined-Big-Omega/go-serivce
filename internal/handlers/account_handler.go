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

type AccountHandler struct {
	accountSvc *services.AccountService
	log        *logrus.Logger
}

func NewAccountHandler(accountSvc *services.AccountService, log *logrus.Logger) *AccountHandler {
	return &AccountHandler{accountSvc: accountSvc, log: log}
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req models.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	acc, err := h.accountSvc.CreateAccount(r.Context(), userID, req.Currency)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, acc)
}

func (h *AccountHandler) GetUserAccounts(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	accounts, err := h.accountSvc.GetUserAccounts(r.Context(), userID)
	if err != nil {
		writeError(w, err)
		return
	}
	if accounts == nil {
		accounts = []*models.Account{}
	}
	writeJSON(w, http.StatusOK, accounts)
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	acc, err := h.accountSvc.GetAccount(r.Context(), accountID, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (h *AccountHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	var req models.DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	acc, err := h.accountSvc.Deposit(r.Context(), accountID, userID, req.Amount)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (h *AccountHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	var req models.WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	acc, err := h.accountSvc.Withdraw(r.Context(), accountID, userID, req.Amount)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, acc)
}

func (h *AccountHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)

	var req models.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	if err := h.accountSvc.Transfer(r.Context(), &req, userID); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AccountHandler) GetTransactions(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value("userID").(int)
	accountID, err := strconv.Atoi(mux.Vars(r)["accountId"])
	if err != nil {
		writeError(w, apierr.ErrValidation)
		return
	}

	txs, err := h.accountSvc.GetTransactions(r.Context(), accountID, userID)
	if err != nil {
		writeError(w, err)
		return
	}
	if txs == nil {
		txs = []*models.Transaction{}
	}
	writeJSON(w, http.StatusOK, txs)
}
