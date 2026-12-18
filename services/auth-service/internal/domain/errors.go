package domain

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrEmailAlreadyExists = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidRole        = errors.New("invalid role")
	ErrInvalidShopRole    = errors.New("invalid seller sub-role")
	ErrWeakPassword       = errors.New("password must be at least 8 chars with uppercase, lowercase, number, and special character")
	ErrAccountFrozen      = errors.New("account is frozen by risk & compliance")
	ErrShopNotFound       = errors.New("shop not found")
	ErrShopInactive       = errors.New("shop is suspended")
	ErrNotShopMember      = errors.New("user is not an active member of this shop")
	ErrShopForbidden      = errors.New("insufficient shop sub-role permission")
	ErrMemberExists       = errors.New("user is already a member of this shop")
	ErrMemberNotFound     = errors.New("shop member not found")
	ErrLastShopOwner      = errors.New("cannot remove or demote the last active shop owner")
)
