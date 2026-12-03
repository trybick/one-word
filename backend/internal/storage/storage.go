package storage

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrTokenUsed     = errors.New("token already used")
	ErrTokenExpired  = errors.New("token expired")
)

type User struct {
	ID        string
	Email     string
	CreatedAt time.Time
}

type Attempt struct {
	ID          string
	UserID      string
	WordHanzi   string
	WordPinyin  string
	Score       float64
	Passed      bool
	AttemptedAt time.Time
}

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) CreateMagicToken(ctx context.Context, token, email string) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO magic_tokens (token, email) VALUES ($1, $2)",
		token, email,
	)
	return err
}

func (s *Store) UseMagicToken(ctx context.Context, token string, maxAge time.Duration) (string, error) {
	var email string
	var createdAt time.Time
	var used bool

	err := s.pool.QueryRow(ctx,
		"SELECT email, created_at, used FROM magic_tokens WHERE token = $1",
		token,
	).Scan(&email, &createdAt, &used)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}

	if used {
		return "", ErrTokenUsed
	}

	if time.Since(createdAt) > maxAge {
		return "", ErrTokenExpired
	}

	_, err = s.pool.Exec(ctx,
		"UPDATE magic_tokens SET used = TRUE WHERE token = $1",
		token,
	)
	if err != nil {
		return "", err
	}

	return email, nil
}

func (s *Store) GetOrCreateUser(ctx context.Context, email string) (*User, error) {
	var user User
	
	err := s.pool.QueryRow(ctx,
		"SELECT id, email, created_at FROM users WHERE email = $1",
		email,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)

	if err == nil {
		return &user, nil
	}

	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	err = s.pool.QueryRow(ctx,
		"INSERT INTO users (email) VALUES ($1) RETURNING id, email, created_at",
		email,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *Store) GetUserByID(ctx context.Context, userID string) (*User, error) {
	var user User
	
	err := s.pool.QueryRow(ctx,
		"SELECT id, email, created_at FROM users WHERE id = $1",
		userID,
	).Scan(&user.ID, &user.Email, &user.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (s *Store) RecordAttempt(ctx context.Context, userID, wordHanzi, wordPinyin string, score float64, passed bool) (*Attempt, error) {
	var attempt Attempt
	
	err := s.pool.QueryRow(ctx,
		`INSERT INTO attempts (user_id, word_hanzi, word_pinyin, score, passed)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, user_id, word_hanzi, word_pinyin, score, passed, attempted_at`,
		userID, wordHanzi, wordPinyin, score, passed,
	).Scan(&attempt.ID, &attempt.UserID, &attempt.WordHanzi, &attempt.WordPinyin,
		&attempt.Score, &attempt.Passed, &attempt.AttemptedAt)

	if err != nil {
		return nil, err
	}

	return &attempt, nil
}

func (s *Store) GetUserHistory(ctx context.Context, userID string, limit int) ([]Attempt, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, user_id, word_hanzi, word_pinyin, score, passed, attempted_at
		 FROM attempts
		 WHERE user_id = $1
		 ORDER BY attempted_at DESC
		 LIMIT $2`,
		userID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var attempts []Attempt
	for rows.Next() {
		var a Attempt
		err := rows.Scan(&a.ID, &a.UserID, &a.WordHanzi, &a.WordPinyin,
			&a.Score, &a.Passed, &a.AttemptedAt)
		if err != nil {
			return nil, err
		}
		attempts = append(attempts, a)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return attempts, nil
}
