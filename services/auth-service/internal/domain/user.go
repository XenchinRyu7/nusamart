package domain

import "time"

// Role represents the base external-zone account role.
// Internal employee roles live strictly in internal-iam-service and never touch auth-service.
type Role string

const (
	RoleBuyer  Role = "BUYER"
	RoleSeller Role = "SELLER"
)

// AccountStatus controls whether an external user can authenticate and transact.
type AccountStatus string

const (
	AccountStatusActive AccountStatus = "ACTIVE"
	AccountStatusFrozen AccountStatus = "FROZEN"
)

// User represents an external marketplace account (Buyer or Seller).
type User struct {
	ID              string        `json:"id"`
	Name            string        `json:"name"`
	Email           string        `json:"email"`
	PasswordHash    string        `json:"-"`
	Salt            string        `json:"-"`
	Role            Role          `json:"role"`
	Status          AccountStatus `json:"status"`
	ActiveShopID    string        `json:"active_shop_id,omitempty"`
	ActiveShopRole  ShopRole      `json:"active_shop_role,omitempty"`
	ShopName        string        `json:"shop_name,omitempty"`
	ShopCity        string        `json:"shop_city,omitempty"`
	Permissions     []string      `json:"permissions"`
	ShopMemberships []ShopMember  `json:"shop_memberships,omitempty"`
	CreatedAt       time.Time     `json:"created_at"`
}
