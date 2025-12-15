package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	autom8yauth "github.com/autom8y/autom8y-auth-go"
)

func TestGetUserClaims(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Email:      "test@example.com",
		BusinessID: "biz-123",
	}

	ctx := context.WithValue(context.Background(), ClaimsKey, claims)

	got := GetUserClaims(ctx)
	if got == nil {
		t.Fatal("GetUserClaims returned nil")
	}
	if got.Email != "test@example.com" {
		t.Errorf("Email = %v, want %v", got.Email, "test@example.com")
	}
	if got.BusinessID != "biz-123" {
		t.Errorf("BusinessID = %v, want %v", got.BusinessID, "biz-123")
	}
}

func TestGetUserClaims_NotPresent(t *testing.T) {
	ctx := context.Background()

	got := GetUserClaims(ctx)
	if got != nil {
		t.Errorf("GetUserClaims should return nil when no claims present, got %v", got)
	}
}

func TestGetUserID(t *testing.T) {
	ctx := context.WithValue(context.Background(), UserIDKey, "user-123")

	got := GetUserID(ctx)
	if got != "user-123" {
		t.Errorf("GetUserID = %v, want %v", got, "user-123")
	}
}

func TestGetUserID_NotPresent(t *testing.T) {
	ctx := context.Background()

	got := GetUserID(ctx)
	if got != "" {
		t.Errorf("GetUserID should return empty string when not present, got %v", got)
	}
}

func TestGetBusinessID(t *testing.T) {
	ctx := context.WithValue(context.Background(), BusinessIDKey, "biz-456")

	got := GetBusinessID(ctx)
	if got != "biz-456" {
		t.Errorf("GetBusinessID = %v, want %v", got, "biz-456")
	}
}

func TestGetBusinessID_NotPresent(t *testing.T) {
	ctx := context.Background()

	got := GetBusinessID(ctx)
	if got != "" {
		t.Errorf("GetBusinessID should return empty string when not present, got %v", got)
	}
}

func TestDefaultErrorHandler(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	err := autom8yauth.ErrMissingToken

	defaultErrorHandler(w, r, err)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusUnauthorized)
	}

	if w.Header().Get("Content-Type") != "application/json" {
		t.Errorf("Content-Type = %v, want application/json", w.Header().Get("Content-Type"))
	}

	body := w.Body.String()
	if body == "" {
		t.Error("response body should not be empty")
	}
}

func TestRequirePermission_NoClaims(t *testing.T) {
	handler := RequirePermission("test:permission")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusUnauthorized)
	}
}

func TestRequirePermission_HasPermission(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Permissions: []string{"test:permission", "other:permission"},
	}

	handler := RequirePermission("test:permission")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequirePermission_MissingPermission(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Permissions: []string{"other:permission"},
	}

	handler := RequirePermission("test:permission")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestRequireRole_NoClaims(t *testing.T) {
	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusUnauthorized)
	}
}

func TestRequireRole_HasRole(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Roles: []string{"admin", "analyst"},
	}

	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequireRole_MissingRole(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Roles: []string{"analyst"},
	}

	handler := RequireRole("admin")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestRequireAnyPermission_HasOne(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Permissions: []string{"read:data"},
	}

	handler := RequireAnyPermission("read:data", "write:data")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequireAnyPermission_HasNone(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Permissions: []string{"other:permission"},
	}

	handler := RequireAnyPermission("read:data", "write:data")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestRequireAllPermissions_HasAll(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Permissions: []string{"read:data", "write:data", "admin:users"},
	}

	handler := RequireAllPermissions("read:data", "write:data")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequireAllPermissions_MissingOne(t *testing.T) {
	claims := &autom8yauth.UserClaims{
		Permissions: []string{"read:data"},
	}

	handler := RequireAllPermissions("read:data", "write:data")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/test", nil)
	ctx := context.WithValue(r.Context(), ClaimsKey, claims)
	r = r.WithContext(ctx)

	handler.ServeHTTP(w, r)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestContextKeys_Distinct(t *testing.T) {
	// Ensure context keys are distinct
	if ClaimsKey == UserIDKey {
		t.Error("ClaimsKey and UserIDKey should be distinct")
	}
	if ClaimsKey == BusinessIDKey {
		t.Error("ClaimsKey and BusinessIDKey should be distinct")
	}
	if UserIDKey == BusinessIDKey {
		t.Error("UserIDKey and BusinessIDKey should be distinct")
	}
}
