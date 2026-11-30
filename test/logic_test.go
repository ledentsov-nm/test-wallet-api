package test

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

type wallet struct {
	ID      string  `json:"walletId"`
	Balance float64 `json:"balance"`
}

type paymentRequest struct {
	WalletID string  `json:"valletId"`
	Type     string  `json:"operationType"`
	Amount   float64 `json:"amount"`
}

type payment struct {
	ID           string    `json:"id"`
	WalletID     string    `json:"walletId"`
	Amount       float64   `json:"amount"`
	Status       string    `json:"status"`
	BeforeAmount float64   `json:"beforeAmount"`
	AfterAmount  float64   `json:"afterAmount"`
	CreatedAt    time.Time `json:"createdAt"`
}

type walletAPI struct {
	baseURL string
	key     string
	client  *http.Client
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func localWalletAPI(t *testing.T) walletAPI {
	t.Helper()
	client := &http.Client{Timeout: 5 * time.Second}
	t.Cleanup(client.CloseIdleConnections)
	return walletAPI{
		baseURL: "http://" + net.JoinHostPort("localhost", envOr("PORT", "8080")),
		key:     envOr("API_KEY", "local-wallet-example-key"),
		client:  client,
	}
}

func localWalletDB(t *testing.T) *sql.DB {
	t.Helper()
	dsn := url.URL{
		Scheme: "postgres",
		User: url.UserPassword(
			envOr("POSTGRES_USER", "wallet"),
			envOr("POSTGRES_PASSWORD", "local-wallet-password"),
		),
		Host:     net.JoinHostPort("localhost", envOr("PGPORT", "5432")),
		Path:     "/" + envOr("POSTGRES_DB", "wallet"),
		RawQuery: "sslmode=disable&connect_timeout=5",
	}
	db, err := sql.Open("postgres", dsn.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func seedWallet(t *testing.T, db *sql.DB, balance float64) string {
	t.Helper()
	var id string
	err := db.QueryRowContext(t.Context(), `
		INSERT INTO wallets (id, amount) VALUES (gen_random_uuid(), $1) RETURNING id`, balance).Scan(&id)
	if err != nil {
		t.Fatalf("seed wallet: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.Exec(`DELETE FROM payments WHERE wallet = $1`, id); err != nil {
			t.Errorf("delete test payments: %v", err)
		}
		if _, err := db.Exec(`DELETE FROM wallets WHERE id = $1`, id); err != nil {
			t.Errorf("delete test wallet: %v", err)
		}
	})
	return id
}

func (api walletAPI) request(t *testing.T, method, path string, body []byte, status int, result any) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), method, api.baseURL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-API-Key", api.key)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := api.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	if resp.StatusCode != status {
		t.Fatalf("%s %s: HTTP %d, want %d, body %q", method, path, resp.StatusCode, status, data)
	}
	if result != nil {
		if err := json.Unmarshal(data, result); err != nil {
			t.Fatalf("decode response %q: %v", data, err)
		}
	}
}

func (api walletAPI) post(t *testing.T, operation paymentRequest, status int) payment {
	t.Helper()
	body, err := json.Marshal(operation)
	if err != nil {
		t.Fatal(err)
	}
	var got payment
	var result any
	if status == http.StatusOK {
		result = &got
	}
	api.request(t, http.MethodPost, "/api/v1/wallet", body, status, result)
	return got
}

func (api walletAPI) checkBalance(t *testing.T, id string, balance float64) {
	t.Helper()
	var got wallet
	api.request(t, http.MethodGet, "/api/v1/wallets/"+id, nil, http.StatusOK, &got)
	if want := (wallet{ID: id, Balance: balance}); got != want {
		t.Fatalf("wallet = %+v, want %+v", got, want)
	}
}

func checkPayment(t *testing.T, got payment, id, status string, amount, before, after float64) {
	t.Helper()
	if got.ID == "" || got.CreatedAt.IsZero() {
		t.Fatalf("payment is missing its ID or creation time: %+v", got)
	}
	if got.WalletID != id || got.Status != status || got.Amount != amount || got.BeforeAmount != before || got.AfterAmount != after {
		t.Fatalf("payment = %+v, want wallet %s, status %s, amount %g, balance %g → %g", got, id, status, amount, before, after)
	}
}

func TestWalletLogic(t *testing.T) {
	api := localWalletAPI(t)
	db := localWalletDB(t)
	id := seedWallet(t, db, 10.5)
	var missingID string
	if err := db.QueryRowContext(t.Context(), `SELECT gen_random_uuid()`).Scan(&missingID); err != nil {
		t.Fatal(err)
	}
	missingPath := "/api/v1/wallets/" + missingID
	api.checkBalance(t, id, 10.5)
	api.request(t, http.MethodGet, missingPath, nil, http.StatusNotFound, nil)

	for _, operation := range []string{"DEPOSIT", "WITHDRAW"} {
		t.Run(operation+" missing wallet", func(t *testing.T) {
			api.post(t, paymentRequest{missingID, operation, 1}, http.StatusBadRequest)
			api.request(t, http.MethodGet, missingPath, nil, http.StatusNotFound, nil)
			api.checkBalance(t, id, 10.5)
			var paymentExists bool
			if err := db.QueryRowContext(t.Context(), `SELECT EXISTS (SELECT 1 FROM payments WHERE wallet = $1)`, missingID).Scan(&paymentExists); err != nil {
				t.Fatal(err)
			}
			if paymentExists {
				t.Fatalf("payment saved for missing wallet %s", missingID)
			}
		})
	}

	for _, action := range []struct {
		name, operation, status              string
		amount, paymentAmount, before, after float64
	}{
		{"invalid deposit", "DEPOSIT", "REJECTED", -1, -1, 10.5, 10.5},
		{"invalid withdrawal", "WITHDRAW", "REJECTED", 0, 0, 10.5, 10.5},
		{"insufficient funds", "WITHDRAW", "REJECTED", 11, -11, 10.5, 10.5},
		{"deposit", "DEPOSIT", "DONE", 2.25, 2.25, 10.5, 12.75},
		{"withdrawal", "WITHDRAW", "DONE", 1.75, -1.75, 12.75, 11},
	} {
		t.Run(action.name, func(t *testing.T) {
			got := api.post(t, paymentRequest{id, action.operation, action.amount}, http.StatusOK)
			checkPayment(t, got, id, action.status, action.paymentAmount, action.before, action.after)
			api.checkBalance(t, id, action.after)
			var stored payment
			stored.ID = got.ID
			err := db.QueryRowContext(t.Context(), `
				SELECT wallet, status, amount, before_amount, after_amount, created_at FROM payments WHERE id = $1`, got.ID).
				Scan(&stored.WalletID, &stored.Status, &stored.Amount, &stored.BeforeAmount, &stored.AfterAmount, &stored.CreatedAt)
			if err != nil {
				t.Fatalf("read stored payment: %v", err)
			}
			checkPayment(t, stored, id, action.status, action.paymentAmount, action.before, action.after)
			if !stored.CreatedAt.Equal(got.CreatedAt) {
				t.Fatalf("createdAt = %v, stored %v", got.CreatedAt, stored.CreatedAt)
			}
		})
	}
}

func checkRPS(t *testing.T, count int, elapsed time.Duration) {
	t.Helper()
	rps := float64(count) / elapsed.Seconds()
	t.Logf("%d sequential requests in %s: %.2f RPS", count, elapsed, rps)
	if rps <= 1000 {
		t.Fatalf("%.2f RPS, want > 1000", rps)
	}
}
