import { useMemo, useState } from "react";
import { useNavigate } from "react-router-dom";
import { ChevronRight } from "lucide-react";
import type { AuditEntry, ExternalUser, Order, Payment, Product, Shipment, Shop } from "../../domain/types";
import { formatIDR, formatIDRCompact, formatRelative } from "../../utils/format";
import {
  EmptyState,
  ErrorState,
  LinkAction,
  LoadingRows,
  MetricStrip,
  PageHeader,
  Section,
  Segmented,
  StateBadge,
  TableWrap,
} from "../../components/ui/ops";
import type { Tone } from "../../utils/labels";

interface OverviewPageProps {
  products: Product[];
  orders: Order[];
  payments: Payment[];
  shipments: Shipment[];
  users: ExternalUser[];
  shops: Shop[];
  auditLogs: AuditEntry[];
  loading: boolean;
  error: string;
  onRetry: () => void;
}

type Timeframe = "today" | "week" | "month" | "all";

const TIMEFRAME_LABELS: Record<Timeframe, string> = {
  today: "Hari ini",
  week: "7 hari",
  month: "30 hari",
  all: "Semua",
};

const W = 640;
const H = 220;
const PAD = { l: 44, r: 16, t: 16, b: 28 };

function GmvChart({ points }: { points: Array<{ label: string; value: number }> }) {
  const [hover, setHover] = useState<number | null>(null);
  const maxY = Math.max(...points.map((p) => p.value), 1) * 1.15;
  const iw = W - PAD.l - PAD.r;
  const ih = H - PAD.t - PAD.b;
  const x = (i: number) => PAD.l + (points.length === 1 ? iw / 2 : (i * iw) / (points.length - 1));
  const y = (v: number) => PAD.t + ih - (v / maxY) * ih;

  const line = points.map((p, i) => `${i ? "L" : "M"}${x(i).toFixed(1)},${y(p.value).toFixed(1)}`).join(" ");
  const area =
    points.length > 1 ? `${line} L${x(points.length - 1)},${PAD.t + ih} L${x(0)},${PAD.t + ih} Z` : "";

  return (
    <div className="relative">
      <svg
        viewBox={`0 0 ${W} ${H}`}
        className="h-[240px] w-full"
        role="img"
        aria-label="Tren GMV"
        onMouseLeave={() => setHover(null)}
      >
        <defs>
          <linearGradient id="gmvFill" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#0b7a4b" stopOpacity="0.14" />
            <stop offset="100%" stopColor="#0b7a4b" stopOpacity="0" />
          </linearGradient>
        </defs>
        {[0, 0.5, 1].map((r) => (
          <g key={r}>
            <line x1={PAD.l} x2={W - PAD.r} y1={y(maxY * r)} y2={y(maxY * r)} stroke="#efeff2" />
            <text x={PAD.l - 8} y={y(maxY * r) + 3} textAnchor="end" fontSize="10" fill="#a3a3ad" fontFamily="Geist Mono, monospace">
              {formatIDRCompact(Math.round(maxY * r)).replace("Rp ", "")}
            </text>
          </g>
        ))}
        {area && <path d={area} fill="url(#gmvFill)" />}
        {points.length > 1 && (
          <path d={line} fill="none" stroke="#0b7a4b" strokeWidth="1.75" strokeLinejoin="round" strokeLinecap="round" />
        )}
        {points.map((p, i) => (
          <g key={p.label}>
            <circle cx={x(i)} cy={y(p.value)} r="3" fill="#fff" stroke="#0b7a4b" strokeWidth="1.75" />
            <text x={x(i)} y={H - 8} textAnchor="middle" fontSize="10" fill="#8b8b95" fontFamily="Geist Mono, monospace">
              {p.label}
            </text>
            <rect
              x={x(i) - 24}
              y={PAD.t}
              width={48}
              height={ih}
              fill="transparent"
              onMouseEnter={() => setHover(i)}
            />
          </g>
        ))}
      </svg>
      {hover !== null && (
        <div className="pointer-events-none absolute right-2 top-2 rounded-md border border-line bg-surface px-2.5 py-1.5 text-[12px] shadow-[0_6px_20px_rgba(12,12,16,0.08)]">
          <span className="font-mono text-faint">{points[hover].label}</span>
          <span className="ml-3 font-mono font-medium text-ink">{formatIDR(points[hover].value)}</span>
        </div>
      )}
    </div>
  );
}

const TONE_DOT: Record<Tone, string> = {
  danger: "bg-danger",
  warn: "bg-warn",
  info: "bg-info",
  ok: "bg-ok",
  neutral: "bg-faint",
};

