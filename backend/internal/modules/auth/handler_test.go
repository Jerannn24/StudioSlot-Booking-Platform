
package auth

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
)

func newTestHandler(t *testing.T) (*fiber.App, *Service) {
	t.Helper()

	repo := setupTestRepository(t)
	service := NewService(repo)
	handler := NewHandler(service)

	app := fiber.New()

	app.Post("/auth/register", handler.Register)
	app.Post("/auth/login", handler.Login)
	app.Post("/auth/logout", handler.Logout)

	return app, service
}

func performRequest(
	t *testing.T,
	app *fiber.App,
	method string,
	path string,
	body string,
	token string,
) *http.Response {
	t.Helper()

	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}

	return resp
}

// REGISTER

func TestHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
	}{
		{
			name:           "successful registration",
			body:           `{"email":"test@example.com","password":"password123"}`,
			expectedStatus: fiber.StatusCreated,
		},
		{
			name:           "empty email",
			body:           `{"email":"","password":"password123"}`,
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name:           "empty password",
			body:           `{"email":"test@example.com","password":""}`,
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name:           "weak password",
			body:           `{"email":"test@example.com","password":"1234567"}`,
			expectedStatus: fiber.StatusBadRequest,
		},
		{
			name:           "invalid JSON",
			body:           `{"email":`,
			expectedStatus: fiber.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, _ := newTestHandler(t)
			defer app.Shutdown()

			resp := performRequest(
				t,
				app,
				http.MethodPost,
				"/auth/register",
				tt.body,
				"",
			)
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedStatus,
					resp.StatusCode,
				)
			}
		})
	}
}

func TestHandler_RegisterDuplicateEmail(t *testing.T) {
	app, _ := newTestHandler(t)
	defer app.Shutdown()

	body := `{"email":"test@example.com","password":"password123"}`

	firstResponse := performRequest(
		t, app, http.MethodPost, "/auth/register", body, "",
	)
	firstResponse.Body.Close()

	if firstResponse.StatusCode != fiber.StatusCreated {
		t.Fatalf("expected first registration status 201, got %d", firstResponse.StatusCode)
	}

	secondResponse := performRequest(
		t, app, http.MethodPost, "/auth/register", body, "",
	)
	defer secondResponse.Body.Close()

	if secondResponse.StatusCode != fiber.StatusConflict {
		t.Errorf(
			"expected status 409, got %d",
			secondResponse.StatusCode,
		)
	}
}

// LOGIN

func TestHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		expectedStatus int
	}{
		{
			name:           "successful login",
			body:           `{"email":"test@example.com","password":"password123"}`,
			expectedStatus: fiber.StatusOK,
		},
		{
			name:           "wrong password",
			body:           `{"email":"test@example.com","password":"wrongpassword"}`,
			expectedStatus: fiber.StatusUnauthorized,
		},
		{
			name:           "user not found",
			body:           `{"email":"unknown@example.com","password":"password123"}`,
			expectedStatus: fiber.StatusUnauthorized,
		},
		{
			name:           "invalid JSON",
			body:           `{"email":`,
			expectedStatus: fiber.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, service := newTestHandler(t)
			defer app.Shutdown()

			// Prepare user for login tests.
			if tt.name != "user not found" && tt.name != "invalid JSON" {
				_, err := service.Register(
					context.Background(),
					"test@example.com",
					"password123",
				)

				if err != nil {
					t.Fatalf("failed to register test user: %v", err)
				}
			}

			resp := performRequest(
				t,
				app,
				http.MethodPost,
				"/auth/login",
				tt.body,
				"",
			)
			defer resp.Body.Close()

			if resp.StatusCode != tt.expectedStatus {
				t.Errorf(
					"expected status %d, got %d",
					tt.expectedStatus,
					resp.StatusCode,
				)
			}
		})
	}
}

// LOGOUT

func TestHandler_Logout(t *testing.T) {
	app, service := newTestHandler(t)
	defer app.Shutdown()

	ctx := context.Background()

	_, err := service.Register(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to register test user: %v", err)
	}

	_, token, err := service.Login(ctx, "test@example.com", "password123")
	if err != nil {
		t.Fatalf("failed to login test user: %v", err)
	}

	resp := performRequest(
		t,
		app,
		http.MethodPost,
		"/auth/logout",
		"",
		token,
	)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusOK {
		t.Errorf(
			"expected status 200, got %d",
			resp.StatusCode,
		)
	}
}

func TestHandler_LogoutWithoutToken(t *testing.T) {
	app, _ := newTestHandler(t)
	defer app.Shutdown()

	resp := performRequest(
		t,
		app,
		http.MethodPost,
		"/auth/logout",
		"",
		"",
	)
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf(
			"expected status 401, got %d",
			resp.StatusCode,
		)
	}
}

func TestHandler_LogoutInvalidAuthorizationHeader(t *testing.T) {
	app, _ := newTestHandler(t)
	defer app.Shutdown()

	req := httptest.NewRequest(
		http.MethodPost,
		"/auth/logout",
		nil,
	)
	req.Header.Set("Authorization", "Invalid token")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("failed to perform request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusUnauthorized {
		t.Errorf(
			"expected status 401, got %d",
			resp.StatusCode,
		)
	}
}
