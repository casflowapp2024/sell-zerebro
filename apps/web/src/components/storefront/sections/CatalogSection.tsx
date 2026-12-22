import { Plus } from "lucide-react";
import type { SectionProps } from "./types";

export function CatalogSection({
  filteredProducts,
  displayFontFamily,
  size,
  search,
  setSearch,
  activeCategory,
  setActiveCategory,
  onQuickAdd,
  onOpenDetail,
  isOutOfStock,
  cheapestVariant,
  formatCOP,
}: SectionProps) {
  const large = size === "large";
  const compact = size === "compact";
  const hasActiveFilter = search.trim() !== "" || activeCategory !== "all";

  if (filteredProducts.length === 0) {
    return (
      <section className="py-12 text-center text-sm space-y-3">
        <p className="opacity-70">
          {search.trim()
            ? `No encontramos productos con "${search.trim()}".`
            : "No encontramos productos disponibles en este momento."}
        </p>
        {hasActiveFilter && (
          <button
            type="button"
            onClick={() => {
              setSearch("");
              setActiveCategory("all");
            }}
            className="rounded-full px-4 py-1.5 text-xs font-semibold text-white cursor-pointer"
            style={{ backgroundColor: "var(--store-accent)" }}
          >
            Ver todo el catálogo
          </button>
        )}
      </section>
    );
  }

  return (
    <section className="space-y-1 divide-y divide-dashed divide-black/15">
      {filteredProducts.map((p) => {
        const base = cheapestVariant(p);
        const soldOut = isOutOfStock(p);
        const fromMultiple = p.variants.length > 1 && base !== undefined;
        return (
          <div
            key={p.id}
            onClick={() => onOpenDetail(p)}
            className={`flex items-center justify-between gap-4 cursor-pointer ${
              large ? "py-5 flex-col sm:flex-row items-start sm:items-center" : "py-4"
            }`}
          >
            {p.image_url && (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={p.image_url}
                alt={p.name}
                className={`shrink-0 rounded-xl object-cover ${
                  large ? "h-36 w-full sm:h-28 sm:w-28" : compact ? "h-14 w-14" : "h-20 w-20"
                }`}
              />
            )}
            <div className="min-w-0 flex-1">
              <div className="flex items-center gap-2 flex-wrap">
                <h3 className="text-base font-bold" style={{ fontFamily: displayFontFamily }}>
                  {p.name}
                </h3>
                {soldOut && (
                  <span className="rounded-full bg-red-600 px-2 py-0.5 text-[10px] font-bold uppercase text-white">
                    Agotado
                  </span>
                )}
                {p.product_type === "digital" && (
                  <span className="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-semibold text-indigo-800">
                    Digital
                  </span>
                )}
                {base?.promo_label && (
                  <span className="rounded-full bg-red-600 px-2 py-0.5 text-[10px] font-bold text-white">
                    {base.promo_label}
                  </span>
                )}
              </div>
              {!compact && p.description && (
                <p className="mt-1 text-xs sm:text-sm opacity-75 line-clamp-2">{p.description}</p>
              )}
              <div className="mt-2 flex items-center gap-2 flex-wrap">
                {fromMultiple && <span className="text-xs opacity-60">Desde</span>}
                {base?.effective_price !== undefined && (
                  <span className="text-xs opacity-50 line-through">{formatCOP(base.price)}</span>
                )}
                <span className="text-sm font-bold" style={{ color: "var(--store-accent)" }}>
                  {base ? formatCOP(base.effective_price ?? base.price) : ""}
                </span>
                {p.variants.length > 1 && (
                  <span className="text-[11px] opacity-60">· {p.variants.length} opciones</span>
                )}
              </div>
            </div>

            {!soldOut && (
              <button
                type="button"
                onClick={(e) => {
                  e.stopPropagation();
                  onQuickAdd(p);
                }}
                className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-white shadow-sm transition hover:scale-105 cursor-pointer"
                style={{ backgroundColor: "var(--store-accent)" }}
                aria-label={`Agregar ${p.name}`}
              >
                <Plus className="h-5 w-5" />
              </button>
            )}
          </div>
        );
      })}
    </section>
  );
}
