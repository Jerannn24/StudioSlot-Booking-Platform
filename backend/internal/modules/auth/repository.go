package auth

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

type User struct {
	ID           string `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"password_hash"`
}

func (r *Repository) FindUserByEmail(
	ctx context.Context,
	email string,
) (*User, error) {
	user := &User{}

	err := r.db.QueryRowContext(ctx, `
        SELECT id, email, password_hash
        FROM users
        WHERE email = LOWER($1)
    `, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *Repository) CreateSession(
	ctx context.Context,
	userID string,
	tokenHash string,
	expiresAt time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO sessions (user_id, token_hash, expires_at) 
		VALUES ($1, $2, $3)`, userID, tokenHash, expiresAt,
	)

	return err
}

func (r *Repository) InActivateSession(ctx context.Context, tokenHash string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE sessions 
		SET status = 'inactive' 
		WHERE token_hash = $1`, tokenHash)

	return err
}

func (r *Repository) FindValidSession(ctx context.Context, tokenHash string) (string, error) {
	var userID string

	err := r.db.QueryRowContext(ctx, `
		SELECT user_id 
		FROM sessions 
		WHERE token_hash = $1 
			AND status = 'active' 
			AND expires_at > NOW() `, tokenHash).Scan(&userID)

	if err != nil {
		return "", err
	}

	return userID, nil
}

func (r *Repository) CreateUser(ctx context.Context, email string, passwordHash string) (*User, error) {
	user := &User{}

	err := r.db.QueryRowContext(ctx, `
		INSERT INTO users (email, password_hash) 
		VALUES (LOWER($1), $2)
		RETURNING id, email, password_hash`, email, passwordHash).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
	)

	if err != nil {
		return nil, err
	}

	return user, nil
}
