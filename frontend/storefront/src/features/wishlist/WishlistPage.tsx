import { Link, useNavigate } from "react-router-dom";
import { Heart, Package, Plus, Trash2 } from "lucide-react";
import type { Product } from "../../domain/types";
import { formatIDR } from "../../utils/format";
import { Button } from "../../components/ui/primitives";

interface WishlistPageProps {
  products: Product[];
  wishlist: string[];
  onToggleWishlist: (productId: string) => void;
  onAddToCart: (product: Product) => void;
}

export function WishlistPage({ products, wishlist, onToggleWishlist, onAddToCart }: WishlistPageProps) {
  const navigate = useNavigate();
  const wishedProducts = products.filter((p) => wishlist.includes(p.id));

  return (
    <section className="space-y-5">
      <div className="flex items-center justify-between border-b border-[#E5E7EB] pb-3">
        <div className="flex items-baseline gap-2">
          <h1 className="text-lg font-bold tracking-tight text-[#111827]">Favorit</h1>
          <span className="text-xs font-medium text-[#6B7280] tabular-nums">{wishedProducts.length} barang</span>
        </div>
      </div>

      {wishedProducts.length === 0 ? (
        <div className="rounded-xl border border-[#E5E7EB] bg-white p-12 text-center space-y-3">
          <div className="mx-auto flex h-11 w-11 items-center justify-center rounded-full bg-[#F3F4F6] text-[#9CA3AF]">
            <Heart className="h-5 w-5" />
          </div>
          <div className="space-y-1">
            <p className="text-sm font-semibold text-[#111827]">Belum ada produk favorit</p>
            <p className="text-xs text-[#6B7280]">Simpan produk yang ingin Anda beli nanti agar mudah ditemukan.</p>
          </div>
          <div className="pt-1">
            <Button size="sm" onClick={() => navigate("/")}>
              Mulai Belanja
            </Button>
          </div>
        </div>
      ) : (
        <div className="grid grid-cols-2 gap-3 sm:gap-4 md:grid-cols-3 lg:grid-cols-4">
          {wishedProducts.map((p) => (
            <article
              key={p.id}
              className="group flex flex-col overflow-hidden rounded-lg border border-[#E5E7EB] bg-white transition-colors hover:border-[#9CA3AF]"
            >
              <Link
                to={`/product/${p.id}`}
                className="flex aspect-square items-center justify-center bg-[#F4F5F7] text-[#9CA3AF]"
              >
                <Package className="h-9 w-9" strokeWidth={1.5} />
              </Link>
              <div className="flex flex-1 flex-col justify-between p-3 space-y-3">
                <Link to={`/product/${p.id}`} className="space-y-1">
                  <h2 className="line-clamp-2 text-xs sm:text-[13px] font-medium leading-snug text-[#111827]">
                    {p.name}
                  </h2>
                  <div className="text-sm sm:text-base font-extrabold tabular-nums text-[#111827]">
                    {formatIDR(p.price_idr)}
                  </div>
                </Link>

                <div className="flex items-center gap-1.5">
                  <button
                    type="button"
                    disabled={p.stock <= 0}
                    onClick={() => onAddToCart(p)}
                    className="flex h-8 flex-1 items-center justify-center gap-1 rounded-md border border-[#00AA5B] bg-white text-xs font-semibold text-[#008A48] transition-colors hover:bg-[#EBFBF3] disabled:border-[#D0D5DD] disabled:text-[#9CA3AF]"
                  >
                    <Plus className="h-3.5 w-3.5" />
                    <span>{p.stock > 0 ? "Keranjang" : "Habis"}</span>
                  </button>
                  <button
                    type="button"
                    onClick={() => onToggleWishlist(p.id)}
                    aria-label="Hapus dari favorit"
                    className="flex h-8 w-8 shrink-0 items-center justify-center rounded-md border border-[#E5E7EB] text-[#6B7280] hover:border-[#FECACA] hover:bg-[#FEF2F2] hover:text-[#B91C1C]"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            </article>
          ))}
        </div>
      )}
    </section>
  );
}
