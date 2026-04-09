package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/shopspring/decimal"

	"github.com/LuccChagas/pismo-code/internal/domain"
)

type TransactionHandler struct {
	svc domain.TransactionService
}

func NewTransactionHandler(svc domain.TransactionService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

type createTransactionRequest struct {
	AccountID       int64           `json:"account_id"`
	OperationTypeID int16           `json:"operation_type_id"`
	Amount          decimal.Decimal `json:"amount"`
}

// Create godoc
// @Summary     Create a new transaction
// @Description Creates a new transaction for the given account and operation type
// @Tags        transactions
// @Accept      json
// @Produce     json
// @Param       request body     createTransactionRequest true "Transaction creation request"
// @Success     201     {object} domain.Transaction
// @Failure     400     {object} ErrorResponse
// @Failure     404     {object} ErrorResponse
// @Failure     500     {object} ErrorResponse
// @Router      /transactions [post]
func (h *TransactionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createTransactionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	input := domain.CreateTransactionInput{
		AccountID:       req.AccountID,
		OperationTypeID: req.OperationTypeID,
		Amount:          req.Amount,
	}

	tx, err := h.svc.Create(r.Context(), input)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidAmount):
			respondError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrAccountNotFound):
			respondError(w, http.StatusNotFound, err.Error())
		case errors.Is(err, domain.ErrOperationTypeNotFound):
			respondError(w, http.StatusNotFound, err.Error())
		default:
			respondError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	respondJSON(w, http.StatusCreated, tx)
}