export function OverviewPage({ products, orders, payments, shipments, users, shops, loading, error, onRetry }: OverviewPageProps) {
  const navigate = useNavigate();
  const [timeframe, setTimeframe] = useState<Timeframe>("all");

  const scopedOrders = useMemo(() => {
    if (timeframe === "all") return orders;
    const now = Date.now();
    const ms =
      timeframe === "today" ? 86_400_000 : timeframe === "week" ? 7 * 86_400_000 : 30 * 86_400_000;
    return orders.filter((o) => now - new Date(o.created_at).getTime() <= ms);
  }, [orders, timeframe]);

  const gmv = scopedOrders.reduce((s, o) => s + o.total_price_idr, 0);
  const netRevenue = Math.round(gmv * 0.04);
  const orderCount = scopedOrders.length;
  const aov = orderCount > 0 ? Math.round(gmv / orderCount) : 0;

  const activeBuyers = users.filter((u) => u.status === "ACTIVE" && u.role === "BUYER").length;
  const activeMerchants = shops.filter((s) => s.active).length;
  const cancelled = scopedOrders.filter((o) => o.status === "CANCELLED").length;
  const disputed = scopedOrders.filter((o) => o.status === "DISPUTED").length;
  const pct = (n: number) => (orderCount ? `${((n / orderCount) * 100).toFixed(1).replace(".", ",")}%` : "0%");

  const chartPoints = useMemo(() => {
    if (scopedOrders.length === 0) return [];
    const buckets = new Map<string, number>();
    const sorted = [...scopedOrders].sort((a, b) => a.created_at.localeCompare(b.created_at));
    for (const o of sorted) {
      const d = new Date(o.created_at);
      const key = d.toLocaleDateString("id-ID", { day: "2-digit", month: "short" });
      buckets.set(key, (buckets.get(key) ?? 0) + o.total_price_idr);
    }
    return [...buckets.entries()].map(([label, value]) => ({ label, value }));
  }, [scopedOrders]);

  const queue = [
    { tone: "danger" as Tone, label: "Sengketa terbuka", count: disputed, to: "/orders" },
    { tone: "warn" as Tone, label: "Pembayaran tertunda", count: payments.filter((p) => p.status === "PENDING").length, to: "/finance" },
    { tone: "danger" as Tone, label: "Pengiriman gagal", count: shipments.filter((s) => s.status === "FAILED").length, to: "/logistics" },
    { tone: "warn" as Tone, label: "Menunggu pickup", count: shipments.filter((s) => s.status === "PICKUP_REQUESTED").length, to: "/logistics" },
    { tone: "info" as Tone, label: "Escrow ditahan", count: payments.filter((p) => p.escrow_status.startsWith("HELD")).length, to: "/finance" },
    { tone: "warn" as Tone, label: "Produk diblokir", count: products.filter((p) => p.status === "BLOCKED").length, to: "/moderation" },
    { tone: "danger" as Tone, label: "Akun dibekukan", count: users.filter((u) => u.status === "FROZEN").length, to: "/fraud" },
  ].filter((q) => q.count > 0);

  const categories = useMemo(() => {
    const map = new Map<string, { category: string; sku: number; stock: number; value: number }>();
    for (const p of products) {
      const cur = map.get(p.category) ?? { category: p.category, sku: 0, stock: 0, value: 0 };
      cur.sku += 1;
      cur.stock += p.stock;
      cur.value += p.price_idr * Math.max(1, p.stock);
      map.set(p.category, cur);
    }
    const list = [...map.values()].sort((a, b) => b.value - a.value);
    const total = list.reduce((s, c) => s + c.value, 0) || 1;
    return list.map((c) => ({ ...c, share: (c.value / total) * 100 }));
  }, [products]);

  const recent = useMemo(
    () => [...scopedOrders].sort((a, b) => b.created_at.localeCompare(a.created_at)).slice(0, 7),
    [scopedOrders]
  );

  const v = (s: string) => (loading && orders.length === 0 ? "—" : s);

  return (
    <div className="space-y-5">
      <PageHeader
        title="Overview"
        actions={
          <Segmented
            value={timeframe}
            onChange={setTimeframe}
            options={(Object.keys(TIMEFRAME_LABELS) as Timeframe[]).map((k) => ({
              value: k,
              label: TIMEFRAME_LABELS[k],
            }))}
          />
        }
      />

      {error && <ErrorState message={error} onRetry={onRetry} />}

      <div className="space-y-px overflow-hidden rounded-lg border border-line bg-line">
        <MetricStrip
          bare
          items={[
            { label: "GMV", value: v(formatIDRCompact(gmv)), onClick: () => navigate("/orders") },
            { label: "Net revenue", value: v(formatIDRCompact(netRevenue)), onClick: () => navigate("/finance") },
            { label: "Pesanan", value: v(orderCount.toLocaleString("id-ID")), onClick: () => navigate("/orders") },
            { label: "AOV", value: v(formatIDRCompact(aov)) },
          ]}
        />
        <MetricStrip
          bare
          size="sm"
          items={[
            { label: "Buyer aktif", value: v(activeBuyers.toLocaleString("id-ID")), onClick: () => navigate("/fraud") },
            { label: "Merchant aktif", value: v(activeMerchants.toLocaleString("id-ID")), onClick: () => navigate("/merchandising") },
            { label: "Cancel rate", value: v(pct(cancelled)), onClick: () => navigate("/orders") },
            { label: "Dispute rate", value: v(pct(disputed)), deltaTone: disputed ? "down" : "neutral", onClick: () => navigate("/orders") },
          ]}
        />
      </div>

      <div className="grid grid-cols-1 gap-5 xl:grid-cols-12">
        <Section title="GMV" className="xl:col-span-8" flush={chartPoints.length === 0}>
          {chartPoints.length === 0 ? (
            <EmptyState message="Belum ada data transaksi" />
          ) : (
            <GmvChart points={chartPoints} />
          )}
        </Section>

        <Section title="Perlu tindakan" count={queue.length} className="xl:col-span-4">
          {loading && orders.length === 0 ? (
            <LoadingRows rows={5} />
          ) : queue.length === 0 ? (
            <EmptyState message="Antrean kosong" />
          ) : (
            <ul className="divide-y divide-line">
              {queue.map((q) => (
                <li key={q.label}>
                  <button
                    type="button"
                    onClick={() => navigate(q.to)}
                    className="group flex h-12 w-full items-center gap-3 px-4 text-left transition-colors hover:bg-hover"
                  >
                    <span className={`h-1.5 w-1.5 shrink-0 rounded-full ${TONE_DOT[q.tone]}`} />
                    <span className="flex-1 truncate text-[13px] text-ink-2">{q.label}</span>
                    <span className="font-mono text-[15px] font-medium text-ink tnum">{q.count}</span>
                    <ChevronRight className="h-3.5 w-3.5 text-faint transition-colors group-hover:text-ink" />
                  </button>
                </li>
              ))}
            </ul>
          )}
        </Section>
      </div>

      <div className="grid grid-cols-1 gap-5 xl:grid-cols-12">
        <Section
          title="Kategori"
          count={categories.length}
          className="xl:col-span-4"
          action={<LinkAction onClick={() => navigate("/merchandising")}>Kelola</LinkAction>}
        >
          {categories.length === 0 ? (
            <EmptyState message="Belum ada katalog" />
          ) : (
            <TableWrap>
              <table className="ops-table">
                <thead>
                  <tr>
                    <th>Kategori</th>
                    <th className="num">SKU</th>
                    <th className="num">Stok</th>
                    <th className="w-[36%]">Porsi</th>
                  </tr>
                </thead>
                <tbody>
                  {categories.map((c) => (
                    <tr key={c.category}>
                      <td className="strong">{c.category}</td>
                      <td className="num">{c.sku}</td>
                      <td className="num">{c.stock.toLocaleString("id-ID")}</td>
                      <td>
                        <div className="flex items-center gap-2">
                          <div className="h-1 flex-1 overflow-hidden rounded-full bg-subtle">
                            <div className="h-full rounded-full bg-ink" style={{ width: `${c.share}%` }} />
                          </div>
                          <span className="w-9 text-right font-mono text-[12px] text-ink">{Math.round(c.share)}%</span>
                        </div>
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </TableWrap>
          )}
        </Section>

        <Section
          title="Pesanan terbaru"
          className="xl:col-span-8"
          action={<LinkAction onClick={() => navigate("/orders")}>Semua</LinkAction>}
        >
          {loading && orders.length === 0 ? (
            <LoadingRows rows={6} />
          ) : recent.length === 0 ? (
            <EmptyState message="Belum ada pesanan" />
          ) : (
            <TableWrap>
              <table className="ops-table">
                <thead>
                  <tr>
                    <th>Order</th>
                    <th>Produk</th>
                    <th className="num">Total</th>
                    <th>Status</th>
                    <th className="num">Waktu</th>
                  </tr>
                </thead>
                <tbody>
                  {recent.map((o) => (
                    <tr key={o.id} className="cursor-pointer" onClick={() => navigate("/orders")}>
                      <td className="id">{o.id}</td>
                      <td className="strong max-w-[200px] truncate">
                        {o.product_name}
                        {o.quantity > 1 && <span className="ml-1 font-mono text-[12px] text-faint">×{o.quantity}</span>}
                      </td>
                      <td className="num text-ink">{formatIDR(o.total_price_idr)}</td>
                      <td>
                        <StateBadge domain="order" value={o.status} />
                      </td>
                      <td className="num text-[12px] text-muted">{formatRelative(o.created_at)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </TableWrap>
          )}
        </Section>
      </div>
    </div>
  );
}
