import { Navigate } from "react-router-dom";
import type { Order, Product, Shipment, ShopMember, ShopRole, User } from "../../domain/types";
import { api } from "../../services/api";
import { SellerCenterView } from "./SellerCenterView";

interface SellerCenterRouteProps {
  user: User;
  token: string;
  products: Product[];
  orders: Order[];
  shipments: Shipment[];
  members: ShopMember[];
  selectedCourier: string;
  onRefresh: () => Promise<void>;
  onNotify: (type: "ok" | "err", text: string) => void;
  onLogout: () => void;
}

export function SellerCenterRoute({
  user,
  token,
  products,
  orders,
  shipments,
  members,
  selectedCourier,
  onRefresh,
  onNotify,
  onLogout,
}: SellerCenterRouteProps) {
  if (user.role !== "SELLER") {
    return <Navigate to="/open-shop" replace />;
  }

  const runAction = async (action: () => Promise<void>, successMessage: string) => {
    try {
      await action();
      await onRefresh();
      onNotify("ok", successMessage);
    } catch (err) {
      onNotify("err", (err as Error).message);
    }
  };

  return (
    <SellerCenterView
      user={user}
      products={products}
      orders={orders}
      shipments={shipments}
      members={members}
      onCreateProduct={(payload) =>
        runAction(async () => {
          await api.createProduct(token, payload);
        }, "Produk berhasil dipublikasikan ke katalog.")
      }
      onUpdateProduct={(id, payload) =>
        runAction(async () => {
          await api.updateSellerProduct(token, id, payload);
        }, `SKU ${id} berhasil diperbarui.`)
      }
      onDeleteProduct={(id) =>
        runAction(async () => {
          await api.deleteSellerProduct(token, id);
        }, `SKU ${id} dihapus dari katalog.`)
      }
      onDispatchOrder={async (orderId) => {
        try {
          const ship = await api.requestSellerPickup(token, orderId, selectedCourier);
          await onRefresh();
          onNotify("ok", `Resi ${ship.awb_number} diterbitkan (${ship.courier}).`);
        } catch (err) {
          onNotify("err", (err as Error).message);
        }
      }}
      onMarkDelivered={(orderId) =>
        runAction(async () => {
          await api.updateSellerOrderStatus(token, orderId, "DELIVERED");
        }, `Pesanan ${orderId} ditandai tiba.`)
      }
      onAddMember={(email: string, role: ShopRole) =>
        runAction(async () => {
          await api.addShopMember(token, user.active_shop_id!, { email, role });
        }, `${email} ditambahkan sebagai ${role}.`)
      }
      onUpdateMemberRole={(memberId: string, role: ShopRole) =>
        runAction(async () => {
          await api.updateShopMember(token, user.active_shop_id!, memberId, { role });
        }, "Peran anggota diperbarui.")
      }
      onRemoveMember={(memberId: string) =>
        runAction(async () => {
          await api.removeShopMember(token, user.active_shop_id!, memberId);
        }, "Anggota dihapus dari tim toko.")
      }
      onWithdrawRequest={(amount, bank) => {
        onNotify("ok", `Permintaan tarik saldo Rp ${amount.toLocaleString("id-ID")} ke ${bank} sedang diproses.`);
      }}
      onLogout={onLogout}
    />
  );
}
