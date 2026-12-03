package wallet

import (
	"errors"
	"testing"
)

func TestApplyTransfer(t *testing.T) {
	from := Account{ID: "from", BalancePaise: 1_000}
	to := Account{ID: "to", BalancePaise: 250}

	updatedFrom, updatedTo, err := applyTransfer(from, to, 400)
	if err != nil {
		t.Fatalf("applyTransfer() returned an unexpected error: %v", err)
	}

	if updatedFrom.BalancePaise != 600 {
		t.Fatalf("source balance = %d, want 600", updatedFrom.BalancePaise)
	}
	if updatedTo.BalancePaise != 650 {
		t.Fatalf("destination balance = %d, want 650", updatedTo.BalancePaise)
	}
}

func TestApplyTransferInsufficientFunds(t *testing.T) {
	from := Account{ID: "from", BalancePaise: 300}
	to := Account{ID: "to", BalancePaise: 250}

	_, _, err := applyTransfer(from, to, 400)
	if !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("applyTransfer() error = %v, want %v", err, ErrInsufficientFunds)
	}
	if from.BalancePaise != 300 || to.BalancePaise != 250 {
		t.Fatal("balances changed after a refused transfer")
	}
}
