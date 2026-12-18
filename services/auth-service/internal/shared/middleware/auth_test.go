package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"auth-service/internal/shared/auth"
	"auth-service/internal/shared/middleware"
)

func TestBearerAuthValidTokenOverridesSpoofedHeaders(t *testing.T) {
	const secret = "test-secret-with-more-than-32-characters!!"
	token, err := auth.SignToken(auth.Claims{
		UserID:      "usr_real",
		Email:       "buyer@nusamart.id",
		Role:        "SELLER",
		ShopID:      "shp_001",
		ShopRole:    "SELLER_OWNER",
		Permissions: []string{"shop:catalog:write", "shop:orders:read"},
		Audience:    auth.PublicAudience,
		Exp:         time.Now().Add(time.Hour).Unix(),
	}, secret)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}

	var gotUserID, gotShopID, gotShopRole, gotPerms string
	h := middleware.BearerAuth(secret)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID = r.Header.Get(middleware.HeaderUserID)
		gotShopID = r.Header.Get(middleware.HeaderShopID)
		gotShopRole = r.Header.Get(middleware.HeaderShopRole)
		gotPerms = r.Header.Get(middleware.HeaderUserPermissions)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set(middleware.HeaderUserID, "usr_spoofed")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if gotUserID != "usr_real" || gotShopID != "shp_001" || gotShopRole != "SELLER_OWNER" {
		t.Fatalf("unexpected headers: user=%q shop=%q role=%q", gotUserID, gotShopID, gotShopRole)
	}
	if gotPerms != "shop:catalog:write,shop:orders:read" {
		t.Fatalf("unexpected perms: %q", gotPerms)
	}
}

func TestBearerAuthRejectsInvalidToken(t *testing.T) {
	h := middleware.BearerAuth("secret")(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer invalid.token.here")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", rec.Code)
	}
}

func TestBearerAuthTrustGatewayHeadersDisabledStripsSpoofed(t *testing.T) {
	t.Setenv("TRUST_GATEWAY_HEADERS", "false")
	var gotUserID string
	h := middleware.BearerAuth("secret")(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUserID = r.Header.Get(middleware.HeaderUserID)
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set(middleware.HeaderUserID, "usr_spoofed")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if gotUserID != "" {
		t.Fatalf("expected spoofed X-User-ID to be stripped, got %q", gotUserID)
	}
}
