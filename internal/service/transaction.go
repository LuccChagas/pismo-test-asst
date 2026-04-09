package service

import (
	"context"
	"time"

	"github.com/shopspring/decimal"

	"github.com/LuccChagas/pismo-code/internal/domain"
)

type TransactionSvc struct {
	txRepo   domain.TransactionRepository
	acctRepo domain.AccountRepository
	opRepo   domain.OperationTypeRepository
}

func NewTransactionService(
	txRepo domain.TransactionRepository,
	acctRepo domain.AccountRepository,
	opRepo domain.OperationTypeRepository,
) *TransactionSvc {
	return &TransactionSvc{
		txRepo:   txRepo,
		acctRepo: acctRepo,
		opRepo:   opRepo,
	}
}

func (s *TransactionSvc) Create(ctx context.Context, input domain.CreateTransactionInput) (domain.Transaction, error) {
	if input.Amount.LessThanOrEqual(decimal.Zero) {
		return domain.Transaction{}, domain.ErrInvalidAmount
	}

	if _, err := s.acctRepo.GetByID(ctx, input.AccountID); err != nil {
		return domain.Transaction{}, err
	}

	opType, err := s.opRepo.GetByID(ctx, int16(input.OperationTypeID))
	if err != nil {
		return domain.Transaction{}, err
	}

	amount := input.Amount
	if opType.IsDebit {
		amount = amount.Neg()
	}

	tx := domain.Transaction{
		AccountID:       input.AccountID,
		OperationTypeID: input.OperationTypeID,
		Amount:          amount,
		EventDate:       time.Now().UTC(),
	}

	return s.txRepo.Create(ctx, tx)
}
