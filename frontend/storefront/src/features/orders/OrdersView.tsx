import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { AlertTriangle, Package, Star, Store, Truck } from "lucide-react";
import type { Order, Payment, Shipment } from "../../domain/types";
import { formatIDR } from "../../utils/format";
import { Badge, Button } from "../../components/ui/primitives";
import { OrderTimeline } from "../../components/ui/OrderTimeline";

interface OrdersViewProps {
  orders: Order[];
  payments: Payment[];
  shipments: Shipment[];
  loading: boolean;
  error: string;
  onRetry: () => void;
  onConfirmPayment: (paymentId: string) => void;
  onDispatchShipment: (orderId: string) => void;
  onNotify: (type: "ok" | "err", text: string) => void;
}

type OrderTab = "ALL" | "PENDING_PAYMENT" | "PROCESSING" | "SHIPPED" | "DONE";

const STATUS_LABEL: Record<Order["status"], string> = {
  PENDING_PAYMENT: "Menunggu Bayar",
  PROCESSING: "Diproses Penjual",
  SHIPPED: "Sedang Dikirim",
  DELIVERED: "Tiba di Tujuan",
  COMPLETED: "Selesai",
  CANCELLED: "Dibatalkan",
  DISPUTED: "Dalam Komplain",
};

const statusVariant = (status: Order["status"]) => {
  if (status === "COMPLETED" || status === "DELIVERED" || status === "SHIPPED") return "success" as const;
  if (status === "PROCESSING") return "neutral" as const;
  if (status === "PENDING_PAYMENT") return "warning" as const;
  return "destructive" as const;
};

