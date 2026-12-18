package domain

// External-zone granular permission constants.
const (
	PermBuyerBrowse     = "buyer:browse"
	PermBuyerCart       = "buyer:cart"
	PermBuyerOrder      = "buyer:order"
	PermBuyerPay        = "buyer:pay"
	PermBuyerTrack      = "buyer:track"
	PermBuyerReview     = "buyer:review"
	PermBuyerComplain   = "buyer:complain"
	PermShopManage      = "shop:manage"
	PermShopMembers     = "shop:members:manage"
	PermShopCatalogRead = "shop:catalog:read"
	PermShopCatalogEdit = "shop:catalog:write"
	PermShopOrdersRead  = "shop:orders:read"
	PermShopOrdersEdit  = "shop:orders:write"
	PermShopShipWrite   = "shop:shipping:write"
	PermShopChatRead    = "shop:chat:read"
	PermShopChatWrite   = "shop:chat:write"
	PermShopWithdraw    = "shop:finance:withdraw"
)

var buyerBasePermissions = []string{
	PermBuyerBrowse,
	PermBuyerCart,
	PermBuyerOrder,
	PermBuyerPay,
	PermBuyerTrack,
	PermBuyerReview,
	PermBuyerComplain,
}

var shopRolePermissions = map[ShopRole][]string{
	ShopRoleOwner: {
		PermShopManage,
		PermShopMembers,
		PermShopCatalogRead,
		PermShopCatalogEdit,
		PermShopOrdersRead,
		PermShopOrdersEdit,
		PermShopShipWrite,
		PermShopChatRead,
		PermShopChatWrite,
		PermShopWithdraw,
	},
	ShopRoleCatalogAdmin: {
		PermShopCatalogRead,
		PermShopCatalogEdit,
	},
	ShopRoleWarehouseAdmin: {
		PermShopCatalogRead,
		PermShopOrdersRead,
		PermShopOrdersEdit,
		PermShopShipWrite,
	},
	ShopRoleChatAdmin: {
		PermShopCatalogRead,
		PermShopOrdersRead,
		PermShopChatRead,
		PermShopChatWrite,
	},
}

// IsValidShopRole validates a Seller sub-role.
func IsValidShopRole(r ShopRole) bool {
	_, ok := shopRolePermissions[r]
	return ok
}

// ShopPermissionsForRole returns a copy of permissions granted to a Seller sub-role.
func ShopPermissionsForRole(r ShopRole) []string {
	perms := shopRolePermissions[r]
	out := make([]string, len(perms))
	copy(out, perms)
	return out
}

// EffectivePermissions returns base buyer permissions plus active shop sub-role permissions.
func EffectivePermissions(shopRole ShopRole) []string {
	out := make([]string, 0, len(buyerBasePermissions)+len(shopRolePermissions[shopRole]))
	out = append(out, buyerBasePermissions...)
	if perms, ok := shopRolePermissions[shopRole]; ok {
		out = append(out, perms...)
	}
	return out
}
