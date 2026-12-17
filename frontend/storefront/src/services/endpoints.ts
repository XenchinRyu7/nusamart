const enc = encodeURIComponent;

export const ENDPOINTS = {
  auth: {
    register: "/auth/register",
    login: "/auth/login",
    openShop: "/auth/open-shop",
    switchShop: "/auth/switch-shop",
  },
  shops: {
    members: (shopId: string) => `/shops/${enc(shopId)}/members`,
    member: (shopId: string, memberId: string) => `/shops/${enc(shopId)}/members/${enc(memberId)}`,
  },
  products: {
    list: "/products",
  },
  seller: {
    products: "/seller/products",
    product: (productId: string) => `/seller/products/${enc(productId)}`,
    orders: "/seller/orders",
    orderStatus: (orderId: string) => `/seller/orders/${enc(orderId)}/status`,
    shipments: "/seller/shipping/shipments",
  },
  cart: {
    root: "/cart",
    items: "/cart/items",
    item: (productId: string) => `/cart/items/${enc(productId)}`,
  },
  orders: {
    list: "/orders",
    status: (orderId: string) => `/orders/${enc(orderId)}/status`,
  },
  payments: {
    list: "/payments",
    pay: (paymentId: string) => `/payments/${enc(paymentId)}/pay`,
  },
  shipping: {
    rates: "/shipping/rates",
    shipments: "/shipping/shipments",
  },
} as const;
