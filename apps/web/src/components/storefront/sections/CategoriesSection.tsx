import { useMemo } from "react";
import { X } from "lucide-react";
import type { SectionProps } from "./types";

export function CategoriesSection({
  categories,
  products,
  search,
  activeCategory,
  setActiveCategory,
  setSearch,
  isFirstVisible,
}: SectionProps) {
  const countsByCategory = useMemo(() => {
    const map = new Map<number, number>();
    for (const p of products) {
      if (p.category_id == null) continue;
      map.set(p.category_id, (map.get(p.category_id) ?? 0) + 1);
    }
    return map;
  }, [products]);

  if (categories.length === 0) return null;

  const hasActiveFilter = search.trim() !== "" || activeCategory !== "all";

  return (
    <nav
      aria-label="Categorías"
      className={`-mx-4 px-4 py-2.5 flex gap-2 overflow-x-auto ${
        isFirstVisible ? "sticky top-14 z-20" : ""
      }`}
      style={{ backgroundColor: "var(--store-bg)" }}
    >
      <button
        type="button"
        onClick={() => setActiveCategory("all")}
        className="shrink-0 rounded-full px-4 py-1.5 text-xs font-semibold border transition cursor-pointer"
        style={
          activeCategory === "all"
            ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
            : { borderColor: "rgba(0,0,0,0.14)" }
        }
      >
        Todos ({products.length})
      </button>
      {categories.map((c) => {
        const active = activeCategory === c.id;
        return (
          <button
            key={c.id}
            type="button"
            onClick={() => setActiveCategory(c.id ?? "all")}
            className="shrink-0 rounded-full px-4 py-1.5 text-xs font-semibold border transition cursor-pointer"
            style={
              active
                ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                : { borderColor: "rgba(0,0,0,0.14)" }
            }
          >
            {c.name} ({countsByCategory.get(c.id ?? -1) ?? 0})
          </button>
        );
      })}
      {hasActiveFilter && (
        <button
          type="button"
          onClick={() => {
            setSearch("");
            setActiveCategory("all");
          }}
          className="shrink-0 inline-flex items-center gap-1 rounded-full px-4 py-1.5 text-xs font-semibold border border-dashed opacity-70 hover:opacity-100 cursor-pointer"
          style={{ borderColor: "rgba(0,0,0,0.25)" }}
        >
          <X className="h-3 w-3" />
          Limpiar filtros
        </button>
      )}
    </nav>
  );
}
