import { useEffect, useMemo, useState } from "react";
import { Navigate, Route, Routes, useNavigate } from "react-router-dom";
import type { Cart, Order, Payment, Product, Shipment, ShippingRate, ShopMember, User } from "./domain/types";
import { api } from "./services/api";
import { LoginPage } from "./pages/LoginPage";
import { RegisterPage } from "./pages/RegisterPage";
import { Navbar } from "./components/layout/Navbar";
import { MobileBottomNav } from "./components/layout/MobileBottomNav";
import { Toast, type ToastMessage } from "./components/ui/Toast";
import { CatalogView } from "./features/catalog/CatalogView";
import { ProductDetailPage } from "./features/catalog/ProductDetailPage";
import { WishlistPage } from "./features/wishlist/WishlistPage";
import { CartDrawer } from "./features/cart/CartDrawer";
import { OrdersView } from "./features/orders/OrdersView";
import { ProfileView } from "./features/profile/ProfileView";
import { SellerCenterRoute } from "./features/mitra/SellerCenterRoute";
import { OpenShopView } from "./features/mitra/OpenShopView";
import {
  defaultBuyerProfile,
  getPrimaryCity,
  getProfileCompleteness,
  loadBuyerProfile,
  saveBuyerProfile,
  saveShopMeta,
  type BuyerProfileData,
} from "./utils/buyerProfile";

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

