import { Navigate, Route, Routes } from "react-router-dom";
import { useStorefrontApp } from "./hooks/useStorefrontApp";
import { Toast } from "./components/ui/Toast";
import { BuyerShell } from "./components/layout/BuyerShell";
import { SellerCenterRoute } from "./features/mitra/SellerCenterRoute";
import { LoginPage } from "./pages/LoginPage";
import { RegisterPage } from "./pages/RegisterPage";

export function App() {
  const app = useStorefrontApp();

  const sellerElement = !app.isAuthed ? (
    <Navigate to="/login" replace />
  ) : (
    <SellerCenterRoute
      user={app.user!}
      token={app.token}
      products={app.sellerProducts}
      orders={app.sellerOrders}
      shipments={app.shipments}
      members={app.shopMembers}
      selectedCourier={app.selectedCourier}
      onRefresh={() => app.refreshAll()}
      onNotify={app.notify}
      onLogout={app.logout}
    />
  );

  return (
    <>
      <Toast toast={app.toast} />

      <Routes>
        <Route
          path="/login"
          element={
            app.isAuthed ? (
              <Navigate to={app.user!.role === "SELLER" ? "/seller" : "/"} replace />
            ) : (
              <LoginPage onSuccess={app.persistSession} />
            )
          }
        />
        <Route
          path="/register"
          element={app.isAuthed ? <Navigate to="/" replace /> : <RegisterPage onSuccess={app.persistSession} />}
        />

        <Route path="/seller" element={sellerElement} />
        <Route path="/mitra" element={sellerElement} />

        <Route
          path="/*"
          element={!app.isAuthed ? <Navigate to="/login" replace /> : <BuyerShell app={app} />}
        />
      </Routes>
    </>
  );
}
