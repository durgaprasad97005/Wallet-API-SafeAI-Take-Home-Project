package wallet

import "time"

type Account struct {
	ID           string    `json:"id" bson:"_id"`
	BalancePaise int64     `json:"balance_paise" bson:"balance"`
	CreatedAt    time.Time `json:"created_at" bson:"createAt"`
	UpdatedAt    time.Time `json:"updated_at" bson:"updatedAt"`
}

type amountRequest struct {
	AmountPaise int64 `json:"amount_paise"`
}

type transferRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	AmountPaise   int64  `json:"amount_paise"`
}
