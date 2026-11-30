package controller

import (
	"context"
	"database/sql"
	"errors"
	"regexp"

	"wallet/model"
)

var (
	ErrInvalidOperation = errors.New("invalid wallet ID or operation")
	ErrWalletNotFound   = errors.New("wallet not found")
	uuid                = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
)

type Wallets struct {
	Store model.WalletsModel
}

func (c Wallets) Get(ctx context.Context, id string) (model.Wallet, error) {
	if !uuid.MatchString(id) {
		return model.Wallet{}, ErrInvalidOperation
	}
	wallet, err := c.Store.Get(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Wallet{}, ErrWalletNotFound
	}
	return wallet, err
}

func (c Wallets) DoPayment(ctx context.Context, operation model.CreatePaymentDTO) (model.PaymentModel, error) {
	if !uuid.MatchString(operation.WalletID) {
		return model.PaymentModel{}, ErrInvalidOperation
	}
	var payment model.PaymentModel
	var err error
	switch operation.Type {
	case "DEPOSIT":
		payment, err = c.Store.Deposit(ctx, operation.WalletID, operation.Amount)
	case "WITHDRAW":
		payment, err = c.Store.Withdraw(ctx, operation.WalletID, operation.Amount)
	default:
		return model.PaymentModel{}, ErrInvalidOperation
	}
	if errors.Is(err, sql.ErrNoRows) {
		return model.PaymentModel{}, ErrWalletNotFound
	}
	return payment, err
}
