import { Plus, Sparkles } from "lucide-react";
import type { SectionProps } from "./types";

export function FeaturedSection({
  featuredProducts,
  search,
  displayFontFamily,
  size,
  onQuickAdd,
  onOpenDetail,
  isOutOfStock,
  cheapestVariant,
  formatCOP,
}: SectionProps) {
  if (search || featuredProducts.length === 0) return null;

  const compact = size === "compact";
  const large = size === "large";

  return (
    <section className="px-4 sm:px-6">
      <div className="flex items-center gap-1.5 mb-3">
        <Sparkles className="h-4 w-4" style={{ color: "var(--store-accent)" }} />
        <h2 className="text-lg font-bold" style={{ fontFamily: displayFontFamily }}>
          Los favoritos de la casa
        </h2>
      </div>
      <div className="flex gap-3.5 overflow-x-auto pb-2">
        {featuredProducts.map((p) => {
          const base = cheapestVariant(p);
          const soldOut = isOutOfStock(p);
          const fromMultiple = p.variants.length > 1 && base !== undefined;
          return (
            <div
              key={p.id}
              onClick={() => onOpenDetail(p)}
              className={`shrink-0 rounded-2xl p-3.5 flex flex-col justify-between shadow-xs cursor-pointer ${
                compact ? "w-40" : large ? "w-64" : "w-52"
              }`}
              style={{ backgroundColor: "var(--store-surface)" }}
            >
              <div>
                {p.image_url && (
                  // eslint-disable-next-line @next/next/no-img-element
                  <img
                    src={p.image_url}
                    alt={p.name}
                    className={`mb-2.5 w-full rounded-xl object-cover ${
                      compact ? "h-20" : large ? "h-40" : "h-28"
                    }`}
                  />
                )}
                <div className="flex items-start justify-between gap-2">
                  <h3 className="text-sm font-bold leading-snug" style={{ fontFamily: displayFontFamily }}>
                    {p.name}
                  </h3>
                  {!soldOut && (
                    <button
                      type="button"
                      onClick={(e) => {
                        e.stopPropagation();
                        onQuickAdd(p);
                      }}
                      className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-white shadow-xs cursor-pointer"
                      style={{ backgroundColor: "var(--store-accent)" }}
                    >
                      <Plus className="h-4 w-4" />
                    </button>
                  )}
                </div>
                {!compact && p.description && (
                  <p className="mt-1 text-xs opacity-70 line-clamp-2">{p.description}</p>
                )}
              </div>
              {base && (
                <div className="mt-3 flex items-center gap-1.5 flex-wrap">
                  {base.promo_label && (
                    <span className="rounded-full bg-red-600 px-1.5 py-0.5 text-[10px] font-bold text-white">
                      {base.promo_label}
                    </span>
                  )}
                  {fromMultiple && <span className="text-xs opacity-60">Desde</span>}
                  {base.effective_price !== undefined && (
                    <span className="text-xs opacity-50 line-through">{formatCOP(base.price)}</span>
                  )}
                  <span className="text-sm font-bold" style={{ color: "var(--store-accent)" }}>
                    {formatCOP(base.effective_price ?? base.price)}
                  </span>
                </div>
              )}
            </div>
          );
        })}
      </div>
    </section>
  );
}
