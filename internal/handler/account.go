package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"github.com/LuccChagas/pismo-code/internal/domain"
)

type AccountHandler struct {
	svc domain.AccountService
}

func NewAccountHandler(svc domain.AccountService) *AccountHandler {
	return &AccountHandler{svc: svc}
}

type createAccountRequest struct {
	DocumentNumber string `json:"document_number"`
}

// CreateAccount godoc
// @Summary     Create a new account
// @Description Creates a new account with the given document number
// @Tags        accounts
// @Accept      json
// @Produce     json
// @Param       request body     createAccountRequest true "Account creation request"
// @Success     201     {object} domain.Account
// @Failure     400     {object} ErrorResponse
// @Failure     409     {object} ErrorResponse
// @Failure     500     {object} ErrorResponse
// @Router      /accounts [post]
func (h *AccountHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	account, err := h.svc.Create(r.Context(), req.DocumentNumber)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrInvalidDocumentNumber):
			respondError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, domain.ErrDuplicateDocument):
			respondError(w, http.StatusConflict, err.Error())
		default:
			respondError(w, http.StatusInternalServerError, "internal server error")
		}
		return
	}

	respondJSON(w, http.StatusCreated, account)
}

// GetByID godoc
// @Summary     Retrieve an account
// @Description Retrieves an existing account by its ID
// @Tags        accounts
// @Produce     json
// @Param       accountId path     int true "Account ID"
// @Success     200       {object} domain.Account
// @Failure     400       {object} ErrorResponse
// @Failure     404       {object} ErrorResponse
// @Failure     500       {object} ErrorResponse
// @Router      /accounts/{accountId} [get]
func (h *AccountHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "accountId")
	id, err := strconv.ParseInt(idParam, 10, 64)
	if err != nil || id <= 0 {
		respondError(w, http.StatusBadRequest, "invalid account ID")
		return
	}

	account, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrAccountNotFound) {
			respondError(w, http.StatusNotFound, err.Error())
			return
		}
		respondError(w, http.StatusInternalServerError, "internal server error")
		return
	}

	respondJSON(w, http.StatusOK, account)
}
