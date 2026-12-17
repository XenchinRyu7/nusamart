import { useEffect, useMemo, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import {
  ArrowLeft,
  ChevronRight,
  Heart,
  MapPin,
  Minus,
  Package,
  Plus,
  Share2,
  Store,
  Truck,
} from "lucide-react";
import type { Product, ShippingRate } from "../../domain/types";
import { formatIDR } from "../../utils/format";
import { Button } from "../../components/ui/primitives";

interface ProductDetailPageProps {
  products: Product[];
  rates: ShippingRate[];
  primaryCity: string;
  wishlist: string[];
  loading: boolean;
  onToggleWishlist: (productId: string) => void;
  onAddToCart: (product: Product, quantity: number) => Promise<void>;
  onBuyNow: (product: Product, quantity: number) => Promise<void>;
  onShareCopied: () => void;
}

export function ProductDetailPage({
  products,
  rates,
  primaryCity,
  wishlist,
  loading,
  onToggleWishlist,
  onAddToCart,
  onBuyNow,
  onShareCopied,
}: ProductDetailPageProps) {
  const { productId } = useParams<{ productId: string }>();
  const navigate = useNavigate();
  const [qty, setQty] = useState(1);
  const [note, setNote] = useState("");
  const [showNote, setShowNote] = useState(false);
  const [infoTab, setInfoTab] = useState<"detail" | "spec" | "reviews">("detail");
  const [busy, setBusy] = useState(false);

  const product = useMemo(() => products.find((p) => p.id === productId) ?? null, [products, productId]);
  const related = useMemo(
    () => products.filter((p) => p.id !== productId).slice(0, 4),
    [products, productId]
  );

  useEffect(() => {
    setQty(1);
    setNote("");
    setShowNote(false);
    setInfoTab("detail");
    window.scrollTo({ top: 0, behavior: "smooth" });
  }, [productId]);

  if (loading && !product) {
    return (
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12">
        <div className="lg:col-span-4 aspect-square rounded-xl bg-[#E5E7EB] animate-pulse" />
        <div className="lg:col-span-5 space-y-3">
          <div className="h-6 w-3/4 rounded bg-[#E5E7EB] animate-pulse" />
          <div className="h-8 w-1/3 rounded bg-[#E5E7EB] animate-pulse" />
          <div className="h-24 w-full rounded bg-[#F3F4F6] animate-pulse" />
        </div>
        <div className="lg:col-span-3 h-64 rounded-xl bg-[#E5E7EB] animate-pulse" />
      </div>
    );
  }

  if (!product) {
    return (
      <section className="rounded-xl border border-[#E5E7EB] bg-white p-12 text-center space-y-3">
        <h1 className="text-base font-bold text-[#111827]">Produk tidak ditemukan</h1>
        <p className="text-xs text-[#6B7280]">Produk mungkin sudah dihapus atau tautan tidak valid.</p>
        <div className="pt-2">
          <Button variant="outline" size="sm" onClick={() => navigate("/")}>
            <ArrowLeft className="h-3.5 w-3.5" />
            Kembali ke Beranda
          </Button>
        </div>
      </section>
    );
  }

  const wished = wishlist.includes(product.id);
  const cheapestRate = rates.length > 0 ? Math.min(...rates.map((r) => r.cost_idr)) : null;
  const maxQty = Math.max(1, product.stock);

  const handleShare = async () => {
    try {
      await navigator.clipboard.writeText(window.location.href);
      onShareCopied();
    } catch {
      onShareCopied();
    }
  };

  return (
    <div className="space-y-8">
      {/* Breadcrumb */}
      <nav aria-label="Breadcrumb" className="flex flex-wrap items-center gap-1.5 text-xs text-[#6B7280]">
        <Link to="/" className="hover:text-[#008A48]">
          Beranda
        </Link>
        <ChevronRight className="h-3.5 w-3.5 text-[#9CA3AF]" />
        <Link to="/" className="hover:text-[#008A48]">
          {product.category}
        </Link>
        <ChevronRight className="h-3.5 w-3.5 text-[#9CA3AF]" />
        <span className="truncate font-medium text-[#111827] max-w-md">{product.name}</span>
      </nav>

      {/* Main 3-Column PDP Grid */}
      <div className="grid grid-cols-1 gap-6 lg:grid-cols-12 items-start">
        {/* Column 1: Product Media Placeholder */}
        <div className="lg:col-span-4 space-y-3">
          <div className="relative flex aspect-square items-center justify-center overflow-hidden rounded-xl border border-[#E5E7EB] bg-[#F4F5F7] text-[#9CA3AF]">
            <Package className="h-14 w-14" strokeWidth={1.25} />
            {product.stock <= 5 && product.stock > 0 && (
              <span className="absolute left-3 top-3 rounded-md bg-[#FEF3C7] px-2 py-1 text-[11px] font-bold text-[#B45309]">
                Sisa {product.stock}
              </span>
            )}
            {product.stock <= 0 && (
              <span className="absolute left-3 top-3 rounded-md bg-[#111827]/85 px-2 py-1 text-[11px] font-bold text-white">
                Stok Habis
              </span>
            )}
          </div>
        </div>

        {/* Column 2: Product Information, Store & Shipping */}
        <div className="lg:col-span-5 space-y-5">
          <div className="space-y-2">
            <h1 className="text-xl font-bold leading-snug text-[#111827]">{product.name}</h1>
            <div className="text-xs text-[#6B7280]">{product.category}</div>
            <div className="pt-1 text-3xl font-extrabold tabular-nums text-[#111827]">
              {formatIDR(product.price_idr)}
            </div>
          </div>

          {/* Info Tabs: Detail / Spesifikasi / Ulasan */}
          <div className="border-t border-[#E5E7EB]">
            <div className="flex items-center gap-6 border-b border-[#E5E7EB]">
              {(
                [
                  ["detail", "Detail"],
                  ["spec", "Spesifikasi"],
                  ["reviews", "Ulasan (0)"],
                ] as const
              ).map(([key, label]) => (
                <button
                  key={key}
                  type="button"
                  onClick={() => setInfoTab(key)}
                  className={`h-10 border-b-2 text-xs font-semibold transition-colors ${
                    infoTab === key
                      ? "border-[#00AA5B] text-[#008A48]"
                      : "border-transparent text-[#6B7280] hover:text-[#111827]"
                  }`}
                >
                  {label}
                </button>
              ))}
            </div>

            {infoTab === "detail" && (
              <div className="space-y-3 pt-4 text-xs">
                <dl className="grid grid-cols-2 gap-y-2 text-[#4B5563]">
                  <dt className="text-[#6B7280]">Min. Pemesanan</dt>
                  <dd className="font-medium text-[#111827]">1 Buah</dd>
                  <dt className="text-[#6B7280]">Kategori</dt>
                  <dd className="font-medium text-[#008A48]">{product.category}</dd>
                  <dt className="text-[#6B7280]">SKU</dt>
                  <dd className="font-mono text-[#111827]">{product.id}</dd>
                </dl>
                <p className="border-t border-[#F3F4F6] pt-3 leading-relaxed text-[#374151]">
                  {product.description || "Belum ada deskripsi produk."}
                </p>
              </div>
            )}

            {infoTab === "spec" && (
              <dl className="divide-y divide-[#F3F4F6] pt-2 text-xs">
                {[
                  ["Kode Produk", product.id],
                  ["Kategori", product.category],
                  ["Stok Tersedia", `${product.stock} unit`],
                  ["Merchant ID", product.merchant_id],
                ].map(([k, v]) => (
                  <div key={k} className="flex justify-between gap-4 py-2.5">
                    <dt className="text-[#6B7280]">{k}</dt>
                    <dd className="font-medium text-[#111827]">{v}</dd>
                  </div>
                ))}
              </dl>
            )}

            {infoTab === "reviews" && (
              <div className="py-8 text-center text-xs text-[#6B7280]">
                Belum ada ulasan untuk produk ini.
              </div>
            )}
          </div>

          {/* Merchant Info */}
          <div className="flex items-center justify-between gap-3 rounded-xl border border-[#E5E7EB] bg-white p-4">
            <div className="flex items-center gap-3 min-w-0">
              <span className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#111827] text-white">
                <Store className="h-4 w-4" />
              </span>
              <div className="min-w-0">
                <div className="truncate text-sm font-bold text-[#111827]">Toko ({product.merchant_id})</div>
                <div className="mt-0.5 text-[11px] text-[#6B7280]">Penjual terdaftar di NusaMart</div>
              </div>
            </div>
          </div>

          {/* Shipping Estimate */}
          {cheapestRate !== null && (
            <div className="rounded-xl border border-[#E5E7EB] bg-white p-4 space-y-2 text-xs">
              <div className="font-bold text-[#111827]">Pengiriman</div>
              {primaryCity && (
                <div className="flex items-center gap-2 text-[#4B5563]">
                  <MapPin className="h-3.5 w-3.5 shrink-0 text-[#6B7280]" />
                  <span>
                    Tujuan <strong className="font-semibold text-[#111827]">{primaryCity}</strong>
                  </span>
                </div>
              )}
              <div className="flex items-center gap-2 text-[#4B5563]">
                <Truck className="h-3.5 w-3.5 shrink-0 text-[#00AA5B]" />
                <span>
                  Ongkir mulai <strong className="font-semibold text-[#111827]">{formatIDR(cheapestRate)}</strong>
                </span>
              </div>
            </div>
          )}
        </div>

        {/* Column 3: Sticky Purchase Card */}
        <aside className="lg:col-span-3 lg:sticky lg:top-28">
          <div className="rounded-xl border border-[#E5E7EB] bg-white p-4 space-y-4">
            <h2 className="text-sm font-bold text-[#111827]">Atur jumlah</h2>

            <div className="flex items-center gap-3">
              <div className="inline-flex items-center rounded-lg border border-[#D0D5DD]">
                <button
                  type="button"
                  onClick={() => setQty((q) => Math.max(1, q - 1))}
                  disabled={qty <= 1 || product.stock <= 0}
                  aria-label="Kurangi jumlah"
                  className="flex h-8 w-8 items-center justify-center text-[#4B5563] hover:bg-[#F3F4F6] disabled:opacity-40"
                >
                  <Minus className="h-3.5 w-3.5" />
                </button>
                <span className="w-9 text-center text-xs font-bold tabular-nums text-[#111827]">{qty}</span>
                <button
                  type="button"
                  onClick={() => setQty((q) => Math.min(maxQty, q + 1))}
                  disabled={qty >= maxQty || product.stock <= 0}
                  aria-label="Tambah jumlah"
                  className="flex h-8 w-8 items-center justify-center text-[#4B5563] hover:bg-[#F3F4F6] disabled:opacity-40"
                >
                  <Plus className="h-3.5 w-3.5" />
                </button>
              </div>
              <span className="text-xs text-[#6B7280]">
                Stok <strong className="text-[#111827] tabular-nums">{product.stock}</strong>
              </span>
            </div>

            {showNote ? (
              <input
                value={note}
                onChange={(e) => setNote(e.target.value)}
                placeholder="Catatan untuk penjual"
                className="h-9 w-full rounded-lg border border-[#D0D5DD] px-3 text-xs text-[#111827] placeholder:text-[#9CA3AF] focus:border-[#00AA5B] focus:outline-none"
              />
            ) : (
              <button
                type="button"
                onClick={() => setShowNote(true)}
                className="text-xs font-semibold text-[#008A48] hover:underline"
              >
                + Tambah catatan
              </button>
            )}

            <div className="flex items-baseline justify-between border-t border-[#F3F4F6] pt-3">
              <span className="text-xs text-[#6B7280]">Subtotal</span>
              <span className="text-lg font-extrabold tabular-nums text-[#111827]">
                {formatIDR(product.price_idr * qty)}
              </span>
            </div>

            <div className="space-y-2">
              <Button
                className="w-full"
                disabled={product.stock <= 0 || busy}
                onClick={async () => {
                  setBusy(true);
                  try {
                    await onAddToCart(product, qty);
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                <Plus className="h-4 w-4" />
                <span>{product.stock > 0 ? "Keranjang" : "Stok Habis"}</span>
              </Button>
              <Button
                variant="outline"
                className="w-full border-[#00AA5B] text-[#008A48] hover:bg-[#EBFBF3]"
                disabled={product.stock <= 0 || busy}
                onClick={async () => {
                  setBusy(true);
                  try {
                    await onBuyNow(product, qty);
                  } finally {
                    setBusy(false);
                  }
                }}
              >
                Beli Langsung
              </Button>
            </div>

            <div className="grid grid-cols-2 divide-x divide-[#E5E7EB] border-t border-[#F3F4F6] pt-3 text-xs">
              <button
                type="button"
                onClick={() => onToggleWishlist(product.id)}
                className="flex items-center justify-center gap-1.5 font-semibold text-[#4B5563] hover:text-[#111827]"
              >
                <Heart className={`h-3.5 w-3.5 ${wished ? "fill-[#E11D48] text-[#E11D48]" : ""}`} />
                <span>{wished ? "Difavoritkan" : "Favorit"}</span>
              </button>
              <button
                type="button"
                onClick={() => void handleShare()}
                className="flex items-center justify-center gap-1.5 font-semibold text-[#4B5563] hover:text-[#111827]"
              >
                <Share2 className="h-3.5 w-3.5" />
                <span>Bagikan</span>
              </button>
            </div>
          </div>
        </aside>
      </div>

      {/* Related Products */}
      {related.length > 0 && (
        <section className="space-y-4 border-t border-[#E5E7EB] pt-6">
          <h2 className="text-base font-bold text-[#111827]">Produk lainnya</h2>
          <div className="grid grid-cols-2 gap-3 sm:gap-4 md:grid-cols-4">
            {related.map((p) => (
              <Link
                key={p.id}
                to={`/product/${p.id}`}
                className="group flex flex-col overflow-hidden rounded-lg border border-[#E5E7EB] bg-white transition-colors hover:border-[#9CA3AF]"
              >
                <div className="flex aspect-square items-center justify-center bg-[#F4F5F7] text-[#9CA3AF]">
                  <Package className="h-8 w-8" strokeWidth={1.5} />
                </div>
                <div className="p-3 space-y-1">
                  <div className="line-clamp-2 text-xs font-medium text-[#111827]">{p.name}</div>
                  <div className="text-sm font-extrabold tabular-nums text-[#111827]">{formatIDR(p.price_idr)}</div>
                </div>
              </Link>
            ))}
          </div>
        </section>
      )}
    </div>
  );
}
