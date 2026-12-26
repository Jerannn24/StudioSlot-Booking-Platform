package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
    ErrInvalidCredentials = errors.New("invalid credentials")
    ErrUserNotFound      = errors.New("user not found")
    ErrWeakPassword      = errors.New("password must be at least 8 characters long")
    ErrEmailAlreadyExists = errors.New("email already exists")
    ErrInvalidInput      = errors.New("invalid input")
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Login(
	ctx context.Context,
	email string,
	password string,
) (*User, string, error) {

	user, err := s.repo.FindUserByEmail(ctx, email)

	if err != nil {
		return nil, "", ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}

	randomBytes := make([]byte, 32)

	if _, err := rand.Read(randomBytes); err != nil {
		return nil, "", err
	}

	token := hex.EncodeToString(randomBytes)

	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	expiresAt := time.Now().Add(24 * time.Hour)

	err = s.repo.CreateSession(ctx, user.ID, tokenHash, expiresAt)

	if err != nil {
		return nil, "", err
	}

	return user, token, nil
}

func (s *Service) Register(
	ctx context.Context,
	email string,
	password string,
) (*User, error) {
	if email == "" || password == "" {
		return nil, ErrInvalidInput
	}

	existingUser, err := s.repo.FindUserByEmail(ctx, email)

	if err == nil && existingUser != nil {
		return nil, ErrEmailAlreadyExists
	}

	if err != nil && !errors.Is(err, ErrUserNotFound) {
		return nil, err
	}

	if len(password) < 8 {
		return nil, ErrWeakPassword
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.CreateUser(ctx, email, string(passwordHash))
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	hash := sha256.Sum256([]byte(token))
	tokenHash := hex.EncodeToString(hash[:])

	return s.repo.InActivateSession(ctx, tokenHash)
}
