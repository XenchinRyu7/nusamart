package httpdelivery

import (
	"errors"
	"net/http"

	"auth-service/internal/domain"
	"auth-service/internal/shared/httputil"
	"auth-service/internal/shared/middleware"
	"auth-service/internal/usecase"
)

// InternalHandler handles internal back-office endpoints proxied via internal-admin-gateway.
type InternalHandler struct {
	uc *usecase.AuthUsecase
}

func NewInternalHandler(uc *usecase.AuthUsecase) *InternalHandler {
	return &InternalHandler{uc: uc}
}

func (h *InternalHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(middleware.HeaderAdminID) == "" {
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", "missing X-Admin-ID header")
		return
	}
	users, err := h.uc.ListUsers(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, users)
}

func (h *InternalHandler) SetUserStatus(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(middleware.HeaderAdminID) == "" {
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", "missing X-Admin-ID header")
		return
	}
	var req struct {
		Status domain.AccountStatus `json:"status"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil || req.Status == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "status must be ACTIVE or FROZEN")
		return
	}
	user, err := h.uc.SetUserStatus(r.Context(), r.PathValue("id"), req.Status)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUserNotFound):
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		case errors.Is(err, domain.ErrInvalidRole):
			httputil.WriteError(w, http.StatusBadRequest, "INVALID_STATUS", "status must be ACTIVE or FROZEN")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}

func (h *InternalHandler) ListShops(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(middleware.HeaderAdminID) == "" {
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", "missing X-Admin-ID header")
		return
	}
	shops, err := h.uc.ListShops(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, shops)
}

func (h *InternalHandler) SetShopStatus(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get(middleware.HeaderAdminID) == "" {
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", "missing X-Admin-ID header")
		return
	}
	var req struct {
		Active bool `json:"active"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "active boolean is required")
		return
	}
	shop, err := h.uc.SetShopActive(r.Context(), r.PathValue("id"), req.Active)
	if err != nil {
		if errors.Is(err, domain.ErrShopNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, shop)
}
