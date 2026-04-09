package domain

import "errors"

var (
	ErrAccountNotFound       = errors.New("account not found")
	ErrOperationTypeNotFound = errors.New("operation type not found")
	ErrDuplicateDocument     = errors.New("document number already exists")
	ErrInvalidAmount         = errors.New("amount must be greater than zero")
	ErrInvalidDocumentNumber = errors.New("document number is required")
)
