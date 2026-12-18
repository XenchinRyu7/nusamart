package middleware

import (
	"net/http"
	"os"
	"strings"

	"product-catalog-service/internal/shared/auth"
	"product-catalog-service/internal/shared/httputil"
)

// BearerAuth verifies Authorization: Bearer <jwt> directly when present
// (Gravitee/Kong/NGINX passthrough) while keeping gateway-injected X-User-* headers working.
func BearerAuth(jwtSecret string) func(http.Handler) http.Handler {
	trustGateway := !isFalse(os.Getenv("TRUST_GATEWAY_HEADERS"))
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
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
			if jwtSecret == "" {
				httputil.WriteError(w, http.StatusServiceUnavailable, "AUTH_MISCONFIGURED", "JWT_SECRET is not configured on product-catalog-service")
				return
			}

			claims, err := auth.VerifyToken(token, jwtSecret)
			if err != nil {
				httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "invalid or expired public token")
				return
			}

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
