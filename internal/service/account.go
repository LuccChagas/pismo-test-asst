package service

import (
	"context"
	"strings"

	"github.com/LuccChagas/pismo-code/internal/domain"
)

type AccountSvc struct {
	repo domain.AccountRepository
}

func NewAccountService(repo domain.AccountRepository) *AccountSvc {
	return &AccountSvc{repo: repo}
}

func (s *AccountSvc) Create(ctx context.Context, documentNumber string) (domain.Account, error) {
	documentNumber = strings.TrimSpace(documentNumber)
	if documentNumber == "" {
		return domain.Account{}, domain.ErrInvalidDocumentNumber
	}

	return s.repo.Create(ctx, documentNumber)
}

func (s *AccountSvc) GetByID(ctx context.Context, id int64) (domain.Account, error) {
	return s.repo.GetByID(ctx, id)
}
