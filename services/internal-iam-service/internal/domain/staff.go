package domain

import "time"

// StaffRole is the RBAC role of an internal employee.
// These roles live strictly in internal-iam-service and never exist in the public auth-service.
type StaffRole string

const (
	RoleSuperAdmin    StaffRole = "SUPER_ADMIN"
	RoleCSAgent       StaffRole = "CS_AGENT"
	RoleTrustSafety   StaffRole = "TRUST_SAFETY"
	RoleFraudRisk     StaffRole = "FRAUD_RISK"
	RoleFinanceOps    StaffRole = "FINANCE_OPS"
	RoleCategoryMerch StaffRole = "CATEGORY_MERCH"
	RoleLogisticsOps  StaffRole = "LOGISTICS_OPS"
)

type Staff struct {
	ID                string    `json:"id"`
	Name              string    `json:"name"`
	Email             string    `json:"email"`
	Role              StaffRole `json:"role"`
	Active            bool      `json:"active"`
	Permissions       []string  `json:"permissions"`
	AllowedDashboards []string  `json:"allowed_dashboards"`
	PasswordHash      string    `json:"-"`
	Salt              string    `json:"-"`
	CreatedAt         time.Time `json:"created_at"`
}
