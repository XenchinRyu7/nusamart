package domain

// Internal dashboard identifiers so each split Back-Office FE can enforce role-to-portal access.
const (
	DashboardSuperAdmin    = "super-admin"
	DashboardCSResolution  = "cs-resolution"
	DashboardTrustSafety   = "trust-safety"
	DashboardFraudRisk     = "fraud-risk"
	DashboardFinanceOps    = "finance-ops"
	DashboardMerchandising = "merchandising"
	DashboardLogisticsOps  = "logistics-ops"
)

// Granular internal permission scopes.
const (
	PermSystemHealthRead   = "system:health:read"
	PermStaffManage        = "staff:manage"
	PermRBACRead           = "rbac:read"
	PermAuditRead          = "audit:read"
	PermUsersRead          = "users:read"
	PermUsersFreeze        = "users:freeze"
	PermShopsRead          = "shops:read"
	PermShopsModerate      = "shops:moderate"
	PermCatalogRead        = "catalog:read"
	PermCatalogModerate    = "catalog:moderate"
	PermCatalogMerchandise = "catalog:merchandising"
	PermOrdersRead         = "orders:read"
	PermOrdersIntervene    = "orders:intervene"
	PermPaymentsRead       = "payments:read"
	PermPaymentsSettlement = "payments:settlement"
	PermLogisticsRead      = "logistics:read"
	PermLogisticsManage    = "logistics:manage"
)

type RolePolicy struct {
	Role              StaffRole `json:"role"`
	Label             string    `json:"label"`
	Description       string    `json:"description"`
	AllowedDashboards []string  `json:"allowed_dashboards"`
	Permissions       []string  `json:"permissions"`
}

var rolePolicies = map[StaffRole]RolePolicy{
	RoleSuperAdmin: {
		Role:        RoleSuperAdmin,
		Label:       "Super Admin / System Admin",
		Description: "Mengatur hak akses (RBAC) seluruh karyawan internal dan memantau audit log sistem.",
		AllowedDashboards: []string{
			DashboardSuperAdmin,
			DashboardCSResolution,
			DashboardTrustSafety,
			DashboardFraudRisk,
			DashboardFinanceOps,
			DashboardMerchandising,
			DashboardLogisticsOps,
		},
		Permissions: []string{
			PermSystemHealthRead,
			PermStaffManage,
			PermRBACRead,
			PermAuditRead,
			PermUsersRead,
			PermUsersFreeze,
			PermShopsRead,
			PermShopsModerate,
			PermCatalogRead,
			PermCatalogModerate,
			PermCatalogMerchandise,
			PermOrdersRead,
			PermOrdersIntervene,
			PermPaymentsRead,
			PermPaymentsSettlement,
			PermLogisticsRead,
			PermLogisticsManage,
		},
	},
	RoleCSAgent: {
		Role:              RoleCSAgent,
		Label:             "Customer Support / Resolution Agent",
		Description:       "Menangani sengketa/komplain pembeli vs penjual dan memutuskan refund atau penerusan dana.",
		AllowedDashboards: []string{DashboardCSResolution},
		Permissions: []string{
			PermSystemHealthRead,
			PermUsersRead,
			PermCatalogRead,
			PermOrdersRead,
			PermOrdersIntervene,
			PermPaymentsRead,
			PermLogisticsRead,
		},
	},
	RoleTrustSafety: {
		Role:              RoleTrustSafety,
		Label:             "Trust & Safety / Content Moderator",
		Description:       "Memantau dan memblokir produk terlarang, toko fiktif, atau ulasan spam.",
		AllowedDashboards: []string{DashboardTrustSafety},
		Permissions: []string{
			PermSystemHealthRead,
			PermUsersRead,
			PermShopsRead,
			PermShopsModerate,
			PermCatalogRead,
			PermCatalogModerate,
		},
	},
	RoleFraudRisk: {
		Role:              RoleFraudRisk,
		Label:             "Fraud & Risk Analyst",
		Description:       "Memantau transaksi mencurigakan dan membekukan akun/saldo/toko terindikasi curang.",
		AllowedDashboards: []string{DashboardFraudRisk},
		Permissions: []string{
			PermSystemHealthRead,
			PermUsersRead,
			PermUsersFreeze,
			PermShopsRead,
			PermShopsModerate,
			PermOrdersRead,
			PermPaymentsRead,
		},
	},
	RoleFinanceOps: {
		Role:              RoleFinanceOps,
		Label:             "Finance & Settlement Ops",
		Description:       "Memantau rekonsiliasi mutasi bank vs escrow, pencairan dana (disbursement), pajak & komisi.",
		AllowedDashboards: []string{DashboardFinanceOps},
		Permissions: []string{
			PermSystemHealthRead,
			PermOrdersRead,
			PermPaymentsRead,
			PermPaymentsSettlement,
		},
	},
	RoleCategoryMerch: {
		Role:              RoleCategoryMerch,
		Label:             "Category / Campaign & Merchandising Manager",
		Description:       "Mengatur kurasi homepage banner, jadwal Flash Sale, kampanye promo, dan kategori produk.",
		AllowedDashboards: []string{DashboardMerchandising},
		Permissions: []string{
			PermSystemHealthRead,
			PermShopsRead,
			PermCatalogRead,
			PermCatalogMerchandise,
		},
	},
	RoleLogisticsOps: {
		Role:              RoleLogisticsOps,
		Label:             "Logistics & Courier Ops",
		Description:       "Memantau performa SLA kurir, menangani paket hilang/nyangkut, dan mengatur tarif wilayah.",
		AllowedDashboards: []string{DashboardLogisticsOps},
		Permissions: []string{
			PermSystemHealthRead,
			PermOrdersRead,
			PermLogisticsRead,
			PermLogisticsManage,
		},
	},
}

var orderedRoles = []StaffRole{
	RoleSuperAdmin,
	RoleCSAgent,
	RoleTrustSafety,
	RoleFraudRisk,
	RoleFinanceOps,
	RoleCategoryMerch,
	RoleLogisticsOps,
}

func IsValidStaffRole(role StaffRole) bool {
	_, ok := rolePolicies[role]
	return ok
}

func PolicyForRole(role StaffRole) (RolePolicy, bool) {
	p, ok := rolePolicies[role]
	if !ok {
		return RolePolicy{}, false
	}
	perms := make([]string, len(p.Permissions))
	copy(perms, p.Permissions)
	dashboards := make([]string, len(p.AllowedDashboards))
	copy(dashboards, p.AllowedDashboards)
	p.Permissions = perms
	p.AllowedDashboards = dashboards
	return p, true
}

func AllRolePolicies() []RolePolicy {
	out := make([]RolePolicy, 0, len(orderedRoles))
	for _, r := range orderedRoles {
		p, _ := PolicyForRole(r)
		out = append(out, p)
	}
	return out
}
