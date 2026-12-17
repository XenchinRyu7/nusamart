import { NavLink } from "react-router-dom";
import { Heart, Home, ReceiptText, ShoppingCart, User as UserIcon } from "lucide-react";

interface MobileBottomNavProps {
  cartCount: number;
  onOpenCart: () => void;
}

const navClass = ({ isActive }: { isActive: boolean }) =>
  `flex flex-col items-center justify-center gap-0.5 py-2 text-[10px] font-semibold ${
    isActive ? "text-[#008A48]" : "text-[#6B7280]"
  }`;

export function MobileBottomNav({ cartCount, onOpenCart }: MobileBottomNavProps) {
  return (
    <nav
      aria-label="Navigasi seluler"
      className="fixed inset-x-0 bottom-0 z-30 grid grid-cols-5 border-t border-[#E5E7EB] bg-white md:hidden"
    >
      <NavLink to="/" end className={navClass}>
        <Home className="h-4 w-4" />
        <span>Beranda</span>
      </NavLink>
      <NavLink to="/wishlist" className={navClass}>
        <Heart className="h-4 w-4" />
        <span>Favorit</span>
      </NavLink>
      <NavLink to="/orders" className={navClass}>
        <ReceiptText className="h-4 w-4" />
        <span>Transaksi</span>
      </NavLink>
      <button
        type="button"
        onClick={onOpenCart}
        className="relative flex flex-col items-center justify-center gap-0.5 py-2 text-[10px] font-semibold text-[#6B7280]"
      >
        <ShoppingCart className="h-4 w-4" />
        <span>Keranjang{cartCount > 0 ? ` (${cartCount})` : ""}</span>
      </button>
      <NavLink to="/profile" className={navClass}>
        <UserIcon className="h-4 w-4" />
        <span>Profil</span>
      </NavLink>
    </nav>
  );
}
