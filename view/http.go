package view

import (
	"crypto/sha256"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"wallet/controller"
	"wallet/model"
)

//go:embed swagger.html
var swaggerHTML []byte

//go:embed openapi.json
var openAPI []byte

func Handler(wallets controller.Wallets, key string) http.Handler {
	mux := http.NewServeMux()
	// TODO убрать авторизацию

	auth := sha256.Sum256([]byte(key))
	secure := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			supplied := r.Header.Get("X-API-Key")
			candidate := sha256.Sum256([]byte(supplied))
			if key == "" || subtle.ConstantTimeCompare(candidate[:], auth[:]) != 1 {
				http.Error(w, "invalid API key", http.StatusUnauthorized)
				return
			}
			next(w, r)
		}
	}
	mux.HandleFunc("POST /api/v1/wallet", secure(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		var operation model.CreatePaymentDTO
		if err != nil || json.Unmarshal(body, &operation) != nil {
			http.Error(w, "invalid request body", http.StatusBadRequest)
			return
		}
		payment, err := wallets.DoPayment(r.Context(), operation)
		switch {
		case err == nil:
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(payment)
		case errors.Is(err, controller.ErrInvalidOperation), errors.Is(err, controller.ErrWalletNotFound):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			slog.Error("create payment", "error", err)
			http.Error(w, "database error", http.StatusInternalServerError)
		}
	}))
	mux.HandleFunc("GET /api/v1/wallets/{id}", secure(func(w http.ResponseWriter, r *http.Request) {
		wallet, err := wallets.Get(r.Context(), r.PathValue("id"))
		writeWallet(w, wallet, err)
	}))
	// TODO спрятать сваггер под переменную в env
	mux.HandleFunc("GET /swagger/{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(swaggerHTML)
	})
	mux.HandleFunc("GET /swagger/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(openAPI)
	})
	return mux
}

func writeWallet(w http.ResponseWriter, wallet model.Wallet, err error) {
	switch {
	case err == nil:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(wallet)
	case errors.Is(err, controller.ErrInvalidOperation):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, controller.ErrWalletNotFound):
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		slog.Error("get wallet", "error", err)
		http.Error(w, "database error", http.StatusInternalServerError)
	}
}
