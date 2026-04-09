package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type Account struct {
	AccountID      int64     `json:"account_id"`
	DocumentNumber string    `json:"document_number"`
	CreatedAt      time.Time `json:"-"`
}

type OperationType struct {
	OperationTypeID int16  `json:"operation_type_id"`
	Description     string `json:"description"`
	IsDebit         bool   `json:"is_debit"`
}

type Transaction struct {
	TransactionID   int64           `json:"transaction_id"`
	AccountID       int64           `json:"account_id"`
	OperationTypeID int16           `json:"operation_type_id"`
	Amount          decimal.Decimal `json:"amount"`
	EventDate       time.Time       `json:"event_date"`
}
