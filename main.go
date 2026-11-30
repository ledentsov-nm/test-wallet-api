package main

import (
	"context"
	"database/sql"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	_ "github.com/lib/pq"

	"wallet/controller"
	"wallet/model"
	"wallet/view"
)

func main() {
	port, key := os.Getenv("PORT"), os.Getenv("API_KEY")
	if port == "" || key == "" {
		log.Fatal("PORT and API_KEY are required")
	}
	dbPort := os.Getenv("PGPORT")
	if dbPort == "" {
		log.Fatal("DB PORT environment variable is required")
	}
	logFile, err := os.OpenFile(filepath.Join(os.TempDir(), "wallet.log"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		log.Fatal(err)
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(logFile, nil)))
	slog.SetLogLoggerLevel(slog.LevelError)

	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(os.Getenv("POSTGRES_USER"), os.Getenv("POSTGRES_PASSWORD")),
		Host:     net.JoinHostPort(os.Getenv("PGHOST"), dbPort),
		Path:     "/" + os.Getenv("POSTGRES_DB"),
		RawQuery: "sslmode=disable",
	}
	db, err := sql.Open("postgres", dsn.String())
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(16)
	db.SetMaxIdleConns(16)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		log.Fatal(err)
	}
	handler := view.Handler(controller.Wallets{Store: model.WalletsModel{DB: db}}, key)
	server := http.Server{
		Addr: ":" + port,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			slog.Info("request", "method", r.Method, "path", r.URL.Path)
			handler.ServeHTTP(w, r)
		}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}
	log.Fatal(server.ListenAndServe())
}
