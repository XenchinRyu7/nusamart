package domain

import "context"

// AuthRepository is the outbound persistence port for auth-service (users, shops, shop_members).
type AuthRepository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
	ListUsers(ctx context.Context) ([]*User, error)
	SetUserStatus(ctx context.Context, id string, status AccountStatus) (*User, error)

	CreateShopWithOwner(ctx context.Context, shop *Shop, ownerMember *ShopMember) (*Shop, *ShopMember, error)
	FindShopByID(ctx context.Context, shopID string) (*Shop, error)
	ListShops(ctx context.Context) ([]*Shop, error)
	SetShopActive(ctx context.Context, shopID string, active bool) (*Shop, error)

	ListMembersByUser(ctx context.Context, userID string) ([]ShopMember, error)
	ListMembersByShop(ctx context.Context, shopID string) ([]ShopMember, error)
	FindShopMember(ctx context.Context, shopID, userID string) (*ShopMember, error)
	AddShopMember(ctx context.Context, member *ShopMember) (*ShopMember, error)
	UpdateShopMember(ctx context.Context, shopID, memberID string, role ShopRole, active *bool) (*ShopMember, error)
	RemoveShopMember(ctx context.Context, shopID, memberID string) error
}
