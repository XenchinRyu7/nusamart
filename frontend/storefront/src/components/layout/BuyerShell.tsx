import { Navigate, Route, Routes } from "react-router-dom";
import type { StorefrontAppState } from "../../hooks/useStorefrontApp";
import { Navbar } from "./Navbar";
import { MobileBottomNav } from "./MobileBottomNav";
import { CatalogView } from "../../features/catalog/CatalogView";
import { ProductDetailPage } from "../../features/catalog/ProductDetailPage";
import { WishlistPage } from "../../features/wishlist/WishlistPage";
import { OrdersView } from "../../features/orders/OrdersView";
import { ProfileView } from "../../features/profile/ProfileView";
import { OpenShopView } from "../../features/mitra/OpenShopView";
import { CartDrawer } from "../../features/cart/CartDrawer";

export function BuyerShell({ app }: { app: StorefrontAppState }) {
  const user = app.user!;

  return (
    <div className="min-h-screen bg-[#F9FAFB] text-[#111827]">
      <Navbar
        user={user}
        displayName={app.activeProfile?.fullName || user.name}
        primaryCity={app.primaryCity}
        search={app.search}
        cartCount={app.cart.total_items}
        orders={app.orders}
        wishlistCount={app.wishlist.length}
        profileIncompleteCount={app.profileIncompleteCount}
        onSearchChange={app.setSearch}
        onOpenCart={() => app.setCartOpen(true)}
        onLogout={app.logout}
      />

      <main className="mx-auto max-w-6xl px-4 py-5 pb-20 sm:px-6 sm:py-6 md:pb-10">
        <Routes>
          <Route
            path="/"
            element={
              <CatalogView
                products={app.products}
                loading={app.loading}
                error={app.loadError}
                search={app.search}
                wishlist={app.wishlist}
                claimedVouchers={app.claimedVouchers}
                onToggleWishlist={app.toggleWishlist}
                onClaimVoucher={app.claimVoucher}
                onRetry={() => void app.refreshAll()}
                onAddToCart={(p) => void app.addToCart(p, 1)}
              />
            }
          />
          <Route
            path="/product/:productId"
            element={
              <ProductDetailPage
                products={app.products}
                rates={app.rates}
                primaryCity={app.primaryCity}
                wishlist={app.wishlist}
                loading={app.loading}
                onToggleWishlist={app.toggleWishlist}
                onAddToCart={app.addToCart}
                onBuyNow={app.buyNow}
                onShareCopied={() => app.notify("ok", "Tautan produk disalin.")}
              />
            }
          />
          <Route
            path="/wishlist"
            element={
              <WishlistPage
                products={app.products}
                wishlist={app.wishlist}
                onToggleWishlist={app.toggleWishlist}
                onAddToCart={(p) => void app.addToCart(p, 1)}
              />
            }
          />
          <Route
            path="/orders"
            element={
              <OrdersView
                orders={app.orders}
                payments={app.payments}
                shipments={app.shipments}
                loading={app.loading}
                error={app.loadError}
                onRetry={() => void app.refreshAll()}
                onConfirmPayment={(payId) => void app.confirmPayment(payId)}
                onDispatchShipment={(orderId) => void app.dispatchShipment(orderId)}
                onNotify={app.notify}
              />
            }
          />
          <Route
            path="/profile"
            element={
              <ProfileView
                user={user}
                profile={app.activeProfile!}
                onSaveProfile={app.saveProfile}
              />
            }
          />
          <Route
            path="/open-shop"
            element={
              user.role === "SELLER" ? (
                <Navigate to="/seller" replace />
              ) : (
                <OpenShopView defaultPhone={app.activeProfile?.phone} onUpgrade={app.openShop} />
              )
            }
          />
          <Route path="*" element={<Navigate to="/" replace />} />
        </Routes>
      </main>

      <MobileBottomNav cartCount={app.cart.total_items} onOpenCart={() => app.setCartOpen(true)} />

      <CartDrawer
        open={app.cartOpen}
        cart={app.cart}
        rates={app.rates}
        selectedCourier={app.selectedCourier}
        selectedPayment={app.selectedPayment}
        claimedVouchers={app.claimedVouchers}
        appliedVoucher={app.appliedVoucher}
        submitting={app.checkoutBusy}
        onClose={() => app.setCartOpen(false)}
        onSelectCourier={app.setSelectedCourier}
        onSelectPayment={app.setSelectedPayment}
        onSelectVoucher={app.setAppliedVoucher}
        onRemoveItem={(productId) => void app.removeFromCart(productId)}
        onCheckout={(discountIdr) => void app.checkout(discountIdr)}
      />
    </div>
  );
}
