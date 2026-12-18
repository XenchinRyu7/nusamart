package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
	"time"
	"unicode"

	"auth-service/internal/domain"
	"auth-service/internal/shared/auth"
)

type AuthUsecase struct {
	repo      domain.AuthRepository
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthUsecase(repo domain.AuthRepository, jwtSecret string, tokenTTL time.Duration) *AuthUsecase {
	return &AuthUsecase{
		repo:      repo,
		jwtSecret: jwtSecret,
		tokenTTL:  tokenTTL,
	}
}

type RegisterInput struct {
	Name     string
	Email    string
	Password string
}

type OpenShopInput struct {
	UserID   string
	ShopName string
	ShopCity string
	Tier     domain.ShopTier
}

type AddShopMemberInput struct {
	ShopID      string
	ActorUserID string
	MemberEmail string
	Role        domain.ShopRole
}

type UpdateShopMemberInput struct {
	ShopID      string
	ActorUserID string
	MemberID    string
	Role        domain.ShopRole
	Active      *bool
}

type AuthResult struct {
	User        *domain.User `json:"user"`
	AccessToken string       `json:"access_token"`
	ExpiresAt   int64        `json:"expires_at"`
}

func (uc *AuthUsecase) Register(ctx context.Context, input RegisterInput) (*AuthResult, error) {
	if !isStrongPassword(input.Password) {
		return nil, domain.ErrWeakPassword
	}

	email := strings.ToLower(strings.TrimSpace(input.Email))
	salt := generateSalt()
	// Every external user starts as BUYER and can open a shop (becoming SELLER_OWNER) or join an existing shop team.
	user := &domain.User{
		ID:           generateID("usr"),
		Name:         strings.TrimSpace(input.Name),
		Email:        email,
		Salt:         salt,
		PasswordHash: HashPassword(salt, input.Password),
		Role:         domain.RoleBuyer,
		Status:       domain.AccountStatusActive,
		CreatedAt:    time.Now().UTC(),
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, err
	}

	return uc.buildAuthResult(ctx, user, "")
}

func (uc *AuthUsecase) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	user, err := uc.repo.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(email)))
	if err != nil {
		return nil, domain.ErrInvalidCredentials
	}
	expected := HashPassword(user.Salt, password)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(user.PasswordHash)) != 1 {
		return nil, domain.ErrInvalidCredentials
	}
	if user.Status == domain.AccountStatusFrozen {
		return nil, domain.ErrAccountFrozen
	}

	return uc.buildAuthResult(ctx, user, "")
}

func (uc *AuthUsecase) GetProfile(ctx context.Context, userID, preferredShopID string) (*domain.User, error) {
	user, err := uc.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return uc.hydrateUser(ctx, user, preferredShopID)
}

