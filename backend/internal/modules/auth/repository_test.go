package auth

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/jerannn24/backend/tests"
)

func setupTestRepository(t *testing.T) *Repository {
	t.Helper()

	db := tests.SetupTestDB(t)

	_, err := db.Exec(`TRUNCATE TABLE sessions, users CASCADE`)
	if err != nil {
		t.Fatalf("failed to clean database: %v", err)
	}

	return NewRepository(db)
}

func TestFindUserByEmail(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Arrange: buat user terlebih dahulu
	email := "test@example.com"
	_, err := repo.CreateUser(ctx, email, "hashed_password")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	// Act
	user, err := repo.FindUserByEmail(ctx, email)

	// Assert
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if user == nil {
		t.Fatal("expected user, got nil")
	}

	if user.Email != email {
		t.Errorf("expected email %s, got %s", email, user.Email)
	}
}

func TestFindUserByEmailNotFound(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Act
	user, err := repo.FindUserByEmail(ctx, "notfound@example.com")

	// Assert
	if user != nil {
		t.Errorf("expected nil user, got: %+v", user)
	}

	if !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound, got: %v", err)
	}
}

func TestCreateUser(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	email := "test@example.com"
	passwordHash := "hashed_password"

	// Act
	user, err := repo.CreateUser(ctx, email, passwordHash)

	// Assert
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	if user.ID == "" {
		t.Error("expected user ID, got empty string")
	}

	if user.Email != email {
		t.Errorf("expected email %s, got %s", email, user.Email)
	}

	if user.PasswordHash != passwordHash {
		t.Errorf("expected password hash %s, got %s",
			passwordHash, user.PasswordHash)
	}
}

func TestCreateUserDuplicateEmail(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	email := "test@example.com"

	_, err := repo.CreateUser(ctx, email, "hash1")
	if err != nil {
		t.Fatalf("failed to create first user: %v", err)
	}

	// Act: create another user with the same email
	_, err = repo.CreateUser(ctx, email, "hash2")

	// Assert
	if err == nil {
		t.Fatal("expected duplicate email error, got nil")
	}
}

func TestCreateSession(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	user, err := repo.CreateUser(ctx, "test@example.com", "hashed_password")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	tokenHash := "test_token_hash"
	expiresAt := time.Now().Add(time.Hour)

	// Act
	err = repo.CreateSession(ctx, user.ID, tokenHash, expiresAt)

	// Assert
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	foundUserID, err := repo.FindValidSession(ctx, tokenHash)
	if err != nil {
		t.Fatalf("failed to find valid session: %v", err)
	}

	if foundUserID != user.ID {
		t.Errorf("expected user ID %s, got %s", user.ID, foundUserID)
	}
}

func TestCreateSessionInvalidUser(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// UUID valid secara format, tetapi tidak ada di tabel users.
	invalidUserID := "00000000-0000-0000-0000-000000000001"

	err := repo.CreateSession(
		ctx,
		invalidUserID,
		"test_token_hash",
		time.Now().Add(time.Hour),
	)

	if err == nil {
		t.Fatal("expected foreign key error, got nil")
	}
}

func TestInActivateSession(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	user, err := repo.CreateUser(ctx, "test@example.com", "hashed_password")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	tokenHash := "test_token_hash"

	err = repo.CreateSession(
		ctx,
		user.ID,
		tokenHash,
		time.Now().Add(time.Hour),
	)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	// Act
	err = repo.InActivateSession(ctx, tokenHash)

	// Assert
	if err != nil {
		t.Fatalf("failed to deactivate session: %v", err)
	}

	_, err = repo.FindValidSession(ctx, tokenHash)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}

func TestFindValidSessionExpired(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	user, err := repo.CreateUser(ctx, "test@example.com", "hashed_password")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	tokenHash := "expired_token_hash"

	err = repo.CreateSession(
		ctx,
		user.ID,
		tokenHash,
		time.Now().Add(-time.Hour),
	)
	if err != nil {
		t.Fatalf("failed to create expired session: %v", err)
	}

	// Act
	_, err = repo.FindValidSession(ctx, tokenHash)

	// Assert
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}

func TestFindValidSessionNotFound(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	// Act
	_, err := repo.FindValidSession(ctx, "unknown_token_hash")

	// Assert
	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}

func TestFindValidSessionInactive(t *testing.T) {
	repo := setupTestRepository(t)
	ctx := context.Background()

	user, err := repo.CreateUser(ctx, "test@example.com", "hashed_password")
	if err != nil {
		t.Fatalf("failed to create user: %v", err)
	}

	tokenHash := "inactive_token_hash"

	err = repo.CreateSession(
		ctx,
		user.ID,
		tokenHash,
		time.Now().Add(time.Hour),
	)
	if err != nil {
		t.Fatalf("failed to create session: %v", err)
	}

	err = repo.InActivateSession(ctx, tokenHash)
	if err != nil {
		t.Fatalf("failed to deactivate session: %v", err)
	}

	_, err = repo.FindValidSession(ctx, tokenHash)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got: %v", err)
	}
}
