package storage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/oneword/backend/internal/auth"
)

var ErrNotFound = errors.New("not found")

type User struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type Attempt struct {
	ID          string    `json:"id"`
	WordHanzi   string    `json:"word_hanzi"`
	WordPinyin  string    `json:"word_pinyin"`
	Score       float64   `json:"score"`
	Passed      bool      `json:"passed"`
	AttemptedAt time.Time `json:"attempted_at"`
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// IssueMagicToken stores the token hash unless the per-address or per-mailbox
// limits are hit. Unused tokens for the exact address are marked used so only
// the latest link works. Issuance is recorded on link_issuances, which outlives
// the 15-minute redemption token so the hourly cap survives cleanup.
//
// A bare address (email == mailbox) is limited only against that exact email,
// so tagged requests cannot spend its minute or hourly allowance. Tagged
// requests check the whole mailbox.
func (s *Store) IssueMagicToken(ctx context.Context, hash []byte, email, mailbox string) (bool, time.Duration, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, 0, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1::text))`, mailbox); err != nil {
		return false, 0, err
	}

	var recent bool
	if email == mailbox {
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM link_issuances
				WHERE email = $1 AND created_at > now() - make_interval(secs => $2)
			)`, email, auth.LinkRequestInterval.Seconds()).Scan(&recent)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM link_issuances
				WHERE mailbox = $1 AND created_at > now() - make_interval(secs => $2)
			)`, mailbox, auth.LinkRequestInterval.Seconds()).Scan(&recent)
	}
	if err != nil {
		return false, 0, err
	}
	if recent {
		return false, auth.LinkRequestInterval, nil
	}

	var n int
	if email == mailbox {
		err = tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM link_issuances
			WHERE email = $1 AND created_at > now() - make_interval(secs => $2)`,
			email, auth.LinkHourlyWindow.Seconds()).Scan(&n)
	} else {
		err = tx.QueryRow(ctx, `
			SELECT COUNT(*) FROM link_issuances
			WHERE mailbox = $1 AND created_at > now() - make_interval(secs => $2)`,
			mailbox, auth.LinkHourlyWindow.Seconds()).Scan(&n)
	}
	if err != nil {
		return false, 0, err
	}
	if n >= auth.LinkHourlyCap {
		return false, auth.LinkHourlyWindow, nil
	}

	if _, err := tx.Exec(ctx, `
		UPDATE magic_tokens SET used_at = now() WHERE email = $1 AND used_at IS NULL`, email); err != nil {
		return false, 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO magic_tokens (token_hash, email, mailbox) VALUES ($1, $2, $3)`, hash, email, mailbox); err != nil {
		return false, 0, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO link_issuances (email, mailbox) VALUES ($1, $2)`, email, mailbox); err != nil {
		return false, 0, err
	}
	return true, 0, tx.Commit(ctx)
}

// Login redeems a magic token and creates the user's session in one transaction.
// It returns ErrNotFound if the token is unknown, already used, or expired.
func (s *Store) Login(ctx context.Context, magicHash, sessionHash []byte, magicTTL, sessionTTL time.Duration) (User, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return User{}, err
	}
	defer tx.Rollback(ctx)

	var email string
	err = tx.QueryRow(ctx, `
		UPDATE magic_tokens SET used_at = now()
		WHERE token_hash = $1 AND used_at IS NULL AND created_at > now() - make_interval(secs => $2)
		RETURNING email`, magicHash, magicTTL.Seconds()).Scan(&email)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	if err != nil {
		return User{}, err
	}

	var u User
	err = tx.QueryRow(ctx, `
		INSERT INTO users (email) VALUES ($1)
		ON CONFLICT (email) DO UPDATE SET email = EXCLUDED.email
		RETURNING id, email, created_at`, email).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if err != nil {
		return User{}, err
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (token_hash, user_id, expires_at)
		VALUES ($1, $2, now() + make_interval(secs => $3))`, sessionHash, u.ID, sessionTTL.Seconds())
	if err != nil {
		return User{}, err
	}
	return u, tx.Commit(ctx)
}

// SessionUser returns the user owning an unexpired session, or ErrNotFound.
func (s *Store) SessionUser(ctx context.Context, hash []byte) (User, error) {
	var u User
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.email, u.created_at
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, hash).Scan(&u.ID, &u.Email, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, ErrNotFound
	}
	return u, err
}

func (s *Store) DeleteSession(ctx context.Context, hash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash = $1`, hash)
	return err
}

func (s *Store) RecordAttempt(ctx context.Context, userID, hanzi, pinyin string, score float64, passed bool) (Attempt, error) {
	var a Attempt
	err := s.pool.QueryRow(ctx, `
		INSERT INTO attempts (user_id, word_hanzi, word_pinyin, score, passed)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, word_hanzi, word_pinyin, score, passed, attempted_at`,
		userID, hanzi, pinyin, score, passed,
	).Scan(&a.ID, &a.WordHanzi, &a.WordPinyin, &a.Score, &a.Passed, &a.AttemptedAt)
	return a, err
}

func (s *Store) ListAttempts(ctx context.Context, userID string, limit int) ([]Attempt, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, word_hanzi, word_pinyin, score, passed, attempted_at
		FROM attempts WHERE user_id = $1
		ORDER BY attempted_at DESC LIMIT $2`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	attempts := []Attempt{}
	for rows.Next() {
		var a Attempt
		if err := rows.Scan(&a.ID, &a.WordHanzi, &a.WordPinyin, &a.Score, &a.Passed, &a.AttemptedAt); err != nil {
			return nil, err
		}
		attempts = append(attempts, a)
	}
	return attempts, rows.Err()
}

const deleteBatch = 10000

func deleteExpiredBatches(ctx context.Context, pool *pgxpool.Pool, q string, args ...any) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		tag, err := pool.Exec(ctx, q, args...)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
	}
}

// DeleteExpired removes redemption tokens older than magicTTL, issuance rows
// older than the hourly quota window, and expired sessions, in batches.
func (s *Store) DeleteExpired(ctx context.Context, magicTTL time.Duration) error {
	if err := deleteExpiredBatches(ctx, s.pool, `
			DELETE FROM magic_tokens
			WHERE ctid IN (
				SELECT ctid FROM magic_tokens
				WHERE created_at <= now() - make_interval(secs => $1)
				LIMIT $2
			)`, magicTTL.Seconds(), deleteBatch); err != nil {
		return err
	}
	if err := deleteExpiredBatches(ctx, s.pool, `
			DELETE FROM link_issuances
			WHERE ctid IN (
				SELECT ctid FROM link_issuances
				WHERE created_at <= now() - make_interval(secs => $1)
				LIMIT $2
			)`, auth.LinkHourlyWindow.Seconds(), deleteBatch); err != nil {
		return err
	}
	return deleteExpiredBatches(ctx, s.pool, `
			DELETE FROM sessions
			WHERE ctid IN (
				SELECT ctid FROM sessions
				WHERE expires_at <= now()
				LIMIT $1
			)`, deleteBatch)
}
