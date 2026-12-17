export interface ToastMessage {
  type: "ok" | "err";
  text: string;
}

export function Toast({ toast }: { toast: ToastMessage | null }) {
  if (!toast) return null;

  return (
    <div role="status" aria-live="polite" className="fixed bottom-16 right-4 z-50 max-w-sm md:bottom-5">
      <div
        className={`flex items-center gap-2 rounded-lg border px-4 py-2.5 text-xs font-semibold shadow-lg ${
          toast.type === "ok"
            ? "border-emerald-300 bg-[#111827] text-white"
            : "border-red-300 bg-red-600 text-white"
        }`}
      >
        <span
          className={`h-1.5 w-1.5 shrink-0 rounded-full ${toast.type === "ok" ? "bg-[#00AA5B]" : "bg-white"}`}
        />
        <span>{toast.text}</span>
      </div>
    </div>
  );
}
