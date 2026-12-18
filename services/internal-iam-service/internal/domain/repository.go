package domain

import "context"

type StaffRepository interface {
	FindByEmail(ctx context.Context, email string) (*Staff, error)
	FindByID(ctx context.Context, id string) (*Staff, error)
	List(ctx context.Context) ([]*Staff, error)
	Create(ctx context.Context, staff *Staff) error
	SetActive(ctx context.Context, id string, active bool) (*Staff, error)
	SetRole(ctx context.Context, id string, role StaffRole) (*Staff, error)
}
