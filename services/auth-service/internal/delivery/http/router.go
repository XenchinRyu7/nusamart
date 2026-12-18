package httpdelivery

import (
	"context"
	"net/http"
	"time"

	"auth-service/internal/shared/httputil"
	"auth-service/internal/shared/middleware"
	"auth-service/internal/usecase"
)

// DBPinger abstracts database readiness verification for Kubernetes /readyz probes.
type DBPinger interface {
	PingContext(ctx context.Context) error
}

// NewRouter wires all public, internal, and health routes with the standard middleware chain.
func NewRouter(uc *usecase.AuthUsecase, db DBPinger, jwtSecret string) http.Handler {
	authH := NewAuthHandler(uc)
	shopH := NewShopHandler(uc)
	internalH := NewInternalHandler(uc)

	mux := http.NewServeMux()

	// Probes (liveness & readiness for RKE2 / Kubernetes)
	liveness := func(w http.ResponseWriter, _ *http.Request) {
		httputil.WriteJSON(w, http.StatusOK, map[string]string{
			"service": "auth-service",
			"status":  "ok",
		})
	}
	readiness := func(w http.ResponseWriter, r *http.Request) {
		if db != nil {
			ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			defer cancel()
			if err := db.PingContext(ctx); err != nil {
				httputil.WriteError(w, http.StatusServiceUnavailable, "DB_UNAVAILABLE", "database connection is not ready")
				return
			}
		}
		httputil.WriteJSON(w, http.StatusOK, map[string]string{
			"service": "auth-service",
			"status":  "ready",
		})
	}

	mux.HandleFunc("GET /health", liveness)
	mux.HandleFunc("GET /healthz", liveness)
	mux.HandleFunc("GET /readyz", readiness)

	// Public-zone auth endpoints
	mux.HandleFunc("POST /api/v1/auth/register", authH.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authH.Login)
	mux.HandleFunc("GET /api/v1/auth/me", authH.Me)

	// Public-zone shop onboarding & team RBAC endpoints
	mux.HandleFunc("POST /api/v1/auth/open-shop", shopH.OpenShop)
	mux.HandleFunc("POST /api/v1/auth/upgrade-mitra", shopH.OpenShop)
	mux.HandleFunc("POST /api/v1/auth/switch-shop", shopH.SwitchShop)
	mux.HandleFunc("GET /api/v1/shops/{shop_id}/members", shopH.ListShopMembers)
	mux.HandleFunc("POST /api/v1/shops/{shop_id}/members", shopH.AddShopMember)
	mux.HandleFunc("PATCH /api/v1/shops/{shop_id}/members/{member_id}", shopH.UpdateShopMember)
	mux.HandleFunc("DELETE /api/v1/shops/{shop_id}/members/{member_id}", shopH.RemoveShopMember)

	// Internal Back-Office endpoints (reachable only through internal-admin-gateway)
	mux.HandleFunc("GET /internal/v1/users", internalH.ListUsers)
	mux.HandleFunc("PATCH /internal/v1/users/{id}/status", internalH.SetUserStatus)
	mux.HandleFunc("GET /internal/v1/shops", internalH.ListShops)
	mux.HandleFunc("PATCH /internal/v1/shops/{id}/status", internalH.SetShopStatus)

	return middleware.Chain(
		mux,
		middleware.RequestID,
		middleware.Logger("auth-service"),
		middleware.CORS,
		middleware.BearerAuth(jwtSecret),
	)
}
