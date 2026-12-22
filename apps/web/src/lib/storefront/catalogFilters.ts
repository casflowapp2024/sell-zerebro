import type { Product, ProductVariant } from "@/types/zerebro";

export function isVariantOutOfStock(v?: ProductVariant): boolean {
  if (!v) return true;
  // The server already excludes inactive variants from the public catalog response
  // (see CatalogService.GetPublicCatalog), but checking is_active here too costs
  // nothing and means a cached or hand-built response can never offer a variant the
  // merchant turned off.
  if (!v.is_active) return true;
  if (!v.track_inventory) return false;
  return v.quantity - (v.reserved ?? 0) <= 0;
}

// A product is sold out only when every one of its variants is: a Personal size
// running out must never hide a Familiar size that still has stock.
export function isProductOutOfStock(p: Product): boolean {
  return p.variants.every((v) => isVariantOutOfStock(v));
}

// The lowest price among a product's variants (promo-adjusted where one applies),
// so the catalog shows "Desde $X" using the cheapest option rather than whatever
// happens to be variants[0].
export function cheapestVariant(p: Product): ProductVariant | undefined {
  return p.variants.reduce<ProductVariant | undefined>((cheapest, v) => {
    if (!cheapest) return v;
    const vPrice = v.effective_price ?? v.price;
    const cheapestPrice = cheapest.effective_price ?? cheapest.price;
    return vPrice < cheapestPrice ? v : cheapest;
  }, undefined);
}

/**
 * Filters the catalog by category AND search text together (never either/or — a
 * search used to short-circuit past the category filter entirely), matching name,
 * description, tags, and variant labels so "familiar" or "sin gluten" can find a
 * product by its variant or tag, not just its name.
 */
export function filterProducts(
  products: Product[],
  search: string,
  activeCategory: number | "all"
): Product[] {
  const q = search.trim().toLowerCase();
  return products.filter((p) => {
    if (activeCategory !== "all" && p.category_id !== activeCategory) return false;
    if (!q) return true;
    const haystack = [p.name, p.description ?? "", ...p.tags, ...p.variants.map((v) => v.label)]
      .join(" ")
      .toLowerCase();
    return haystack.includes(q);
  });
}
