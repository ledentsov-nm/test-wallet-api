package model

import "time"

type CreatePaymentDTO struct {
	WalletID string  `json:"valletId"`
	Type     string  `json:"operationType"`
	Amount   float64 `json:"amount"`
}

type PaymentModel struct {
	ID           string    `json:"id"`
	WalletID     string    `json:"walletId"`
	Amount       float64   `json:"amount"`
	Status       string    `json:"status"`
	BeforeAmount float64   `json:"beforeAmount"`
	AfterAmount  float64   `json:"afterAmount"`
	CreatedAt    time.Time `json:"createdAt"`
}
