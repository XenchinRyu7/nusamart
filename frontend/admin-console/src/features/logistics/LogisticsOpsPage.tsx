import { useMemo } from "react";
import type { Order, Shipment } from "../../domain/types";
import { formatIDR, formatTimestamp } from "../../utils/format";
import { StatusTag } from "../../components/ui/primitives";
import { EmptyState, LoadingRows, MetricStrip, PageHeader, Section, StateBadge, TableWrap } from "../../components/ui/ops";

interface LogisticsOpsPageProps {
  shipments: Shipment[];
  orders: Order[];
  loading: boolean;
}

export function LogisticsOpsPage({ shipments, orders, loading }: LogisticsOpsPageProps) {
  const inTransit = shipments.filter((s) => s.status === "IN_TRANSIT").length;
  const delivered = shipments.filter((s) => s.status === "DELIVERED").length;
  const failed = shipments.filter((s) => s.status === "FAILED").length;
  const shippedOrders = orders.filter((o) => o.status === "SHIPPED" || o.status === "DELIVERED").length;

  const courierSummary = useMemo(() => {
    const map = new Map<string, { courier: string; total: number; delivered: number; failed: number }>();
    for (const s of shipments) {
      const cur = map.get(s.courier) ?? { courier: s.courier, total: 0, delivered: 0, failed: 0 };
      cur.total += 1;
      if (s.status === "DELIVERED") cur.delivered += 1;
      if (s.status === "FAILED") cur.failed += 1;
      map.set(s.courier, cur);
    }
    return [...map.values()].map((c) => {
      const completed = c.delivered + c.failed;
      const rate = completed > 0 ? (c.delivered / completed) * 100 : null;
      return { ...c, rate };
    });
  }, [shipments]);

  const completedTotal = delivered + failed;
  const overallSla = completedTotal > 0 ? `${((delivered / completedTotal) * 100).toFixed(1).replace(".", ",")}%` : "—";

  return (
    <div className="space-y-5">
      <PageHeader title="Logistik" />

      <MetricStrip
        items={[
          { label: "Tingkat terkirim", value: overallSla },
          { label: "Total resi", value: String(shipments.length) },
          { label: "Dalam pengiriman", value: String(inTransit || shippedOrders) },
          { label: "Gagal kirim", value: String(failed), deltaTone: failed > 0 ? "down" : "neutral" },
        ]}
      />

      <Section title="Performa ekspedisi" count={courierSummary.length}>
        {courierSummary.length === 0 ? (
          <EmptyState message="Belum ada data pengiriman" />
        ) : (
          <TableWrap>
            <table className="ops-table">
              <thead>
                <tr>
                  <th>Ekspedisi</th>
                  <th className="num">Resi</th>
                  <th className="w-[32%]">Terkirim</th>
                  <th>Status</th>
                </tr>
              </thead>
              <tbody>
                {courierSummary.map((c) => {
                  const pct = c.rate ?? 0;
                  const ok = c.failed === 0;
                  return (
                    <tr key={c.courier}>
                      <td className="strong">{c.courier}</td>
                      <td className="num">{c.total}</td>
                      <td>
                        {c.rate === null ? (
                          <span className="text-muted">Dalam proses</span>
                        ) : (
                          <div className="flex items-center gap-2.5">
                            <div className="h-1 flex-1 overflow-hidden rounded-full bg-subtle">
                              <div className={`h-full rounded-full ${ok ? "bg-ink" : "bg-warn"}`} style={{ width: `${pct}%` }} />
                            </div>
                            <span className="w-12 text-right font-mono text-[12px] text-ink">
                              {pct.toFixed(1).replace(".", ",")}%
                            </span>
                          </div>
                        )}
                      </td>
                      <td>
                        <StatusTag tone={ok ? "ok" : "warn"}>{ok ? "Normal" : "Pantau"}</StatusTag>
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </TableWrap>
        )}
      </Section>

      <Section title="Daftar resi" count={shipments.length}>
        {loading && shipments.length === 0 ? (
          <LoadingRows rows={5} />
        ) : shipments.length === 0 ? (
          <EmptyState message="Belum ada resi" />
        ) : (
          <TableWrap>
            <table className="ops-table">
              <thead>
                <tr>
                  <th>Shipment</th>
                  <th>Order</th>
                  <th>Kurir</th>
                  <th>No. resi</th>
                  <th className="num">Ongkir</th>
                  <th>Status</th>
                  <th className="num">Dibuat</th>
                </tr>
              </thead>
              <tbody>
                {shipments.map((s) => (
                  <tr key={s.id}>
                    <td className="id">{s.id}</td>
                    <td className="id">{s.order_id}</td>
                    <td className="strong">{s.courier}</td>
                    <td className="font-mono text-[12px] text-ink-2">{s.awb_number}</td>
                    <td className="num text-ink">{formatIDR(s.cost_idr)}</td>
                    <td>
                      <StateBadge domain="shipment" value={s.status} />
                    </td>
                    <td className="num text-[12px] text-muted">{formatTimestamp(s.created_at)}</td>
                  </tr>
                ))}
              </tbody>
            </table>
          </TableWrap>
        )}
      </Section>
    </div>
  );
}
