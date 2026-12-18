package httpdelivery

import (
	"errors"
	"net/http"

	"auth-service/internal/domain"
	"auth-service/internal/shared/httputil"
	"auth-service/internal/shared/middleware"
	"auth-service/internal/usecase"
)

// AuthHandler handles public authentication endpoints (Register, Login, Me).
type AuthHandler struct {
	uc *usecase.AuthUsecase
}

func NewAuthHandler(uc *usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}
	if req.Name == "" || req.Email == "" || req.Password == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "name, email, and password are required")
		return
	}

	res, err := h.uc.Register(r.Context(), usecase.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrWeakPassword):
			httputil.WriteError(w, http.StatusBadRequest, "WEAK_PASSWORD", err.Error())
		case errors.Is(err, domain.ErrEmailAlreadyExists):
			httputil.WriteError(w, http.StatusConflict, "EMAIL_EXISTS", err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}

	httputil.WriteJSON(w, http.StatusCreated, res)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}

	res, err := h.uc.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountFrozen):
			httputil.WriteError(w, http.StatusForbidden, "ACCOUNT_FROZEN", err.Error())
		case errors.Is(err, domain.ErrInvalidCredentials):
			httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}

	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}

	user, err := h.uc.GetProfile(r.Context(), userID, r.Header.Get(middleware.HeaderShopID))
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, user)
}
