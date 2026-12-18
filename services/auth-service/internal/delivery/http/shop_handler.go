package httpdelivery

import (
	"errors"
	"net/http"

	"auth-service/internal/domain"
	"auth-service/internal/shared/httputil"
	"auth-service/internal/shared/middleware"
	"auth-service/internal/usecase"
)

// ShopHandler handles merchant onboarding, shop switching, and shop team RBAC endpoints.
type ShopHandler struct {
	uc *usecase.AuthUsecase
}

func NewShopHandler(uc *usecase.AuthUsecase) *ShopHandler {
	return &ShopHandler{uc: uc}
}

func (h *ShopHandler) OpenShop(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}
	var req struct {
		ShopName string          `json:"shop_name"`
		ShopCity string          `json:"shop_city"`
		Tier     domain.ShopTier `json:"tier"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil || req.ShopName == "" || req.ShopCity == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "shop_name and shop_city are required")
		return
	}
	res, err := h.uc.OpenShop(r.Context(), usecase.OpenShopInput{
		UserID:   userID,
		ShopName: req.ShopName,
		ShopCity: req.ShopCity,
		Tier:     req.Tier,
	})
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountFrozen):
			httputil.WriteError(w, http.StatusForbidden, "ACCOUNT_FROZEN", err.Error())
		case errors.Is(err, domain.ErrUserNotFound):
			httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *ShopHandler) SwitchShop(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}
	var req struct {
		ShopID string `json:"shop_id"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_PAYLOAD", err.Error())
		return
	}
	res, err := h.uc.SwitchShop(r.Context(), userID, req.ShopID)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrShopNotFound):
			httputil.WriteError(w, http.StatusNotFound, "SHOP_NOT_FOUND", err.Error())
		case errors.Is(err, domain.ErrShopInactive), errors.Is(err, domain.ErrNotShopMember), errors.Is(err, domain.ErrAccountFrozen):
			httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

func (h *ShopHandler) ListShopMembers(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}
	members, err := h.uc.ListShopMembers(r.Context(), userID, r.PathValue("shop_id"))
	if err != nil {
		writeShopError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, members)
}

func (h *ShopHandler) AddShopMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}
	var req struct {
		Email string          `json:"email"`
		Role  domain.ShopRole `json:"role"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil || req.Email == "" || req.Role == "" {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "email and valid seller sub-role are required")
		return
	}
	member, err := h.uc.AddShopMember(r.Context(), usecase.AddShopMemberInput{
		ShopID:      r.PathValue("shop_id"),
		ActorUserID: userID,
		MemberEmail: req.Email,
		Role:        req.Role,
	})
	if err != nil {
		writeShopError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, member)
}

func (h *ShopHandler) UpdateShopMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}
	var req struct {
		Role   domain.ShopRole `json:"role"`
		Active *bool           `json:"active"`
	}
	if err := httputil.DecodeJSON(r, &req); err != nil || (req.Role == "" && req.Active == nil) {
		httputil.WriteError(w, http.StatusBadRequest, "VALIDATION_ERROR", "role or active flag is required")
		return
	}
	member, err := h.uc.UpdateShopMember(r.Context(), usecase.UpdateShopMemberInput{
		ShopID:      r.PathValue("shop_id"),
		ActorUserID: userID,
		MemberID:    r.PathValue("member_id"),
		Role:        req.Role,
		Active:      req.Active,
	})
	if err != nil {
		writeShopError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, member)
}

func (h *ShopHandler) RemoveShopMember(w http.ResponseWriter, r *http.Request) {
	userID := r.Header.Get(middleware.HeaderUserID)
	if userID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "UNAUTHORIZED", "missing authenticated user context")
		return
	}
	if err := h.uc.RemoveShopMember(r.Context(), userID, r.PathValue("shop_id"), r.PathValue("member_id")); err != nil {
		writeShopError(w, err)
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"removed": r.PathValue("member_id")})
}

func writeShopError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidShopRole):
		httputil.WriteError(w, http.StatusBadRequest, "INVALID_SHOP_ROLE", err.Error())
	case errors.Is(err, domain.ErrLastShopOwner):
		httputil.WriteError(w, http.StatusBadRequest, "LAST_SHOP_OWNER", err.Error())
	case errors.Is(err, domain.ErrShopNotFound), errors.Is(err, domain.ErrUserNotFound), errors.Is(err, domain.ErrMemberNotFound):
		httputil.WriteError(w, http.StatusNotFound, "NOT_FOUND", err.Error())
	case errors.Is(err, domain.ErrMemberExists):
		httputil.WriteError(w, http.StatusConflict, "MEMBER_EXISTS", err.Error())
	case errors.Is(err, domain.ErrNotShopMember), errors.Is(err, domain.ErrShopForbidden), errors.Is(err, domain.ErrShopInactive), errors.Is(err, domain.ErrAccountFrozen):
		httputil.WriteError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
	default:
		httputil.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}
}
