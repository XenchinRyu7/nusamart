package domain

import "time"

// ShopTier distinguishes regular merchants from Official Stores.
type ShopTier string

const (
	ShopTierRegular       ShopTier = "REGULAR"
	ShopTierOfficialStore ShopTier = "OFFICIAL_STORE"
)

// ShopRole represents per-shop sub-roles for Seller / Merchant teams.
type ShopRole string

const (
	ShopRoleOwner          ShopRole = "SELLER_OWNER"
	ShopRoleCatalogAdmin   ShopRole = "SELLER_CATALOG_ADMIN"
	ShopRoleWarehouseAdmin ShopRole = "SELLER_WAREHOUSE_ADMIN"
	ShopRoleChatAdmin      ShopRole = "SELLER_CHAT_ADMIN"
)

// Shop represents a merchant storefront owned by an external user.
type Shop struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	City        string    `json:"city"`
	Tier        ShopTier  `json:"tier"`
	OwnerUserID string    `json:"owner_user_id"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

// ShopMember links a user to a shop with a specific sub-role and derived permissions.
type ShopMember struct {
	ID          string    `json:"id"`
	ShopID      string    `json:"shop_id"`
	ShopName    string    `json:"shop_name,omitempty"`
	ShopCity    string    `json:"shop_city,omitempty"`
	ShopTier    ShopTier  `json:"shop_tier,omitempty"`
	ShopActive  bool      `json:"shop_active"`
	UserID      string    `json:"user_id"`
	UserName    string    `json:"user_name,omitempty"`
	UserEmail   string    `json:"user_email,omitempty"`
	Role        ShopRole  `json:"role"`
	Permissions []string  `json:"permissions"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}
