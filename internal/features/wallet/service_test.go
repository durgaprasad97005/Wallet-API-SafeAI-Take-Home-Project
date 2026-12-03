package wallet

import (
	"context"
	"sync"
	"testing"
)

type testRepository struct {
	mu       sync.Mutex
	nextID   int
	accounts map[string]Account
}

func newTestRepository() *testRepository {
	return &testRepository{accounts: make(map[string]Account)}
}

func (r *testRepository) CreateAccount(context.Context) (Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	account := Account{ID: string(rune('0' + r.nextID))}
	r.accounts[account.ID] = account
	return account, nil
}

func (r *testRepository) Deposit(_ context.Context, id string, amount int64) (Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	account, ok := r.accounts[id]
	if !ok {
		return Account{}, ErrAccountNotFound
	}
	account.BalancePaise += amount
	r.accounts[id] = account
	return account, nil
}

func (r *testRepository) Transfer(_ context.Context, fromID, toID string, amount int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	from, fromOK := r.accounts[fromID]
	to, toOK := r.accounts[toID]
	if !fromOK || !toOK {
		return ErrAccountNotFound
	}
	if from.BalancePaise < amount {
		return ErrInsufficientFunds
	}
	from.BalancePaise -= amount
	to.BalancePaise += amount
	r.accounts[fromID], r.accounts[toID] = from, to
	return nil
}

func (r *testRepository) Balance(_ context.Context, id string) (Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	account, ok := r.accounts[id]
	if !ok {
		return Account{}, ErrAccountNotFound
	}
	return account, nil
}

func TestTransfer(t *testing.T) {
	service := NewService(newTestRepository())
	from, _ := service.CreateAccount()
	to, _ := service.CreateAccount()
	_, _ = service.Deposit(from.ID, 1000)

	if err := service.Transfer(from.ID, to.ID, 400); err != nil {
		t.Fatal(err)
	}

	fromBalance, _ := service.Balance(from.ID)
	toBalance, _ := service.Balance(to.ID)
	if fromBalance.BalancePaise != 600 || toBalance.BalancePaise != 400 {
		t.Fatalf("unexpected balances: from=%d to=%d", fromBalance.BalancePaise, toBalance.BalancePaise)
	}
}

func TestTransferRefusesInsufficientFunds(t *testing.T) {
	service := NewService(newTestRepository())
	from, _ := service.CreateAccount()
	to, _ := service.CreateAccount()
	_, _ = service.Deposit(from.ID, 100)

	if err := service.Transfer(from.ID, to.ID, 101); err != ErrInsufficientFunds {
		t.Fatalf("expected insufficient funds, got %v", err)
	}
}
