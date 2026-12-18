package httpdelivery

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"time"
)

type jwtClaims struct {
	UserID      string   `json:"sub"`
	Role        string   `json:"role"`
	ShopID      string   `json:"shop_id,omitempty"`
	ShopRole    string   `json:"shop_role,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	Audience    string   `json:"aud"`
	Exp         int64    `json:"exp"`
}

// WithAuthAndCORS wraps a handler with CORS preflight support and gateway-agnostic
// HS256 Bearer JWT verification (supports Gravitee/Kong/NGINX passthrough and gateway headers).
func WithAuthAndCORS(jwtSecret string, next http.Handler) http.Handler {
	trustGateway := !isFalse(os.Getenv("TRUST_GATEWAY_HEADERS"))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Request-ID, X-Admin-ID")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		if strings.HasPrefix(r.URL.Path, "/internal/") {
			next.ServeHTTP(w, r)
			return
		}

		authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
		if authHeader == "" {
			if !trustGateway {
				stripPublicHeaders(r)
			}
			next.ServeHTTP(w, r)
			return
		}

		if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
			writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authorization header must use Bearer scheme")
			return
		}
		token := strings.TrimSpace(authHeader[len("Bearer "):])
		if token == "" {
			writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", "empty Bearer token")
			return
		}
		if jwtSecret == "" {
			writeAuthError(w, http.StatusServiceUnavailable, "AUTH_MISCONFIGURED", "JWT_SECRET is not configured on shipping-service")
			return
		}

		claims, ok := verifyPublicJWT(token, jwtSecret)
		if !ok {
			writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired public token")
			return
		}

		stripPublicHeaders(r)
		r.Header.Set("X-User-ID", claims.UserID)
		r.Header.Set("X-User-Role", claims.Role)
		if claims.ShopID != "" {
			r.Header.Set("X-Shop-ID", claims.ShopID)
		}
		if claims.ShopRole != "" {
			r.Header.Set("X-Shop-Role", claims.ShopRole)
		}
		if len(claims.Permissions) > 0 {
			r.Header.Set("X-User-Permissions", strings.Join(claims.Permissions, ","))
		}

		next.ServeHTTP(w, r)
	})
}

func verifyPublicJWT(token, secret string) (*jwtClaims, bool) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(parts[0] + "." + parts[1]))
	expected := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
	if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
		return nil, false
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, false
	}
	var c jwtClaims
	if err := json.Unmarshal(raw, &c); err != nil {
		return nil, false
	}
	if c.Audience != "public" {
		return nil, false
	}
	if c.Exp > 0 && time.Now().Unix() > c.Exp {
		return nil, false
	}
	return &c, true
}

func stripPublicHeaders(r *http.Request) {
	r.Header.Del("X-User-ID")
	r.Header.Del("X-User-Role")
	r.Header.Del("X-Shop-ID")
	r.Header.Del("X-Shop-Role")
	r.Header.Del("X-User-Permissions")
}

func isFalse(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "false" || s == "0" || s == "no" || s == "off"
}

func writeAuthError(w http.ResponseWriter, status int, code, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"error":   map[string]string{"code": code, "message": msg},
	})
}