func (uc *AuthUsecase) OpenShop(ctx context.Context, in OpenShopInput) (*AuthResult, error) {
	user, err := uc.repo.FindByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	if user.Status == domain.AccountStatusFrozen {
		return nil, domain.ErrAccountFrozen
	}

	tier := in.Tier
	if tier == "" {
		tier = domain.ShopTierRegular
	}
	if tier != domain.ShopTierRegular && tier != domain.ShopTierOfficialStore {
		tier = domain.ShopTierRegular
	}

	now := time.Now().UTC()
	shop := &domain.Shop{
		ID:          generateID("shp"),
		Name:        strings.TrimSpace(in.ShopName),
		City:        strings.TrimSpace(in.ShopCity),
		Tier:        tier,
		OwnerUserID: user.ID,
		Active:      true,
		CreatedAt:   now,
	}
	member := &domain.ShopMember{
		ID:        generateID("mbr"),
		ShopID:    shop.ID,
		UserID:    user.ID,
		Role:      domain.ShopRoleOwner,
		Active:    true,
		CreatedAt: now,
	}

	createdShop, _, err := uc.repo.CreateShopWithOwner(ctx, shop, member)
	if err != nil {
		return nil, err
	}

	updatedUser, err := uc.repo.FindByID(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	return uc.buildAuthResult(ctx, updatedUser, createdShop.ID)
}

func (uc *AuthUsecase) SwitchShop(ctx context.Context, userID, shopID string) (*AuthResult, error) {
	user, err := uc.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user.Status == domain.AccountStatusFrozen {
		return nil, domain.ErrAccountFrozen
	}

	// Empty shopID switches back to pure BUYER context.
	if strings.TrimSpace(shopID) == "" {
		hydrated, err := uc.hydrateUser(ctx, user, "")
		if err != nil {
			return nil, err
		}
		hydrated.ActiveShopID = ""
		hydrated.ActiveShopRole = ""
		hydrated.ShopName = ""
		hydrated.ShopCity = ""
		hydrated.Permissions = domain.EffectivePermissions("")
		exp := time.Now().Add(uc.tokenTTL).Unix()
		tok, err := auth.SignToken(auth.Claims{
			UserID:      hydrated.ID,
			Email:       hydrated.Email,
			Role:        string(hydrated.Role),
			Permissions: hydrated.Permissions,
			Audience:    auth.PublicAudience,
			Exp:         exp,
		}, uc.jwtSecret)
		if err != nil {
			return nil, err
		}
		return &AuthResult{User: hydrated, AccessToken: tok, ExpiresAt: exp}, nil
	}

	shop, err := uc.repo.FindShopByID(ctx, shopID)
	if err != nil {
		return nil, err
	}
	if !shop.Active {
		return nil, domain.ErrShopInactive
	}
	member, err := uc.repo.FindShopMember(ctx, shopID, userID)
	if err != nil || !member.Active {
		return nil, domain.ErrNotShopMember
	}

	return uc.buildAuthResult(ctx, user, shopID)
}

func (uc *AuthUsecase) ListShopMembers(ctx context.Context, actorUserID, shopID string) ([]domain.ShopMember, error) {
	member, err := uc.repo.FindShopMember(ctx, shopID, actorUserID)
	if err != nil || !member.Active {
		return nil, domain.ErrNotShopMember
	}
	return uc.repo.ListMembersByShop(ctx, shopID)
}

func (uc *AuthUsecase) AddShopMember(ctx context.Context, in AddShopMemberInput) (*domain.ShopMember, error) {
	if !domain.IsValidShopRole(in.Role) {
		return nil, domain.ErrInvalidShopRole
	}
	if err := uc.requireShopOwner(ctx, in.ShopID, in.ActorUserID); err != nil {
		return nil, err
	}

	targetUser, err := uc.repo.FindByEmail(ctx, strings.ToLower(strings.TrimSpace(in.MemberEmail)))
	if err != nil {
		return nil, domain.ErrUserNotFound
	}
	if targetUser.Status == domain.AccountStatusFrozen {
		return nil, domain.ErrAccountFrozen
	}

	member := &domain.ShopMember{
		ID:        generateID("mbr"),
		ShopID:    in.ShopID,
		UserID:    targetUser.ID,
		Role:      in.Role,
		Active:    true,
		CreatedAt: time.Now().UTC(),
	}
	return uc.repo.AddShopMember(ctx, member)
}

func (uc *AuthUsecase) UpdateShopMember(ctx context.Context, in UpdateShopMemberInput) (*domain.ShopMember, error) {
	if in.Role != "" && !domain.IsValidShopRole(in.Role) {
		return nil, domain.ErrInvalidShopRole
	}
	if err := uc.requireShopOwner(ctx, in.ShopID, in.ActorUserID); err != nil {
		return nil, err
	}
	return uc.repo.UpdateShopMember(ctx, in.ShopID, in.MemberID, in.Role, in.Active)
}

func (uc *AuthUsecase) RemoveShopMember(ctx context.Context, actorUserID, shopID, memberID string) error {
	if err := uc.requireShopOwner(ctx, shopID, actorUserID); err != nil {
		return err
	}
	return uc.repo.RemoveShopMember(ctx, shopID, memberID)
}

// Internal governance operations (called strictly via internal-admin-gateway).

func (uc *AuthUsecase) ListUsers(ctx context.Context) ([]*domain.User, error) {
	users, err := uc.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]*domain.User, 0, len(users))
	for _, u := range users {
		h, err := uc.hydrateUser(ctx, u, "")
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, nil
}

func (uc *AuthUsecase) SetUserStatus(ctx context.Context, userID string, status domain.AccountStatus) (*domain.User, error) {
	if status != domain.AccountStatusActive && status != domain.AccountStatusFrozen {
		return nil, domain.ErrInvalidRole
	}
	u, err := uc.repo.SetUserStatus(ctx, userID, status)
	if err != nil {
		return nil, err
	}
	return uc.hydrateUser(ctx, u, "")
}

