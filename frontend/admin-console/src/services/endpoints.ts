const enc = encodeURIComponent;

export const INTERNAL_ENDPOINTS = {
  auth: {
    login: "/auth/login",
    me: "/auth/me",
  },
  rbac: {
    matrix: "/rbac/matrix",
  },
  users: {
    list: "/users",
    status: (userId: string) => `/users/${enc(userId)}/status`,
  },
  shops: {
    list: "/shops",
    status: (shopId: string) => `/shops/${enc(shopId)}/status`,
  },
  products: {
    list: "/products",
    moderate: (productId: string) => `/products/${enc(productId)}/moderate`,
    category: (productId: string) => `/products/${enc(productId)}/category`,
  },
  orders: {
    list: "/orders",
    status: (orderId: string) => `/orders/${enc(orderId)}/status`,
  },
  payments: {
    list: "/payments",
  },
  shipments: {
    list: "/shipments",
  },
  staff: {
    list: "/staff",
    status: (staffId: string) => `/staff/${enc(staffId)}/status`,
    role: (staffId: string) => `/staff/${enc(staffId)}/role`,
  },
  auditLogs: (limit: number) => `/audit-logs?limit=${enc(String(limit))}`,
  system: {
    health: "/system/health",
  },
} as const;
