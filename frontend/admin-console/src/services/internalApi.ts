import type {
  AuditEntry,
  ExternalUser,
  Order,
  Payment,
  Product,
  RolePolicy,
  ServiceHealth,
  Shipment,
  Shop,
  Staff,
  StaffRole,
} from "../domain/types";
import { INTERNAL_ENDPOINTS } from "./endpoints";
import { request } from "./httpClient";

// Internal Operations API client. Talks exclusively to internal-admin-gateway configured via env.
export const internalApi = {
  login: (email: string, password: string) =>
    request<{ staff: Staff; access_token: string; expires_at: number }>(INTERNAL_ENDPOINTS.auth.login, {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  me: (token: string) => request<Staff>(INTERNAL_ENDPOINTS.auth.me, {}, token),

  rbacMatrix: (token: string) => request<RolePolicy[]>(INTERNAL_ENDPOINTS.rbac.matrix, {}, token),

  listUsers: (token: string) => request<ExternalUser[]>(INTERNAL_ENDPOINTS.users.list, {}, token),

  setUserStatus: (token: string, userId: string, status: "ACTIVE" | "FROZEN") =>
    request<ExternalUser>(
      INTERNAL_ENDPOINTS.users.status(userId),
      { method: "PATCH", body: JSON.stringify({ status }) },
      token
    ),

  listShops: (token: string) => request<Shop[]>(INTERNAL_ENDPOINTS.shops.list, {}, token),

  setShopActive: (token: string, shopId: string, active: boolean) =>
    request<Shop>(
      INTERNAL_ENDPOINTS.shops.status(shopId),
      { method: "PATCH", body: JSON.stringify({ active }) },
      token
    ),

  listProducts: (token: string) => request<Product[]>(INTERNAL_ENDPOINTS.products.list, {}, token),

  moderateProduct: (token: string, productId: string, status: "ACTIVE" | "BLOCKED", reason: string) =>
    request<Product>(
      INTERNAL_ENDPOINTS.products.moderate(productId),
      { method: "PATCH", body: JSON.stringify({ status, reason }) },
      token
    ),

  updateProductCategory: (token: string, productId: string, category: string) =>
    request<Product>(
      INTERNAL_ENDPOINTS.products.category(productId),
      { method: "PATCH", body: JSON.stringify({ category }) },
      token
    ),

  listOrders: (token: string) => request<Order[]>(INTERNAL_ENDPOINTS.orders.list, {}, token),

  overrideOrderStatus: (token: string, orderId: string, status: string) =>
    request<Order>(
      INTERNAL_ENDPOINTS.orders.status(orderId),
      { method: "PATCH", body: JSON.stringify({ status }) },
      token
    ),

  listPayments: (token: string) => request<Payment[]>(INTERNAL_ENDPOINTS.payments.list, {}, token),

  listShipments: (token: string) => request<Shipment[]>(INTERNAL_ENDPOINTS.shipments.list, {}, token),

  listStaff: (token: string) => request<Staff[]>(INTERNAL_ENDPOINTS.staff.list, {}, token),

  createStaff: (token: string, payload: { name: string; email: string; password: string; role: StaffRole }) =>
    request<Staff>(INTERNAL_ENDPOINTS.staff.list, { method: "POST", body: JSON.stringify(payload) }, token),

  setStaffActive: (token: string, staffId: string, active: boolean) =>
    request<Staff>(
      INTERNAL_ENDPOINTS.staff.status(staffId),
      { method: "PATCH", body: JSON.stringify({ active }) },
      token
    ),

  setStaffRole: (token: string, staffId: string, role: StaffRole) =>
    request<Staff>(
      INTERNAL_ENDPOINTS.staff.role(staffId),
      { method: "PATCH", body: JSON.stringify({ role }) },
      token
    ),

  listAuditLogs: (token: string, limit = 100) =>
    request<AuditEntry[]>(INTERNAL_ENDPOINTS.auditLogs(limit), {}, token),

  systemHealth: (token: string) => request<ServiceHealth[]>(INTERNAL_ENDPOINTS.system.health, {}, token),
};