func (uc *AuthUsecase) ListShops(ctx context.Context) ([]*domain.Shop, error) {
	return uc.repo.ListShops(ctx)
}

func (uc *AuthUsecase) SetShopActive(ctx context.Context, shopID string, active bool) (*domain.Shop, error) {
	return uc.repo.SetShopActive(ctx, shopID, active)
}

func (uc *AuthUsecase) requireShopOwner(ctx context.Context, shopID, userID string) error {
	shop, err := uc.repo.FindShopByID(ctx, shopID)
	if err != nil {
		return err
	}
	if !shop.Active {
		return domain.ErrShopInactive
	}
	actor, err := uc.repo.FindShopMember(ctx, shopID, userID)
	if err != nil || !actor.Active {
		return domain.ErrNotShopMember
	}
	if actor.Role != domain.ShopRoleOwner {
		return domain.ErrShopForbidden
	}
	return nil
}

func (uc *AuthUsecase) buildAuthResult(ctx context.Context, user *domain.User, preferredShopID string) (*AuthResult, error) {
	hydrated, err := uc.hydrateUser(ctx, user, preferredShopID)
	if err != nil {
		return nil, err
	}

	exp := time.Now().Add(uc.tokenTTL).Unix()
	tok, err := auth.SignToken(auth.Claims{
		UserID:      hydrated.ID,
		Email:       hydrated.Email,
		Role:        string(hydrated.Role),
		ShopID:      hydrated.ActiveShopID,
		ShopRole:    string(hydrated.ActiveShopRole),
		Permissions: hydrated.Permissions,
		Audience:    auth.PublicAudience,
		Exp:         exp,
	}, uc.jwtSecret)
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User:        hydrated,
		AccessToken: tok,
		ExpiresAt:   exp,
	}, nil
}

func (uc *AuthUsecase) hydrateUser(ctx context.Context, user *domain.User, preferredShopID string) (*domain.User, error) {
	cp := *user
	memberships, err := uc.repo.ListMembersByUser(ctx, cp.ID)
	if err != nil {
		return nil, err
	}

	activeMemberships := make([]domain.ShopMember, 0, len(memberships))
	var selected *domain.ShopMember
	for i := range memberships {
		m := memberships[i]
		if !m.Active || !m.ShopActive {
			continue
		}
		activeMemberships = append(activeMemberships, m)
		if preferredShopID != "" && m.ShopID == preferredShopID {
			pick := m
			selected = &pick
		} else if selected == nil {
			pick := m
			selected = &pick
		}
	}

	cp.ShopMemberships = activeMemberships
	if selected != nil {
		cp.Role = domain.RoleSeller
		cp.ActiveShopID = selected.ShopID
		cp.ActiveShopRole = selected.Role
		cp.ShopName = selected.ShopName
		cp.ShopCity = selected.ShopCity
		cp.Permissions = domain.EffectivePermissions(selected.Role)
	} else {
		cp.Role = domain.RoleBuyer
		cp.ActiveShopID = ""
		cp.ActiveShopRole = ""
		cp.ShopName = ""
		cp.ShopCity = ""
		cp.Permissions = domain.EffectivePermissions("")
	}
	return &cp, nil
}

func isStrongPassword(p string) bool {
	if len(p) < 8 {
		return false
	}
	var hasUpper, hasLower, hasDigit, hasSpecial bool
	for _, r := range p {
		switch {
		case unicode.IsUpper(r):
			hasUpper = true
		case unicode.IsLower(r):
			hasLower = true
		case unicode.IsDigit(r):
			hasDigit = true
		case unicode.IsPunct(r) || unicode.IsSymbol(r):
			hasSpecial = true
		}
	}
	return hasUpper && hasLower && hasDigit && hasSpecial
}

// HashPassword computes a per-account salted SHA-256 digest (swap with argon2id when external crypto deps are approved).
func HashPassword(salt, raw string) string {
	sum := sha256.Sum256([]byte(salt + ":" + raw))
	return hex.EncodeToString(sum[:])
}

func generateSalt() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateID(prefix string) string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return prefix + "_" + hex.EncodeToString(b)
}
