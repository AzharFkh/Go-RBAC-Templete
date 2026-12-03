package middleware

import (
	"net/http"
	"net/http/httptest"
	"rbac-apply/iam"
	"testing"

	"github.com/gin-gonic/gin"
)

func setupTestRouterWithCache(userID uint, perms []string, mw gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	cache := iam.NewInMemoryPermissionCache()
	cache.Set(userID, perms)
	iam.Cache = cache

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Set("user_id", userID)
		c.Next()
	})
	r.GET("/test", mw, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestPermissionMiddleware_AND(t *testing.T) {
	origCache := iam.Cache
	defer func() { iam.Cache = origCache }()

	// User hanya punya pages:read
	r := setupTestRouterWithCache(10, []string{"pages:read"}, PermissionMiddleware("pages:read", "pages:create"))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when missing one of AND permissions, got %d", w.Code)
	}

	// User punya semua permission yang diminta
	r2 := setupTestRouterWithCache(11, []string{"pages:read", "pages:create"}, PermissionMiddleware("pages:read", "pages:create"))
	w2 := httptest.NewRecorder()
	r2.ServeHTTP(w2, req)

	if w2.Code != http.StatusOK {
		t.Fatalf("expected 200 OK when user has all AND permissions, got %d", w2.Code)
	}
}

func TestPermissionAnyMiddleware_OR(t *testing.T) {
	origCache := iam.Cache
	defer func() { iam.Cache = origCache }()

	// User hanya punya pages:read, tapi endpoint butuh pages:read ATAU pages:create
	r := setupTestRouterWithCache(12, []string{"pages:read"}, PermissionAnyMiddleware("pages:read", "pages:create"))
	w := httptest.NewRecorder()
	req, _ := http.NewRequest(http.MethodGet, "/test", nil)
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200 OK when user has at least one OR permission, got %d", w.Code)
	}

	// User tidak punya salah satu pun
	r2 := setupTestRouterWithCache(13, []string{"iam:read"}, PermissionAnyMiddleware("pages:read", "pages:create"))
	w2 := httptest.NewRecorder()
	r2.ServeHTTP(w2, req)

	if w2.Code != http.StatusForbidden {
		t.Fatalf("expected 403 Forbidden when user has none of OR permissions, got %d", w2.Code)
	}
}
