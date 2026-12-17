import { useEffect } from "react";
import { Package, Trash2, X } from "lucide-react";
import type { Cart, ShippingRate } from "../../domain/types";
import { formatIDR } from "../../utils/format";
import { Button } from "../../components/ui/primitives";

interface CartDrawerProps {
  open: boolean;
  cart: Cart | null;
  rates: ShippingRate[];
  selectedCourier: string;
  selectedPayment: string;
  submitting: boolean;
  onSelectCourier: (code: string) => void;
  onSelectPayment: (method: string) => void;
  onRemoveItem: (productId: string) => void;
  onCheckout: () => void;
  onClose: () => void;
}

export function CartDrawer({
  open,
  cart,
  rates,
  selectedCourier,
  selectedPayment,
  submitting,
  onSelectCourier,
  onSelectPayment,
  onRemoveItem,
  onCheckout,
  onClose,
}: CartDrawerProps) {
  useEffect(() => {
    if (!open) return;
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === "Escape") onClose();
    };
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [open, onClose]);

  if (!open) return null;

  const rate = rates.find((r) => r.code === selectedCourier) ?? rates[0];
  const shippingCost = rate?.cost_idr ?? 0;
  const subtotal = cart?.total_idr ?? 0;
  const grandTotal = subtotal + shippingCost;

  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-labelledby="cart-drawer-title"
      className="fixed inset-0 z-50 flex justify-end bg-[#111827]/40"
    >
      <div className="flex h-full w-full max-w-md flex-col bg-white shadow-xl">
        <div className="flex items-center justify-between border-b border-[#E5E7EB] px-5 py-3.5">
          <h2 id="cart-drawer-title" className="text-sm font-bold text-[#111827]">
            Keranjang Belanja
          </h2>
          <Button variant="ghost" size="icon" onClick={onClose} aria-label="Tutup keranjang">
            <X aria-hidden="true" className="h-4 w-4" />
          </Button>
        </div>

        <div className="flex-1 overflow-y-auto p-5 space-y-5">
          {!cart || cart.items.length === 0 ? (
            <div className="py-16 text-center space-y-1.5">
              <p className="text-sm font-semibold text-[#111827]">Keranjang masih kosong</p>
              <p className="text-xs text-[#6B7280]">Pilih produk dari katalog untuk mulai berbelanja.</p>
            </div>
          ) : (
            <>
              <ul className="divide-y divide-[#F3F4F6] border border-[#E5E7EB] rounded-lg">
                {cart.items.map((item) => (
                  <li key={item.product_id} className="flex items-center justify-between gap-3 p-3">
                    <div className="flex items-center gap-3 min-w-0">
                      <span className="flex h-11 w-11 shrink-0 items-center justify-center rounded border border-[#E5E7EB] bg-[#F4F5F7] text-[#9CA3AF]">
                        <Package className="h-4 w-4" />
                      </span>
                      <div className="min-w-0">
                        <div className="truncate text-xs font-semibold text-[#111827]">{item.product_name}</div>
                        <div className="text-xs text-[#6B7280] tabular-nums">
                          {formatIDR(item.price_idr)} × {item.quantity}
                        </div>
                      </div>
                    </div>
                    <Button
                      variant="ghost"
                      size="icon"
                      onClick={() => onRemoveItem(item.product_id)}
                      aria-label={`Hapus ${item.product_name} dari keranjang`}
                    >
                      <Trash2 aria-hidden="true" className="h-4 w-4 text-[#B91C1C]" />
                    </Button>
                  </li>
                ))}
              </ul>

              {rates.length > 0 && (
                <fieldset className="space-y-2 border-t border-[#E5E7EB] pt-4">
                  <legend className="text-xs font-semibold text-[#374151]">Kurir Pengiriman</legend>
                  <div className="space-y-1.5">
                    {rates.map((r) => (
                      <label
                        key={r.code}
                        className={`flex min-h-10 cursor-pointer items-center justify-between rounded-lg border px-3 py-2 text-xs ${
                          (rate?.code ?? "") === r.code
                            ? "border-[#00AA5B] bg-[#EBFBF3]/60"
                            : "border-[#E5E7EB] hover:bg-[#F9FAFB]"
                        }`}
                      >
                        <span className="flex items-center gap-2">
                          <input
                            type="radio"
                            name="courier"
                            checked={(rate?.code ?? "") === r.code}
                            onChange={() => onSelectCourier(r.code)}
                          />
                          <span className="font-semibold text-[#111827]">
                            {r.courier} {r.service}
                          </span>
                          <span className="text-[#6B7280]">({r.eta_days})</span>
                        </span>
                        <span className="font-semibold tabular-nums text-[#111827]">{formatIDR(r.cost_idr)}</span>
                      </label>
                    ))}
                  </div>
                </fieldset>
              )}

              <fieldset className="space-y-2 border-t border-[#E5E7EB] pt-4">
                <legend className="text-xs font-semibold text-[#374151]">Metode Pembayaran</legend>
                <div className="grid grid-cols-3 gap-2">
                  {["VA_BCA", "VA_MANDIRI", "QRIS"].map((m) => (
                    <button
                      key={m}
                      type="button"
                      aria-pressed={selectedPayment === m}
                      onClick={() => onSelectPayment(m)}
                      className={`min-h-10 rounded-lg border text-xs font-semibold transition-colors ${
                        selectedPayment === m
                          ? "border-[#00AA5B] bg-[#00AA5B] text-white"
                          : "border-[#D0D5DD] bg-white text-[#374151] hover:bg-[#F9FAFB]"
                      }`}
                    >
                      {m.replace("_", " ")}
                    </button>
                  ))}
                </div>
              </fieldset>
            </>
          )}
        </div>

        {cart && cart.items.length > 0 && (
          <div className="border-t border-[#E5E7EB] bg-[#F9FAFB] p-4 space-y-3">
            <div className="space-y-1.5 text-xs">
              <div className="flex justify-between text-[#4B5563]">
                <span>Subtotal produk</span>
                <span className="tabular-nums font-medium">{formatIDR(subtotal)}</span>
              </div>
              <div className="flex justify-between text-[#4B5563]">
                <span>Ongkos kirim{rate ? ` (${rate.courier})` : ""}</span>
                <span className="tabular-nums font-medium">{formatIDR(shippingCost)}</span>
              </div>
              <div className="flex justify-between border-t border-[#E5E7EB] pt-2 text-sm font-bold text-[#111827]">
                <span>Total Tagihan</span>
                <span className="tabular-nums">{formatIDR(grandTotal)}</span>
              </div>
            </div>
            <Button className="w-full" disabled={submitting} onClick={onCheckout}>
              {submitting ? "Membuat pesanan..." : "Checkout & Buat Tagihan"}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
