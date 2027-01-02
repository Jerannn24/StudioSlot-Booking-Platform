package auth

import (
	"context"
	"encoding/hex"
	"errors"
	"testing"
)

func TestService_Register(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		expectedErr error
	}{
		{
			name:        "empty email",
			email:       "",
			password:    "password123",
			expectedErr: ErrInvalidInput,
		},
		{
			name:        "empty password",
			email:       "test@example.com",
			password:    "",
			expectedErr: ErrInvalidInput,
		},
		{
			name:        "weak password",
			email:       "test@example.com",
			password:    "1234567",
			expectedErr: ErrWeakPassword,
		},
		{
			name:     "successful registration",
			email:    "test@example.com",
			password: "password123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupTestRepository(t)
			service := NewService(repo)

			user, err := service.Register(
				context.Background(),
				tt.email,
				tt.password,
			)

			if tt.expectedErr != nil {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if user == nil {
				t.Fatal("expected user, got nil")
			}

			if user.Email != tt.email {
				t.Errorf("expected email %s, got %s", tt.email, user.Email)
			}

			if user.PasswordHash == tt.password {
				t.Error("password should be hashed, not stored as plaintext")
			}
		})
	}
}

func TestService_RegisterDuplicateEmail(t *testing.T) {
	repo := setupTestRepository(t)
	service := NewService(repo)

	ctx := context.Background()

	_, err := service.Register(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to register first user: %v", err)
	}

	_, err = service.Register(ctx, "test@example.com", "password123")

	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}

func TestService_Login(t *testing.T) {
	tests := []struct {
		name        string
		email       string
		password    string
		expectedErr error
	}{
		{
			name:        "user not found",
			email:       "unknown@example.com",
			password:    "password123",
			expectedErr: ErrInvalidCredentials,
		},
		{
			name:        "wrong password",
			email:       "test@example.com",
			password:    "wrongpassword",
			expectedErr: ErrInvalidCredentials,
		},
		{
			name:     "successful login",
			email:    "test@example.com",
			password: "password123",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := setupTestRepository(t)
			service := NewService(repo)

			ctx := context.Background()

			// Register a user for login tests.
			if tt.name != "user not found" {
				_, err := service.Register(
					ctx,
					"test@example.com",
					"password123",
				)

				if err != nil {
					t.Fatalf("failed to register user: %v", err)
				}
			}

			user, token, err := service.Login(
				ctx,
				tt.email,
				tt.password,
			)

			if tt.expectedErr != nil {
				if !errors.Is(err, tt.expectedErr) {
					t.Fatalf("expected error %v, got %v", tt.expectedErr, err)
				}

				if user != nil {
					t.Error("expected nil user")
				}

				if token != "" {
					t.Error("expected empty token")
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if user == nil {
				t.Fatal("expected user, got nil")
			}

			if user.Email != tt.email {
				t.Errorf("expected email %s, got %s", tt.email, user.Email)
			}

			// Token should be 32 random bytes encoded as hexadecimal.
			if len(token) != 64 {
				t.Fatalf("expected token length 64, got %d", len(token))
			}

			if _, err := hex.DecodeString(token); err != nil {
				t.Errorf("token is not valid hexadecimal: %v", err)
			}
		})
	}
}

func TestService_Logout(t *testing.T) {
	repo := setupTestRepository(t)
	service := NewService(repo)

	ctx := context.Background()

	_, err := service.Register(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to register user: %v", err)
	}

	_, token, err := service.Login(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to login: %v", err)
	}

	err = service.Logout(ctx, token)
	if err != nil {
		t.Fatalf("failed to logout: %v", err)
	}
}
