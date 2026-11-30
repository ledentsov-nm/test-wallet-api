package model

import (
	"context"
	"database/sql"
	"encoding/json"
)

const (
	getWalletSQL = `SELECT id, amount FROM public.wallets WHERE id = $1`
	paySQL       = `CALL public.pay_proc($1, $2, $3, NULL)`
)

type Wallet struct {
	ID      string  `json:"walletId"`
	Balance float64 `json:"balance"`
}

type WalletsModel struct {
	DB *sql.DB
}

func (s WalletsModel) Get(ctx context.Context, id string) (Wallet, error) {
	var wallet Wallet
	err := s.DB.QueryRowContext(ctx, getWalletSQL, id).Scan(&wallet.ID, &wallet.Balance)
	return wallet, err
}

func (s WalletsModel) Deposit(ctx context.Context, id string, amount float64) (PaymentModel, error) {
	return s.pay(ctx, id, amount, amount > 0)
}

func (s WalletsModel) Withdraw(ctx context.Context, id string, amount float64) (PaymentModel, error) {
	return s.pay(ctx, id, -amount, amount > 0)
}

func (s WalletsModel) pay(ctx context.Context, id string, amount float64, amountValid bool) (PaymentModel, error) {
	var payment PaymentModel
	var result []byte
	err := s.DB.QueryRowContext(ctx, paySQL, id, amount, amountValid).Scan(&result)
	if err != nil {
		return payment, err
	}
	if result == nil {
		return payment, sql.ErrNoRows
	}
	err = json.Unmarshal(result, &payment)
	return payment, err
}
