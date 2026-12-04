package main

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oneword/backend/internal/auth"
	"github.com/oneword/backend/internal/storage"
)

func requireDB(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL is required")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := storage.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return dsn
}

func childEnv(t *testing.T, dsn, port string) []string {
	t.Helper()
	env := os.Environ()
	env = append(env,
		"ONEWORD_TEST_CHILD=1",
		"DATABASE_URL="+dsn,
		"LINK_BASE_URL=https://app.test/signin",
		"EMAIL_MODE=dev",
		"PORT="+port,
	)
	return env
}

func runAsChild(t *testing.T) {
	if os.Getenv("ONEWORD_TEST_CHILD") != "1" {
		return
	}
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "run: %v\n", err)
		os.Exit(1)
	}
	os.Exit(0)
}

func TestRunListenErrorCancelsCleanup(t *testing.T) {
	runAsChild(t)
	dsn := requireDB(t)

	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := strconv.Itoa(ln.Addr().(*net.TCPAddr).Port)

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `LOCK TABLE magic_tokens IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	runCtx, cancelRun := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancelRun()
	cmd := exec.CommandContext(runCtx, os.Args[0], "-test.run=^TestRunListenErrorCancelsCleanup$")
	cmd.Env = childEnv(t, dsn, port)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	start := time.Now()
	err = cmd.Run()
	elapsed := time.Since(start)
	if elapsed > 2*time.Second {
		t.Fatalf("listen error waited %v for cleanup; stderr:\n%s", elapsed, stderr.Bytes())
	}
	if err == nil {
		t.Fatal("child started on an occupied port")
	}
	if !strings.Contains(stderr.String(), "address already in use") &&
		!strings.Contains(err.Error(), "exit status") {
		t.Fatalf("err=%v stderr=%s", err, stderr.Bytes())
	}
	if !strings.Contains(stderr.String(), "address already in use") {
		t.Fatalf("stderr %q, want address already in use", stderr.Bytes())
	}
}

func TestRunWiresTimeoutAndCleanup(t *testing.T) {
	runAsChild(t)
	dsn := requireDB(t)

	probe, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(probe.Addr().(*net.TCPAddr).Port)
	probe.Close()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	email := fmt.Sprintf("wire-%d@example.com", time.Now().UnixNano())
	var userID string
	if err := conn.QueryRow(ctx, `INSERT INTO users (email) VALUES ($1) RETURNING id`, email).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	expiredHash := auth.Hash("expired-wire-" + port)
	if _, err := conn.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, now() - interval '1 second')`, expiredHash, userID); err != nil {
		t.Fatal(err)
	}
	token, sessionHash, err := auth.NewToken()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, now() + interval '1 day')`, sessionHash, userID); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(os.Args[0], "-test.run=^TestRunWiresTimeoutAndCleanup$")
	cmd.Env = childEnv(t, dsn, port)
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Signal(syscall.SIGTERM)
		_, _ = cmd.Process.Wait()
	})

	base := "http://127.0.0.1:" + port
	deadline := time.Now().Add(5 * time.Second)
	for {
		resp, err := http.Get(base + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("child never became healthy")
		}
		time.Sleep(20 * time.Millisecond)
	}

	wait := time.Now().Add(3 * time.Second)
	for {
		var n int
		if err := conn.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE token_hash = $1`, expiredHash).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			break
		}
		if time.Now().After(wait) {
			t.Fatal("expired session was not cleaned; cleanupLoop not started?")
		}
		time.Sleep(50 * time.Millisecond)
	}

	lockConn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer lockConn.Close(ctx)
	lockTx, err := lockConn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer lockTx.Rollback(ctx)
	if _, err := lockTx.Exec(ctx, `LOCK TABLE sessions IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}

	req, err := http.NewRequest("GET", base+"/api/me", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	client := &http.Client{Timeout: 8 * time.Second}
	start := time.Now()
	resp, err := client.Do(req)
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("me: %v after %v (withTimeout missing?)", err, elapsed)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("me status %d body %s, want 500 from canceled query", resp.StatusCode, body)
	}
	if elapsed < 4*time.Second || elapsed > 7*time.Second {
		t.Fatalf("me took %v, want about 5s request timeout", elapsed)
	}
}
