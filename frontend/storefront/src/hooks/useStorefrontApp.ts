import { useEffect, useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import type { Cart, Order, Payment, Product, Shipment, ShippingRate, ShopMember, User } from "../domain/types";
import type { ToastMessage } from "../components/ui/Toast";
import { api } from "../services/api";
import {
  defaultBuyerProfile,
  getPrimaryCity,
  getProfileCompleteness,
  loadBuyerProfile,
  saveBuyerProfile,
  saveShopMeta,
  type BuyerProfileData,
  type ShopOnboardingMeta,
} from "../utils/buyerProfile";

const SESSION_KEY = "nusamart_session_v1";
const WISHLIST_KEY = "nusamart_wishlist_v1";
const VOUCHERS_KEY = "nusamart_vouchers_v1";

function readSavedSession(): { user: User; token: string } | null {
  try {
    const raw = localStorage.getItem(SESSION_KEY);
    if (!raw) return null;
    const saved = JSON.parse(raw) as { user?: User; token?: string };
    return saved.user && saved.token ? { user: saved.user, token: saved.token } : null;
  } catch {
    localStorage.removeItem(SESSION_KEY);
    return null;
  }
}

function readStringArray(key: string): string[] {
  try {
    return JSON.parse(localStorage.getItem(key) || "[]") as string[];
  } catch {
    return [];
  }
}

export function useStorefrontApp() {
  const navigate = useNavigate();
  const initialSession = useMemo(() => readSavedSession(), []);

  const [user, setUser] = useState<User | null>(initialSession?.user ?? null);
  const [token, setToken] = useState(initialSession?.token ?? "");
  const [buyerProfile, setBuyerProfile] = useState<BuyerProfileData | null>(() =>
    initialSession?.user ? loadBuyerProfile(initialSession.user) : null
  );
  const [search, setSearch] = useState("");
  const [cartOpen, setCartOpen] = useState(false);

  const [products, setProducts] = useState<Product[]>([]);
  const [sellerProducts, setSellerProducts] = useState<Product[]>([]);
  const [sellerOrders, setSellerOrders] = useState<Order[]>([]);
  const [shopMembers, setShopMembers] = useState<ShopMember[]>([]);
  const [cart, setCart] = useState<Cart>({ buyer_id: "", items: [], total_idr: 0, total_items: 0 });
  const [orders, setOrders] = useState<Order[]>([]);
  const [payments, setPayments] = useState<Payment[]>([]);
  const [rates, setRates] = useState<ShippingRate[]>([]);
  const [shipments, setShipments] = useState<Shipment[]>([]);

  const [selectedCourier, setSelectedCourier] = useState("JNE_REG");
  const [selectedPayment, setSelectedPayment] = useState("VA_BCA");
  const [appliedVoucher, setAppliedVoucher] = useState("");
  const [wishlist, setWishlist] = useState<string[]>(() => readStringArray(WISHLIST_KEY));
  const [claimedVouchers, setClaimedVouchers] = useState<string[]>(() => readStringArray(VOUCHERS_KEY));

  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState("");
  const [checkoutBusy, setCheckoutBusy] = useState(false);
  const [toast, setToast] = useState<ToastMessage | null>(null);

  const notify = (type: "ok" | "err", text: string) => {
    setToast({ type, text });
    window.setTimeout(() => setToast(null), 4000);
  };

  const refreshAll = async (jwt = token, currentUser?: User | null) => {
    if (!jwt) return;
    setLoading(true);
    setLoadError("");
    try {
      const [prods, shippingRates, c, o, p, s] = await Promise.all([
        api.listProducts(),
        api.listShippingRates(),
        api.getCart(jwt),
        api.listOrders(jwt),
        api.listPayments(jwt),
        api.listShipments(jwt),
      ]);
      setProducts(prods);
      setRates(shippingRates);
      setCart(c);
      setOrders(o);
      setPayments(p);
      setShipments(s);

      const targetUser = currentUser ?? user;
      const perms = targetUser?.permissions ?? [];
      if (targetUser?.role === "SELLER") {
        const canReadCatalog = perms.length === 0 || perms.includes("shop:catalog:read");
        const canReadOrders = perms.length === 0 || perms.includes("shop:orders:read");
        const shopId = targetUser.active_shop_id;
        const [mp, mo, mbrs] = await Promise.all([
          canReadCatalog ? api.listSellerProducts(jwt) : Promise.resolve([]),
          canReadOrders ? api.listSellerOrders(jwt) : Promise.resolve([]),
          shopId ? api.listShopMembers(jwt, shopId).catch(() => []) : Promise.resolve([]),
        ]);
        setSellerProducts(mp);
        setSellerOrders(mo);
        setShopMembers(mbrs);
      } else {
        setSellerProducts([]);
        setSellerOrders([]);
        setShopMembers([]);
      }
    } catch (err) {
      setLoadError((err as Error).message);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    if (initialSession) {
      void refreshAll(initialSession.token, initialSession.user);
    }
  }, [initialSession]);

  const persistSession = (u: User, jwt: string) => {
    setUser(u);
    setToken(jwt);
    setBuyerProfile(loadBuyerProfile(u));
    localStorage.setItem(SESSION_KEY, JSON.stringify({ user: u, token: jwt }));
    void refreshAll(jwt, u);
  };

  const logout = () => {
    localStorage.removeItem(SESSION_KEY);
    setUser(null);
    setToken("");
    setBuyerProfile(null);
    navigate("/login");
  };

  const toggleWishlist = (productId: string) => {
    setWishlist((prev) => {
      const next = prev.includes(productId) ? prev.filter((id) => id !== productId) : [...prev, productId];
      localStorage.setItem(WISHLIST_KEY, JSON.stringify(next));
      return next;
    });
  };

  const claimVoucher = (code: string) => {
    setClaimedVouchers((prev) => {
      if (prev.includes(code)) {
        notify("ok", `Voucher ${code} sudah diklaim.`);
        return prev;
      }
      const next = [...prev, code];
      localStorage.setItem(VOUCHERS_KEY, JSON.stringify(next));
      setAppliedVoucher(code);
      notify("ok", `Voucher ${code} berhasil diklaim.`);
      return next;
    });
  };

  const saveProfile = (next: BuyerProfileData, message?: string) => {
    if (!user) return;
    setBuyerProfile(next);
    saveBuyerProfile(user.id, next);
    if (message) notify("ok", message);
  };

  const addToCart = async (p: Product, quantity = 1) => {
    try {
      const updated = await api.addToCart(token, {
        product_id: p.id,
        product_name: p.name,
        price_idr: p.price_idr,
        quantity,
      });
      setCart(updated);
      notify("ok", `Ditambahkan ke keranjang: ${p.name} (×${quantity})`);
    } catch (err) {
      notify("err", (err as Error).message);
    }
  };

  const buyNow = async (p: Product, quantity = 1) => {
    try {
      const updated = await api.addToCart(token, {
        product_id: p.id,
        product_name: p.name,
        price_idr: p.price_idr,
        quantity,
      });
      setCart(updated);
      setCartOpen(true);
    } catch (err) {
      notify("err", (err as Error).message);
    }
  };

  const removeFromCart = async (productId: string) => {
    try {
      const updated = await api.removeFromCart(token, productId);
      setCart(updated);
    } catch (err) {
      notify("err", (err as Error).message);
    }
  };

  const checkout = async (discountIdr: number) => {
    if (cart.items.length === 0) return;
    setCheckoutBusy(true);
    try {
      const shippingCost = rates.find((r) => r.code === selectedCourier)?.cost_idr ?? 18000;
      for (let idx = 0; idx < cart.items.length; idx++) {
        const item = cart.items[idx];
        const order = await api.createOrder(token, item.product_id, item.quantity);
        const appliedDiscount = idx === 0 ? discountIdr : 0;
        await api.createPayment(token, {
          order_id: order.id,
          method: selectedPayment,
          amount_idr: Math.max(0, order.total_price_idr + shippingCost - appliedDiscount),
        });
      }
      await api.clearCart(token);
      setAppliedVoucher("");
      setCartOpen(false);
      await refreshAll(token);
      navigate("/orders");
      notify("ok", "Checkout berhasil. Selesaikan pembayaran di halaman Daftar Transaksi.");
    } catch (err) {
      notify("err", (err as Error).message);
    } finally {
      setCheckoutBusy(false);
    }
  };

  const confirmPayment = async (payId: string) => {
    try {
      await api.confirmPayment(token, payId);
      await refreshAll(token);
      notify("ok", "Pembayaran berhasil. Dana ditahan di escrow dan pesanan diproses.");
    } catch (err) {
      notify("err", (err as Error).message);
    }
  };

  const dispatchShipment = async (orderId: string) => {
    try {
      const ship = await api.requestPickup(token, orderId, selectedCourier);
      await refreshAll(token);
      notify("ok", `Pickup kurir ${ship.courier} berhasil. Resi: ${ship.awb_number}`);
    } catch (err) {
      notify("err", (err as Error).message);
    }
  };

  const openShop = async (meta: ShopOnboardingMeta) => {
    try {
      const res = await api.openShop(token, {
        shop_name: meta.shopName,
        shop_city: meta.city,
      });
      if (res.user.active_shop_id) {
        saveShopMeta(res.user.active_shop_id, meta);
      }
      persistSession(res.user, res.access_token);
      navigate("/seller", { replace: true });
      notify("ok", `Toko "${meta.shopName}" aktif. Selamat datang di Seller Center.`);
    } catch (err) {
      notify("err", (err as Error).message);
    }
  };

  const activeProfile = useMemo(
    () => (user ? buyerProfile ?? defaultBuyerProfile(user) : null),
    [user, buyerProfile]
  );

  return {
    // Session
    user,
    token,
    isAuthed: Boolean(user && token),
    persistSession,
    logout,
    // Profile
    activeProfile,
    primaryCity: activeProfile ? getPrimaryCity(activeProfile) : "",
    profileIncompleteCount: activeProfile ? getProfileCompleteness(activeProfile).missing.length : 0,
    saveProfile,
    // Catalog & buyer data
    products,
    cart,
    orders,
    payments,
    rates,
    shipments,
    wishlist,
    claimedVouchers,
    // Seller data
    sellerProducts,
    sellerOrders,
    shopMembers,
    // UI state
    search,
    setSearch,
    cartOpen,
    setCartOpen,
    selectedCourier,
    setSelectedCourier,
    selectedPayment,
    setSelectedPayment,
    appliedVoucher,
    setAppliedVoucher,
    loading,
    loadError,
    checkoutBusy,
    toast,
    // Actions
    notify,
    refreshAll,
    toggleWishlist,
    claimVoucher,
    addToCart,
    buyNow,
    removeFromCart,
    checkout,
    confirmPayment,
    dispatchShipment,
    openShop,
  };
}

export type StorefrontAppState = ReturnType<typeof useStorefrontApp>;
