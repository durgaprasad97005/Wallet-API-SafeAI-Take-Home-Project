package wallet

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	ErrAccountNotFound   = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
	ErrInvalidAmount     = errors.New("amount must be greater than zero")
	ErrSameAccount       = errors.New("source and destination accounts must differ")
)

type Repository struct {
	collection *mongo.Collection
}

func NewRepository(db *mongo.Database) *Repository {
	return &Repository{collection: db.Collection("accounts")}
}

func (r *Repository) CreateAccount(ctx context.Context) (Account, error) {
	now := time.Now().UTC()
	account := Account{
		ID:        primitive.NewObjectID().Hex(),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if _, err := r.collection.InsertOne(ctx, account); err != nil {
		return Account{}, fmt.Errorf("create account: %w", err)
	}
	return account, nil
}

func (r *Repository) Deposit(ctx context.Context, id string, amount int64) (Account, error) {
	if amount <= 0 {
		return Account{}, ErrInvalidAmount
	}

	var account Account
	err := r.collection.FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		bson.M{
			"$inc": bson.M{"balance": amount},
			"$set": bson.M{"updatedAt": time.Now().UTC()},
		},
		options.FindOneAndUpdate().SetReturnDocument(options.After),
	).Decode(&account)

	if errors.Is(err, mongo.ErrNoDocuments) {
		return Account{}, ErrAccountNotFound
	}
	if err != nil {
		return Account{}, fmt.Errorf("deposit: %w", err)
	}
	return account, nil
}

func (r *Repository) Balance(ctx context.Context, id string) (Account, error) {
	return r.findOne(ctx, id)
}

func (r *Repository) Transfer(ctx context.Context, fromID, toID string, amount int64) error {
	if amount <= 0 {
		return ErrInvalidAmount
	}
	if fromID == toID {
		return ErrSameAccount
	}

	session, err := r.collection.Database().Client().StartSession()
	if err != nil {
		return fmt.Errorf("start transfer session: %w", err)
	}
	defer session.EndSession(ctx)

	_, err = session.WithTransaction(ctx, func(sc mongo.SessionContext) (any, error) {
		from, err := r.findOne(sc, fromID)
		if err != nil {
			return nil, err
		}
		to, err := r.findOne(sc, toID)
		if err != nil {
			return nil, err
		}
		if _, _, err := applyTransfer(from, to, amount); err != nil {
			return nil, err
		}

		now := time.Now().UTC()
		if _, err := r.collection.UpdateOne(sc, bson.M{"_id": fromID}, bson.M{
			"$inc": bson.M{"balance": -amount},
			"$set": bson.M{"updatedAt": now},
		}); err != nil {
			return nil, fmt.Errorf("debit account: %w", err)
		}
		if _, err := r.collection.UpdateOne(sc, bson.M{"_id": toID}, bson.M{
			"$inc": bson.M{"balance": amount},
			"$set": bson.M{"updatedAt": now},
		}); err != nil {
			return nil, fmt.Errorf("credit account: %w", err)
		}
		return nil, nil
	})
	return err
}

func applyTransfer(from, to Account, amount int64) (Account, Account, error) {
	if amount <= 0 {
		return Account{}, Account{}, ErrInvalidAmount
	}
	if from.ID == to.ID {
		return Account{}, Account{}, ErrSameAccount
	}
	if from.BalancePaise < amount {
		return Account{}, Account{}, ErrInsufficientFunds
	}

	from.BalancePaise -= amount
	to.BalancePaise += amount
	return from, to, nil
}

func (r *Repository) findOne(ctx context.Context, id string) (Account, error) {
	var account Account
	if err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&account); err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return Account{}, ErrAccountNotFound
		}
		return Account{}, fmt.Errorf("find account: %w", err)
	}
	return account, nil
}
