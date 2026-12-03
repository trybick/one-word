package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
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

const requestTimeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := parseConfig(os.Getenv)
	if err != nil {
		return err
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.databaseURL)
	if err != nil {
		return fmt.Errorf("DATABASE_URL: %w", err)
	}
	poolCfg.ConnConfig.RuntimeParams["statement_timeout"] = "5s"
	pool, err := pgxpool.NewWithConfig(context.Background(), poolCfg)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()
	if err := storage.Migrate(ctx, pool); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	store := storage.New(pool)
	go cleanupLoop(ctx, store)

	baseCtx, cancelBase := context.WithCancel(context.Background())
	defer cancelBase()

	srv := &http.Server{
		Addr:              ":" + cfg.port,
		Handler:           withTimeout(api.NewServer(store, cfg.sender, cfg.linkBase).Handler(), requestTimeout),
		BaseContext:       func(net.Listener) context.Context { return baseCtx },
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
		stop() // second SIGTERM/SIGINT uses the default action and kills the process
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := srv.Shutdown(shutdownCtx)
		cancelBase()
		return err
	}
}

type config struct {
	databaseURL string
	linkBase    *url.URL
	sender      email.Sender
	port        string
}

func parseConfig(getenv func(string) string) (config, error) {
	var c config
	c.databaseURL = getenv("DATABASE_URL")
	if c.databaseURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	raw := getenv("LINK_BASE_URL")
	if raw == "" {
		return c, errors.New("LINK_BASE_URL is required")
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" {
		return c, errors.New("LINK_BASE_URL must be an absolute URL")
	}
	c.linkBase = u
	c.sender, err = newSender(getenv("EMAIL_MODE"))
	if err != nil {
		return c, err
	}
	c.port = getenv("PORT")
	if c.port == "" {
		c.port = "8080"
	}
	return c, nil
}

func newSender(mode string) (email.Sender, error) {
	switch mode {
	case "dev":
		return email.Dev{}, nil
	default:
		return nil, errors.New(`EMAIL_MODE must be "dev" (the only sender implemented; it logs links and is for local use)`)
	}
}

func withTimeout(h http.Handler, d time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), d)
		defer cancel()
		h.ServeHTTP(w, r.WithContext(ctx))
	})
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
