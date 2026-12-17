import type {
  Cart,
  CartItem,
  Order,
  Payment,
  Product,
  Shipment,
  ShippingRate,
  ShopMember,
  ShopRole,
  ShopTier,
  User,
} from "../domain/types";
import { ENDPOINTS } from "./endpoints";
import { request } from "./httpClient";

// Public DMZ API client. Targets only public-api-gateway configured via env.
export const api = {
  register: (payload: { name: string; email: string; password: string }) =>
    request<{ user: User; access_token: string; expires_at: number }>(ENDPOINTS.auth.register, {
      method: "POST",
      body: JSON.stringify(payload),
    }),

  login: (email: string, password: string) =>
    request<{ user: User; access_token: string; expires_at: number }>(ENDPOINTS.auth.login, {
      method: "POST",
      body: JSON.stringify({ email, password }),
    }),

  openShop: (token: string, payload: { shop_name: string; shop_city: string; tier?: ShopTier }) =>
    request<{ user: User; access_token: string; expires_at: number }>(
      ENDPOINTS.auth.openShop,
      { method: "POST", body: JSON.stringify(payload) },
      token
    ),

  switchShop: (token: string, shopId: string) =>
    request<{ user: User; access_token: string; expires_at: number }>(
      ENDPOINTS.auth.switchShop,
      { method: "POST", body: JSON.stringify({ shop_id: shopId }) },
      token
    ),

  listShopMembers: (token: string, shopId: string) =>
    request<ShopMember[]>(ENDPOINTS.shops.members(shopId), {}, token),

  addShopMember: (token: string, shopId: string, payload: { email: string; role: ShopRole }) =>
    request<ShopMember>(
      ENDPOINTS.shops.members(shopId),
      { method: "POST", body: JSON.stringify(payload) },
      token
    ),

  updateShopMember: (token: string, shopId: string, memberId: string, payload: { role?: ShopRole; active?: boolean }) =>
    request<ShopMember>(
      ENDPOINTS.shops.member(shopId, memberId),
      { method: "PATCH", body: JSON.stringify(payload) },
      token
    ),

  removeShopMember: (token: string, shopId: string, memberId: string) =>
    request<{ removed: string }>(ENDPOINTS.shops.member(shopId, memberId), { method: "DELETE" }, token),

  listProducts: () => request<Product[]>(ENDPOINTS.products.list),

  createProduct: (
    token: string,
    payload: { name: string; category: string; description: string; price_idr: number; stock: number }
  ) =>
    request<Product>(ENDPOINTS.seller.products, { method: "POST", body: JSON.stringify(payload) }, token),

  listSellerProducts: (token: string) => request<Product[]>(ENDPOINTS.seller.products, {}, token),

  updateSellerProduct: (
    token: string,
    productId: string,
    payload: { name?: string; category?: string; description?: string; price_idr?: number; stock?: number }
  ) =>
    request<Product>(
      ENDPOINTS.seller.product(productId),
      { method: "PATCH", body: JSON.stringify(payload) },
      token
    ),

  deleteSellerProduct: (token: string, productId: string) =>
    request<{ deleted: string }>(ENDPOINTS.seller.product(productId), { method: "DELETE" }, token),

  listSellerOrders: (token: string) => request<Order[]>(ENDPOINTS.seller.orders, {}, token),

  updateSellerOrderStatus: (token: string, orderId: string, status: Order["status"]) =>
    request<Order>(
      ENDPOINTS.seller.orderStatus(orderId),
      { method: "PATCH", body: JSON.stringify({ status }) },
      token
    ),

  updateOrderStatus: (token: string, orderId: string, status: Order["status"]) =>
    request<Order>(
      ENDPOINTS.orders.status(orderId),
      { method: "PATCH", body: JSON.stringify({ status }) },
      token
    ),

  getCart: (token: string) => request<Cart>(ENDPOINTS.cart.root, {}, token),

  addToCart: (token: string, item: CartItem) =>
    request<Cart>(ENDPOINTS.cart.items, { method: "POST", body: JSON.stringify(item) }, token),

  removeFromCart: (token: string, productId: string) =>
    request<Cart>(ENDPOINTS.cart.item(productId), { method: "DELETE" }, token),

  clearCart: (token: string) => request<{ status: string }>(ENDPOINTS.cart.root, { method: "DELETE" }, token),

  createOrder: (token: string, productId: string, quantity: number) =>
    request<Order>(
      ENDPOINTS.orders.list,
      { method: "POST", body: JSON.stringify({ product_id: productId, quantity }) },
      token
    ),

  listOrders: (token: string) => request<Order[]>(ENDPOINTS.orders.list, {}, token),

  createPayment: (token: string, payload: { order_id: string; method: string; amount_idr: number }) =>
    request<Payment>(ENDPOINTS.payments.list, { method: "POST", body: JSON.stringify(payload) }, token),

  listPayments: (token: string) => request<Payment[]>(ENDPOINTS.payments.list, {}, token),

  confirmPayment: (token: string, paymentId: string) =>
    request<Payment>(ENDPOINTS.payments.pay(paymentId), { method: "POST" }, token),

  listShippingRates: () => request<ShippingRate[]>(ENDPOINTS.shipping.rates),

  listShipments: (token: string) => request<Shipment[]>(ENDPOINTS.shipping.shipments, {}, token),

  requestPickup: (token: string, orderId: string, courierCode: string) =>
    request<Shipment>(
      ENDPOINTS.shipping.shipments,
      { method: "POST", body: JSON.stringify({ order_id: orderId, courier_code: courierCode }) },
      token
    ),

  requestSellerPickup: (token: string, orderId: string, courierCode: string) =>
    request<Shipment>(
      ENDPOINTS.seller.shipments,
      { method: "POST", body: JSON.stringify({ order_id: orderId, courier_code: courierCode }) },
      token
    ),
};
