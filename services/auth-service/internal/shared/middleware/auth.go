package middleware

import (
	"net/http"
	"os"
	"strings"

	"auth-service/internal/shared/auth"
	"auth-service/internal/shared/httputil"
)

// BearerAuth makes the service gateway-agnostic:
//   - If an Authorization: Bearer <jwt> header is present (e.g. direct NGINX proxy
//     or Gravitee/Kong passthrough), it verifies the HS256 token using jwtSecret
//     and populates X-User-ID, X-User-Role, X-Shop-ID, X-Shop-Role, and X-User-Permissions
//     from the verified claims (overwriting any client-supplied values).
//   - If no Authorization header is present, requests pass through untouched so
//     public routes (/login, /register, /healthz) and gateways that inject trusted
//     identity headers (e.g. Gravitee JWT policy or public-api-gateway) keep working.
//     Set TRUST_GATEWAY_HEADERS=false to strip unverified X-User-*/X-Shop-* headers
//     when no Bearer token is provided.
func BearerAuth(jwtSecret string) func(http.Handler) http.Handler {
	trustGateway := !isFalse(os.Getenv("TRUST_GATEWAY_HEADERS"))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip internal back-office routes (handled by internal gateway / X-Admin-ID).
			if strings.HasPrefix(r.URL.Path, "/internal/") {
				next.ServeHTTP(w, r)
				return
			}

			authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
			if authHeader == "" {
				if !trustGateway {
					stripPublicIdentityHeaders(r)
				}
				next.ServeHTTP(w, r)
				return
			}

			if !strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Authorization header must use Bearer scheme")
				return
			}

			token := strings.TrimSpace(authHeader[len("Bearer "):])
			if token == "" {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "empty Bearer token")
				return
			}

			claims, err := auth.VerifyToken(token, jwtSecret)
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired public token")
				return
			}

			// Always replace headers from verified token claims to prevent header spoofing.
			stripPublicIdentityHeaders(r)
			r.Header.Set(HeaderUserID, claims.UserID)
			r.Header.Set(HeaderUserRole, claims.Role)
			if claims.ShopID != "" {
				r.Header.Set(HeaderShopID, claims.ShopID)
			}
			if claims.ShopRole != "" {
				r.Header.Set(HeaderShopRole, claims.ShopRole)
			}
			if len(claims.Permissions) > 0 {
				r.Header.Set(HeaderUserPermissions, strings.Join(claims.Permissions, ","))
			}

			next.ServeHTTP(w, r)
		})
	}
}

func stripPublicIdentityHeaders(r *http.Request) {
	r.Header.Del(HeaderUserID)
	r.Header.Del(HeaderUserRole)
	r.Header.Del(HeaderShopID)
	r.Header.Del(HeaderShopRole)
	r.Header.Del(HeaderUserPermissions)
}

func isFalse(v string) bool {
	s := strings.ToLower(strings.TrimSpace(v))
	return s == "false" || s == "0" || s == "no" || s == "off"
}