export function App() {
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
  const [wishlist, setWishlist] = useState<string[]>(() => {
    try {
      return JSON.parse(localStorage.getItem(WISHLIST_KEY) || "[]") as string[];
    } catch {
      return [];
    }
  });
  const [claimedVouchers, setClaimedVouchers] = useState<string[]>(() => {
    try {
      return JSON.parse(localStorage.getItem(VOUCHERS_KEY) || "[]") as string[];
    } catch {
      return [];
    }
  });

  const [loading, setLoading] = useState(false);
  const [loadError, setLoadError] = useState("");
  const [checkoutBusy, setCheckoutBusy] = useState(false);
  const [toast, setToast] = useState<ToastMessage | null>(null);

  const notify = (type: "ok" | "err", text: string) => {
    setToast({ type, text });
    window.setTimeout(() => setToast(null), 4000);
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

  const handleAddToCart = async (p: Product, quantity = 1) => {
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

  const handleBuyNow = async (p: Product, quantity = 1) => {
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

  const refreshAll = async (jwt: string, currentUser?: User | null) => {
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

  const handleSaveProfile = (next: BuyerProfileData, message?: string) => {
    if (!user) return;
    setBuyerProfile(next);
    saveBuyerProfile(user.id, next);
    if (message) notify("ok", message);
  };

  const handleLogout = () => {
    localStorage.removeItem(SESSION_KEY);
    setUser(null);
    setToken("");
    setBuyerProfile(null);
    navigate("/login");
  };

  const isAuthed = Boolean(user && token);
  const activeProfile = useMemo(
    () => (user ? buyerProfile ?? defaultBuyerProfile(user) : null),
    [user, buyerProfile]
  );
  const primaryCity = activeProfile ? getPrimaryCity(activeProfile) : "";
  const completeness = activeProfile ? getProfileCompleteness(activeProfile) : { done: 0, total: 0, missing: [] };

  const sellerRouteElement = !isAuthed ? (
    <Navigate to="/login" replace />
  ) : (
    <SellerCenterRoute
      user={user!}
      token={token}
      products={sellerProducts}
      orders={sellerOrders}
      shipments={shipments}
      members={shopMembers}
      selectedCourier={selectedCourier}
      onRefresh={() => refreshAll(token, user)}
      onNotify={notify}
      onLogout={handleLogout}
    />
  );

  return (
    <>
      <Toast toast={toast} />

      <Routes>
        <Route
          path="/login"
          element={
            isAuthed ? (
              <Navigate to={user!.role === "SELLER" ? "/seller" : "/"} replace />
            ) : (
              <LoginPage onSuccess={persistSession} />
            )
          }
        />
        <Route
          path="/register"
          element={isAuthed ? <Navigate to="/" replace /> : <RegisterPage onSuccess={persistSession} />}
        />

        {/* Dedicated Full-Bleed Seller Center routes */}
        <Route path="/seller" element={sellerRouteElement} />
        <Route path="/mitra" element={sellerRouteElement} />

        {/* Buyer Storefront Routes */}
        <Route
          path="/*"
          element={
            !isAuthed ? (
              <Navigate to="/login" replace />
            ) : (
              <div className="min-h-screen bg-[#F9FAFB] text-[#111827]">
                <Navbar
                  user={user!}
                  displayName={activeProfile?.fullName || user!.name}
                  primaryCity={primaryCity}
                  search={search}
                  cartCount={cart.total_items}
                  orders={orders}
                  wishlistCount={wishlist.length}
                  profileIncompleteCount={completeness.missing.length}
                  onSearchChange={setSearch}
                  onOpenCart={() => setCartOpen(true)}
                  onLogout={handleLogout}
                />

                <main className="mx-auto max-w-6xl px-4 py-5 pb-20 sm:px-6 sm:py-6 md:pb-10">
                  <Routes>
                    <Route
                      path="/"
                      element={
                        <CatalogView
                          products={products}
                          loading={loading}
                          error={loadError}
                          search={search}
                          wishlist={wishlist}
                          claimedVouchers={claimedVouchers}
                          onToggleWishlist={toggleWishlist}
                          onClaimVoucher={claimVoucher}
                          onRetry={() => void refreshAll(token)}
                          onAddToCart={(p) => void handleAddToCart(p, 1)}
                        />
                      }
                    />
                    <Route
                      path="/product/:productId"
                      element={
                        <ProductDetailPage
                          products={products}
                          rates={rates}
                          primaryCity={primaryCity}
                          wishlist={wishlist}
                          loading={loading}
                          onToggleWishlist={toggleWishlist}
                          onAddToCart={handleAddToCart}
                          onBuyNow={handleBuyNow}
                          onShareCopied={() => notify("ok", "Tautan produk disalin.")}
                        />
                      }
                    />
                    <Route
                      path="/wishlist"
                      element={
                        <WishlistPage
                          products={products}
                          wishlist={wishlist}
                          onToggleWishlist={toggleWishlist}
                          onAddToCart={(p) => void handleAddToCart(p, 1)}
                        />
                      }
                    />
                    <Route
                      path="/orders"
                      element={
                        <OrdersView
                          orders={orders}
                          payments={payments}
                          shipments={shipments}
                          loading={loading}
                          error={loadError}
                          onRetry={() => void refreshAll(token)}
                          onConfirmPayment={async (payId) => {
                            try {
                              await api.confirmPayment(token, payId);
                              await refreshAll(token);
                              notify("ok", "Pembayaran berhasil. Dana ditahan di escrow dan pesanan diproses.");
                            } catch (err) {
                              notify("err", (err as Error).message);
                            }
                          }}
                          onDispatchShipment={async (orderId) => {
                            try {
                              const ship = await api.requestPickup(token, orderId, selectedCourier);
                              await refreshAll(token);
                              notify("ok", `Pickup kurir ${ship.courier} berhasil. Resi: ${ship.awb_number}`);
                            } catch (err) {
                              notify("err", (err as Error).message);
                            }
                          }}
                          onNotify={notify}
                        />
                      }
                    />
                    <Route
                      path="/profile"
                      element={
                        <ProfileView
                          user={user!}
                          profile={activeProfile!}
                          onSaveProfile={handleSaveProfile}
                        />
                      }
                    />
                    <Route
                      path="/open-shop"
                      element={
                        user!.role === "SELLER" ? (
                          <Navigate to="/seller" replace />
                        ) : (
                          <OpenShopView
                            defaultPhone={activeProfile?.phone}
                            onUpgrade={async (meta) => {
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
                            }}
                          />
                        )
                      }
                    />
                    <Route path="*" element={<Navigate to="/" replace />} />
                  </Routes>
                </main>

                <MobileBottomNav cartCount={cart.total_items} onOpenCart={() => setCartOpen(true)} />

                <CartDrawer
                  open={cartOpen}
                  cart={cart}
                  rates={rates}
                  selectedCourier={selectedCourier}
                  selectedPayment={selectedPayment}
                  claimedVouchers={claimedVouchers}
                  appliedVoucher={appliedVoucher}
                  submitting={checkoutBusy}
                  onClose={() => setCartOpen(false)}
                  onSelectCourier={setSelectedCourier}
                  onSelectPayment={setSelectedPayment}
                  onSelectVoucher={setAppliedVoucher}
                  onRemoveItem={async (productId) => {
                    try {
                      const updated = await api.removeFromCart(token, productId);
                      setCart(updated);
                    } catch (err) {
                      notify("err", (err as Error).message);
                    }
                  }}
                  onCheckout={async (discountIdr) => {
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
                  }}
                />
              </div>
            )
          }
        />
      </Routes>
    </>
  );
}
