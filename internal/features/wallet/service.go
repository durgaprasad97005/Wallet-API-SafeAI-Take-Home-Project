package wallet

import (
	"context"
	"time"
)

type Service struct {
	repository WalletRepository
}

type WalletRepository interface {
	CreateAccount(context.Context) (Account, error)
	Deposit(context.Context, string, int64) (Account, error)
	Transfer(context.Context, string, string, int64) error
	Balance(context.Context, string) (Account, error)
}

func NewService(repository WalletRepository) *Service {
	return &Service{repository: repository}
}

func (s *Service) CreateAccount() (Account, error) {
	ctx, cancel := operationContext()
	defer cancel()
	return s.repository.CreateAccount(ctx)
}

func (s *Service) Deposit(id string, amount int64) (Account, error) {
	ctx, cancel := operationContext()
	defer cancel()
	return s.repository.Deposit(ctx, id, amount)
}

func (s *Service) Transfer(fromID, toID string, amount int64) error {
	ctx, cancel := operationContext()
	defer cancel()
	return s.repository.Transfer(ctx, fromID, toID, amount)
}

func (s *Service) Balance(id string) (Account, error) {
	ctx, cancel := operationContext()
	defer cancel()
	return s.repository.Balance(ctx, id)
}

func operationContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 10*time.Second)
}
