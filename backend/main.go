package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oneword/backend/internal/api"
	"github.com/oneword/backend/internal/auth"
	"github.com/oneword/backend/internal/email"
	"github.com/oneword/backend/internal/storage"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	dbURL, err := required("DATABASE_URL")
	if err != nil {
		return err
	}
	linkBase, err := requiredURL("LINK_BASE_URL")
	if err != nil {
		return err
	}
	sender, err := newSender(os.Getenv("EMAIL_MODE"))
	if err != nil {
		return err
	}

	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	if err := storage.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	store := storage.New(pool)
	go cleanupLoop(ctx, store)

	srv := &http.Server{
		Addr:              ":" + envOr("PORT", "8080"),
		Handler:           api.NewServer(store, sender, linkBase).Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
	}
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Printf("listening on %s", srv.Addr)

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	}
}

func newSender(mode string) (email.Sender, error) {
	switch mode {
	case "dev":
		return email.Dev{}, nil
	default:
		return nil, errors.New(`EMAIL_MODE must be "dev" (the only sender implemented; it logs links and is for local use)`)
	}
}

func cleanupLoop(ctx context.Context, store *storage.Store) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		if err := store.DeleteExpired(ctx, auth.MagicLinkTTL); err != nil && ctx.Err() == nil {
			log.Printf("cleanup: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func required(key string) (string, error) {
	v := os.Getenv(key)
	if v == "" {
		return "", fmt.Errorf("%s is required", key)
	}
	return v, nil
}

func requiredURL(key string) (*url.URL, error) {
	v, err := required(key)
	if err != nil {
		return nil, err
	}
	u, err := url.Parse(v)
	if err != nil || u.Scheme == "" {
		return nil, fmt.Errorf("%s must be an absolute URL such as https://example.com/signin or oneword://signin", key)
	}
	return u, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
