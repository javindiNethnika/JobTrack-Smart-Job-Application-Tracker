package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEndpoint(t *testing.T) {
	router := New(nil, nil, "test-secret-at-least-thirty-two-characters").Router()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/health", nil))

	if response.Code != http.StatusOK {
		t.Fatalf("GET /health returned %d, want %d", response.Code, http.StatusOK)
	}
}

func TestProtectedEndpointsRequireAuthentication(t *testing.T) {
	router := New(nil, nil, "test-secret-at-least-thirty-two-characters").Router()
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/dashboard", nil))

	if response.Code != http.StatusUnauthorized {
		t.Fatalf("GET /api/dashboard returned %d, want %d", response.Code, http.StatusUnauthorized)
	}
}

func TestRegisterRejectsPasswordsBeyondBcryptLimit(t *testing.T) {
	router := New(nil, nil, "test-secret-at-least-thirty-two-characters").Router()
	body := `{"name":"Career Seeker","email":"person@example.com","password":"` + strings.Repeat("x", 73) + `"}`
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/auth/register", strings.NewReader(body)))

	if response.Code != http.StatusBadRequest {
		t.Fatalf("POST /api/auth/register returned %d, want %d", response.Code, http.StatusBadRequest)
	}
}
