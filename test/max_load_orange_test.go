package test

import (
	"net/http"
	"testing"
	"time"
)

func TestMaxLoadOrange(t *testing.T) {
	api := localWalletAPI(t)
	db := localWalletDB(t)
	id := seedWallet(t, db, 0)
	const valid = 800
	const invalid = 200

	start := time.Now()
	for i := range valid {
		got := api.post(t, paymentRequest{id, "DEPOSIT", 1}, http.StatusOK)
		checkPayment(t, got, id, "DONE", 1, float64(i), float64(i+1))
	}
	for range invalid {
		got := api.post(t, paymentRequest{id, "DEPOSIT", 0}, http.StatusOK)
		checkPayment(t, got, id, "REJECTED", 0, valid, valid)
	}
	elapsed := time.Since(start)

	api.checkBalance(t, id, valid)
	checkRPS(t, valid+invalid, elapsed)
}
