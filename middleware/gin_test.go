package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	autom8yauth "github.com/autom8y/autom8y-auth-go"
	"github.com/gin-gonic/gin"
)

func init() {
	// Set Gin to test mode
	gin.SetMode(gin.TestMode)
}

func TestGetUserClaimsGin(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	claims := &autom8yauth.UserClaims{
		Email:      "test@example.com",
		BusinessID: "biz-123",
	}
	c.Set(GinClaimsKey, claims)

	got := GetUserClaimsGin(c)
	if got == nil {
		t.Fatal("GetUserClaimsGin returned nil")
	}
	if got.Email != "test@example.com" {
		t.Errorf("Email = %v, want %v", got.Email, "test@example.com")
	}
	if got.BusinessID != "biz-123" {
		t.Errorf("BusinessID = %v, want %v", got.BusinessID, "biz-123")
	}
}

func TestGetUserClaimsGin_NotPresent(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	got := GetUserClaimsGin(c)
	if got != nil {
		t.Errorf("GetUserClaimsGin should return nil when no claims present, got %v", got)
	}
}

func TestGetUserIDGin(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(GinUserIDKey, "user-123")

	got := GetUserIDGin(c)
	if got != "user-123" {
		t.Errorf("GetUserIDGin = %v, want %v", got, "user-123")
	}
}

func TestGetUserIDGin_NotPresent(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	got := GetUserIDGin(c)
	if got != "" {
		t.Errorf("GetUserIDGin should return empty string when not present, got %v", got)
	}
}

func TestGetBusinessIDGin(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Set(GinBusinessIDKey, "biz-456")

	got := GetBusinessIDGin(c)
	if got != "biz-456" {
		t.Errorf("GetBusinessIDGin = %v, want %v", got, "biz-456")
	}
}

func TestGetBusinessIDGin_NotPresent(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)

	got := GetBusinessIDGin(c)
	if got != "" {
		t.Errorf("GetBusinessIDGin should return empty string when not present, got %v", got)
	}
}

func TestDefaultGinErrorHandler(t *testing.T) {
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	err := autom8yauth.ErrMissingToken
	defaultGinErrorHandler(c, err)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusUnauthorized)
	}

	body := w.Body.String()
	if body == "" {
		t.Error("response body should not be empty")
	}
}

func TestRequirePermissionGin_NoClaims(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	r.GET("/test", RequirePermissionGin("test:permission"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusUnauthorized)
	}
}

func TestRequirePermissionGin_HasPermission(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Permissions: []string{"test:permission", "other:permission"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequirePermissionGin("test:permission"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequirePermissionGin_MissingPermission(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Permissions: []string{"other:permission"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequirePermissionGin("test:permission"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestRequireRoleGin_NoClaims(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	r.GET("/test", RequireRoleGin("admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusUnauthorized)
	}
}

func TestRequireRoleGin_HasRole(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Roles: []string{"admin", "analyst"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequireRoleGin("admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequireRoleGin_MissingRole(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Roles: []string{"analyst"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequireRoleGin("admin"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestRequireAnyPermissionGin_HasOne(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Permissions: []string{"read:data"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequireAnyPermissionGin("read:data", "write:data"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequireAnyPermissionGin_HasNone(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Permissions: []string{"other:permission"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequireAnyPermissionGin("read:data", "write:data"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestRequireAllPermissionsGin_HasAll(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Permissions: []string{"read:data", "write:data", "admin:users"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequireAllPermissionsGin("read:data", "write:data"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusOK {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusOK)
	}
}

func TestRequireAllPermissionsGin_MissingOne(t *testing.T) {
	w := httptest.NewRecorder()
	c, r := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest("GET", "/test", nil)

	claims := &autom8yauth.UserClaims{
		Permissions: []string{"read:data"},
	}

	r.GET("/test", func(c *gin.Context) {
		c.Set(GinClaimsKey, claims)
		c.Next()
	}, RequireAllPermissionsGin("read:data", "write:data"), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.ServeHTTP(w, c.Request)

	if w.Code != http.StatusForbidden {
		t.Errorf("status code = %v, want %v", w.Code, http.StatusForbidden)
	}
}

func TestGinContextKeys_Distinct(t *testing.T) {
	// Ensure context keys are distinct
	if GinClaimsKey == GinUserIDKey {
		t.Error("GinClaimsKey and GinUserIDKey should be distinct")
	}
	if GinClaimsKey == GinBusinessIDKey {
		t.Error("GinClaimsKey and GinBusinessIDKey should be distinct")
	}
	if GinUserIDKey == GinBusinessIDKey {
		t.Error("GinUserIDKey and GinBusinessIDKey should be distinct")
	}
}
