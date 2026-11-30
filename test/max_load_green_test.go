package test

import (
	"net/http"
	"testing"
	"time"
)

func TestMaxLoadGreen(t *testing.T) {
	api := localWalletAPI(t)
	db := localWalletDB(t)
	ids := []string{seedWallet(t, db, 0), seedWallet(t, db, 0)}
	const requestsPerWallet = 1000

	start := time.Now()
	for _, id := range ids {
		for i := range requestsPerWallet {
			got := api.post(t, paymentRequest{id, "DEPOSIT", 1}, http.StatusOK)
			checkPayment(t, got, id, "DONE", 1, float64(i), float64(i+1))
		}
	}
	elapsed := time.Since(start)

	for _, id := range ids {
		api.checkBalance(t, id, requestsPerWallet)
	}
	checkRPS(t, len(ids)*requestsPerWallet, elapsed)
}
