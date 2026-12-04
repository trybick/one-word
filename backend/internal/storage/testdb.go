package storage

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// IsolatedDSN returns TEST_DATABASE_URL with search_path set to a schema
// unique to pkg so parallel go test packages do not share tables.
func IsolatedDSN(ctx context.Context, pkg string) (string, error) {
	base := os.Getenv("TEST_DATABASE_URL")
	if base == "" {
		return "", fmt.Errorf("TEST_DATABASE_URL is required")
	}
	schema, err := testSchema(pkg)
	if err != nil {
		return "", err
	}

	pool, err := pgxpool.New(ctx, base)
	if err != nil {
		return "", err
	}
	defer pool.Close()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, schema); err != nil {
		return "", err
	}
	if _, err := tx.Exec(ctx, `CREATE SCHEMA IF NOT EXISTS `+pgx.Identifier{schema}.Sanitize()); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func testSchema(pkg string) (string, error) {
	var b strings.Builder
	b.WriteString("gotest_")
	for _, r := range pkg {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		case r >= 'A' && r <= 'Z':
			b.WriteRune(r + ('a' - 'A'))
		default:
			return "", fmt.Errorf("test schema pkg %q", pkg)
		}
	}
	if b.Len() == len("gotest_") {
		return "", fmt.Errorf("test schema pkg %q", pkg)
	}
	return b.String(), nil
}