export function OrdersView({
  orders,
  payments,
  shipments,
  loading,
  error,
  onRetry,
  onConfirmPayment,
  onDispatchShipment,
  onNotify,
}: OrdersViewProps) {
  const [tab, setTab] = useState<OrderTab>("ALL");
  const [reviewOrderId, setReviewOrderId] = useState<string | null>(null);
  const [reviewStars, setReviewStars] = useState(5);
  const [reviewText, setReviewText] = useState("");
  const [reviewedIds, setReviewedIds] = useState<string[]>([]);

  const [complainOrderId, setComplainOrderId] = useState<string | null>(null);
  const [complainReason, setComplainReason] = useState("Barang tidak sesuai pesanan");
  const [complainedIds, setComplainedIds] = useState<string[]>([]);

  const filtered = useMemo(() => {
    if (tab === "ALL") return orders;
    if (tab === "DONE") return orders.filter((o) => o.status === "DELIVERED" || o.status === "COMPLETED");
    return orders.filter((o) => o.status === tab);
  }, [orders, tab]);

  const counts = useMemo(
    () => ({
      ALL: orders.length,
      PENDING_PAYMENT: orders.filter((o) => o.status === "PENDING_PAYMENT").length,
      PROCESSING: orders.filter((o) => o.status === "PROCESSING").length,
      SHIPPED: orders.filter((o) => o.status === "SHIPPED").length,
      DONE: orders.filter((o) => o.status === "DELIVERED" || o.status === "COMPLETED").length,
    }),
    [orders]
  );

  return (
    <section className="space-y-5">
      <div className="border-b border-[#E5E7EB]">
        <h1 className="pb-3 text-lg font-bold tracking-tight text-[#111827]">Daftar Transaksi</h1>
        <div className="flex items-center gap-5 overflow-x-auto">
          {(
            [
              ["ALL", "Semua"],
              ["PENDING_PAYMENT", "Belum Bayar"],
              ["PROCESSING", "Diproses"],
              ["SHIPPED", "Dikirim"],
              ["DONE", "Selesai"],
            ] as Array<[OrderTab, string]>
          ).map(([key, label]) => {
            const active = tab === key;
            return (
              <button
                key={key}
                type="button"
                onClick={() => setTab(key)}
                className={`inline-flex h-9 shrink-0 items-center gap-1.5 border-b-2 text-xs font-semibold transition-colors ${
                  active
                    ? "border-[#00AA5B] text-[#008A48]"
                    : "border-transparent text-[#6B7280] hover:text-[#111827]"
                }`}
              >
                <span>{label}</span>
                {counts[key] > 0 && (
                  <span className="rounded bg-[#F3F4F6] px-1.5 py-0.5 text-[10px] font-bold text-[#4B5563]">
                    {counts[key]}
                  </span>
                )}
              </button>
            );
          })}
        </div>
      </div>

      {loading && (
        <div role="status" className="space-y-3">
          {[1, 2].map((n) => (
            <div key={n} className="rounded-lg border border-[#E5E7EB] bg-white p-4 space-y-2.5">
              <div className="h-3.5 w-44 rounded bg-[#E5E7EB]" />
              <div className="h-4 w-64 rounded bg-[#F3F4F6]" />
            </div>
          ))}
        </div>
      )}

      {!loading && error && (
        <div className="rounded-lg border border-[#E5E7EB] bg-white p-6 text-center space-y-3">
          <p className="text-sm font-medium text-[#B91C1C]">{error}</p>
          <Button variant="outline" size="sm" onClick={onRetry}>
            Muat ulang transaksi
          </Button>
        </div>
      )}

      {!loading && !error && filtered.length === 0 && (
        <div className="rounded-xl border border-[#E5E7EB] bg-white p-12 text-center space-y-2">
          <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-[#F3F4F6] text-[#9CA3AF]">
            <Package className="h-5 w-5" />
          </div>
          <p className="text-sm font-semibold text-[#111827]">Belum ada transaksi</p>
          <p className="text-xs text-[#6B7280]">Transaksi pada kategori ini akan muncul di sini.</p>
        </div>
      )}

      {!loading && !error && filtered.length > 0 && (
        <div className="space-y-3">
          {filtered.map((o) => {
            const pay = payments.find((p) => p.order_id === o.id);
            const ship = shipments.find((s) => s.order_id === o.id);
            const canReview = (o.status === "DELIVERED" || o.status === "COMPLETED") && !reviewedIds.includes(o.id);
            const canComplain = (o.status === "SHIPPED" || o.status === "DELIVERED") && !complainedIds.includes(o.id);

            return (
              <article key={o.id} className="rounded-lg border border-[#E5E7EB] bg-white">
                {/* Order Header */}
                <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#F3F4F6] px-4 py-2.5 text-xs">
                  <div className="flex flex-wrap items-center gap-2">
                    <span className="inline-flex items-center gap-1 font-semibold text-[#111827]">
                      <Store className="h-3.5 w-3.5 text-[#00AA5B]" />
                      {o.merchant_id || "Toko"}
                    </span>
                    <span className="text-[#D0D5DD]">·</span>
                    <span className="font-mono text-[11px] text-[#6B7280]">{o.id}</span>
                  </div>
                  <div className="flex items-center gap-1.5">
                    {pay?.escrow_status === "HELD_IN_ESCROW" && (
                      <Badge variant="neutral">Dana Dijaga Escrow</Badge>
                    )}
                    <Badge variant={statusVariant(o.status)}>{STATUS_LABEL[o.status] ?? o.status}</Badge>
                  </div>
                </div>

                {/* Product Body */}
                <div className="p-4 space-y-3">
                  <div className="flex flex-col justify-between gap-4 sm:flex-row sm:items-center">
                    <div className="flex items-start gap-3">
                      <Link
                        to={`/product/${o.product_id}`}
                        className="flex h-14 w-14 shrink-0 items-center justify-center rounded-md border border-[#E5E7EB] bg-[#F4F5F7] text-[#9CA3AF]"
                      >
                        <Package className="h-5 w-5" />
                      </Link>
                      <div className="space-y-1">
                        <Link
                          to={`/product/${o.product_id}`}
                          className="block text-sm font-semibold text-[#111827] hover:text-[#008A48]"
                        >
                          {o.product_name}
                        </Link>
                        <div className="text-xs text-[#6B7280] tabular-nums">
                          {o.quantity} barang · Subtotal {formatIDR(o.total_price_idr)}
                        </div>
                        {pay && (
                          <div className="text-[11px] text-[#4B5563]">
                            {pay.method.replace("_", " ")}:{" "}
                            <code className="font-mono font-semibold text-[#111827]">{pay.virtual_number}</code>
                          </div>
                        )}
                      </div>
                    </div>

                    <div className="flex items-center justify-between border-t border-[#F3F4F6] pt-3 sm:block sm:border-t-0 sm:pt-0 sm:text-right">
                      <div className="text-[11px] text-[#6B7280]">Total Belanja</div>
                      <div className="text-base font-extrabold tabular-nums text-[#111827]">
                        {formatIDR(pay?.amount_idr ?? o.total_price_idr)}
                      </div>
                    </div>
                  </div>

                  {/* Order Timeline */}
                  <OrderTimeline status={o.status} />

                  {/* Shipment Tracking Strip */}
                  {ship && (
                    <div className="flex flex-wrap items-center gap-2 rounded-md bg-[#F9FAFB] px-3 py-2 text-xs text-[#374151]">
                      <Truck className="h-3.5 w-3.5 text-[#00AA5B] shrink-0" />
                      <span className="font-semibold">{ship.courier}</span>
                      <span>· Resi</span>
                      <code className="font-mono font-bold text-[#111827]">{ship.awb_number}</code>
                      <span className="text-[#6B7280]">({ship.status})</span>
                    </div>
                  )}

                  {/* Actions Row */}
                  <div className="flex flex-wrap items-center justify-end gap-2 pt-1">
                    {o.status === "PENDING_PAYMENT" && pay && (
                      <Button size="sm" onClick={() => onConfirmPayment(pay.id)}>
                        Bayar via {pay.method.replace("_", " ")}
                      </Button>
                    )}
                    {o.status === "PROCESSING" && !ship && (
                      <Button size="sm" variant="outline" onClick={() => onDispatchShipment(o.id)}>
                        Request Pickup Kurir
                      </Button>
                    )}
                    {canComplain && (
                      <Button
                        size="sm"
                        variant="outline"
                        onClick={() => {
                          setComplainOrderId(complainOrderId === o.id ? null : o.id);
                          setReviewOrderId(null);
                        }}
                      >
                        <AlertTriangle className="h-3.5 w-3.5" />
                        <span>Komplain</span>
                      </Button>
                    )}
                    {canReview && (
                      <Button
                        size="sm"
                        onClick={() => {
                          setReviewOrderId(reviewOrderId === o.id ? null : o.id);
                          setComplainOrderId(null);
                        }}
                      >
                        <Star className="h-3.5 w-3.5" />
                        <span>Beri Ulasan</span>
                      </Button>
                    )}
                    {reviewedIds.includes(o.id) && (
                      <span className="text-xs font-semibold text-[#008A48]">Ulasan terkirim</span>
                    )}
                    {complainedIds.includes(o.id) && (
                      <span className="text-xs font-semibold text-[#B91C1C]">Tiket komplain diteruskan ke Pusat Resolusi</span>
                    )}
                  </div>

                  {/* Inline Review Form */}
                  {reviewOrderId === o.id && (
                    <div className="rounded-md border border-[#E5E7EB] bg-[#F9FAFB] p-3.5 space-y-2.5">
                      <div className="flex items-center justify-between">
                        <span className="text-xs font-bold text-[#111827]">Tulis Ulasan Produk</span>
                        <div className="flex items-center gap-1">
                          {[1, 2, 3, 4, 5].map((s) => (
                            <button
                              key={s}
                              type="button"
                              onClick={() => setReviewStars(s)}
                              aria-label={`Bintang ${s}`}
                              className="p-0.5"
                            >
                              <Star
                                className={`h-4 w-4 ${
                                  s <= reviewStars ? "fill-[#F59E0B] text-[#F59E0B]" : "text-[#D0D5DD]"
                                }`}
                              />
                            </button>
                          ))}
                        </div>
                      </div>
                      <textarea
                        rows={2}
                        value={reviewText}
                        onChange={(e) => setReviewText(e.target.value)}
                        placeholder="Bagaimana kualitas barang dan kecepatan pengiriman?"
                        className="w-full rounded-md border border-[#D0D5DD] bg-white px-3 py-2 text-xs text-[#111827] focus:border-[#00AA5B] focus:outline-none"
                      />
                      <div className="flex justify-end gap-2">
                        <Button size="sm" variant="outline" onClick={() => setReviewOrderId(null)}>
                          Batal
                        </Button>
                        <Button
                          size="sm"
                          onClick={() => {
                            setReviewedIds((prev) => [...prev, o.id]);
                            setReviewOrderId(null);
                            setReviewText("");
                            onNotify("ok", `Ulasan bintang ${reviewStars} untuk ${o.product_name} berhasil dikirim.`);
                          }}
                        >
                          Kirim Ulasan
                        </Button>
                      </div>
                    </div>
                  )}

                  {/* Inline Complain Form */}
                  {complainOrderId === o.id && (
                    <div className="rounded-md border border-[#FECACA] bg-[#FEF2F2] p-3.5 space-y-2.5">
                      <div className="text-xs font-bold text-[#991B1B]">Ajukan Komplain ke Pusat Resolusi</div>
                      <select
                        value={complainReason}
                        onChange={(e) => setComplainReason(e.target.value)}
                        className="h-9 w-full rounded-md border border-[#FCA5A5] bg-white px-3 text-xs text-[#111827]"
                      >
                        <option value="Barang tidak sesuai pesanan">Barang tidak sesuai pesanan</option>
                        <option value="Barang rusak / cacat saat tiba">Barang rusak / cacat saat tiba</option>
                        <option value="Paket belum diterima melewati estimasi">Paket belum diterima melewati estimasi</option>
                        <option value="Jumlah barang kurang">Jumlah barang kurang</option>
                      </select>
                      <div className="flex justify-end gap-2">
                        <Button size="sm" variant="outline" onClick={() => setComplainOrderId(null)}>
                          Batal
                        </Button>
                        <Button
                          size="sm"
                          onClick={() => {
                            setComplainedIds((prev) => [...prev, o.id]);
                            setComplainOrderId(null);
                            onNotify("ok", `Komplain ${o.id} (${complainReason}) tercatat untuk ditinjau CS Resolusi.`);
                          }}
                        >
                          Kirim Komplain
                        </Button>
                      </div>
                    </div>
                  )}
                </div>
              </article>
            );
          })}
        </div>
      )}
    </section>
  );
}
