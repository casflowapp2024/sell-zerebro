"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { Minus, Plus, Search, ShoppingBag, Sparkles, X } from "lucide-react";
import { resolveStorefrontFonts } from "@/lib/fonts/storefrontFonts";
import { useCartStore, type CartModifier } from "@/store/cartStore";
import type { Product, ProductCategory, ProductVariant, PublicStorefront } from "@/types/zerebro";

interface Props {
  store: PublicStorefront;
  categories: ProductCategory[];
  products: Product[];
}

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

function isOutOfStock(v?: ProductVariant): boolean {
  if (!v) return true;
  if (!v.track_inventory) return false;
  return v.quantity - (v.reserved ?? 0) <= 0;
}

export default function StorefrontCatalogClient({ store, categories, products }: Props) {
  const { organization, config, is_open_now } = store;
  const slug = organization.slug;
  const { displayFontFamily, bodyFontFamily } = resolveStorefrontFonts(config.typography);

  const allItems = useCartStore((s) => s.items);
  const addItem = useCartStore((s) => s.addItem);

  const storeItems = useMemo(
    () => allItems.filter((i) => i.storeSlug === slug),
    [allItems, slug]
  );
  const cartCount = storeItems.reduce((acc, i) => acc + i.quantity, 0);
  const cartSubtotal = storeItems.reduce((acc, i) => acc + i.unitPrice * i.quantity, 0);

  const [search, setSearch] = useState("");
  const [activeCategory, setActiveCategory] = useState<number | "all">("all");
  const [selectedProduct, setSelectedProduct] = useState<Product | null>(null);
  const [selectedVariantId, setSelectedVariantId] = useState<number | null>(null);
  const [selectedModifiers, setSelectedModifiers] = useState<CartModifier[]>([]);
  const [modalQty, setModalQty] = useState(1);

  const featuredProducts = useMemo(
    () => products.filter((p) => p.is_featured),
    [products]
  );

  const filteredProducts = useMemo(() => {
    const q = search.trim().toLowerCase();
    return products.filter((p) => {
      if (q) {
        return (
          p.name.toLowerCase().includes(q) ||
          (p.description ?? "").toLowerCase().includes(q)
        );
      }
      if (activeCategory !== "all") {
        return p.category_id === activeCategory;
      }
      return true;
    });
  }, [products, search, activeCategory]);

  function openProductPicker(p: Product) {
    setSelectedProduct(p);
    setSelectedVariantId(p.variants[0]?.id ?? null);
    setSelectedModifiers([]);
    setModalQty(1);
  }

  function handleQuickAdd(p: Product) {
    const needsPicker = p.variants.length > 1 || p.modifier_groups.length > 0;
    if (needsPicker) {
      openProductPicker(p);
      return;
    }
    const v = p.variants[0];
    if (!v || !p.id || !v.id || isOutOfStock(v)) return;
    addItem({
      storeSlug: slug,
      productId: p.id,
      variantId: v.id,
      productName: p.name,
      variantLabel: v.label,
      unitPrice: v.price,
      quantity: 1,
      modifiers: [],
    });
  }

  function confirmModalAdd() {
    if (!selectedProduct || !selectedProduct.id) return;
    const v =
      selectedProduct.variants.find((item) => item.id === selectedVariantId) ??
      selectedProduct.variants[0];
    if (!v || !v.id) return;
    const modDelta = selectedModifiers.reduce((acc, m) => acc + m.price_delta, 0);
    addItem({
      storeSlug: slug,
      productId: selectedProduct.id,
      variantId: v.id,
      productName: selectedProduct.name,
      variantLabel: v.label,
      unitPrice: v.price + modDelta,
      quantity: modalQty,
      modifiers: selectedModifiers,
    });
    setSelectedProduct(null);
  }

  return (
    <div
      className="min-h-screen pb-28"
      style={
        {
          "--store-primary": config.colors.primary,
          "--store-accent": config.colors.accent,
          "--store-bg": config.colors.bg,
          "--store-surface": config.colors.surface,
          "--store-ink": config.colors.ink,
          backgroundColor: "var(--store-bg)",
          color: "var(--store-ink)",
          fontFamily: bodyFontFamily,
        } as React.CSSProperties
      }
    >
      {/* Sticky Header */}
      <header
        className="sticky top-0 z-30 px-5 py-3.5 flex items-center justify-between shadow-xs"
        style={{ backgroundColor: "var(--store-primary)" }}
      >
        <div className="flex items-center gap-2.5">
          <span
            className="text-base font-bold uppercase tracking-wide"
            style={{ color: "var(--store-accent)", fontFamily: displayFontFamily }}
          >
            {organization.name}
          </span>
          <span
            className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
              is_open_now ? "bg-emerald-950/15 text-emerald-950" : "bg-red-950/15 text-red-950"
            }`}
          >
            {is_open_now ? "Abierto" : "Cerrado"}
          </span>
        </div>

        <Link
          href={`/store/${slug}/checkout`}
          className="relative inline-flex items-center justify-center rounded-full p-2 transition hover:opacity-80"
          aria-label="Ir al pedido"
        >
          <ShoppingBag className="h-5 w-5" style={{ color: "var(--store-accent)" }} />
          {cartCount > 0 && (
            <span
              className="absolute -top-0.5 -right-0.5 flex h-5 min-w-5 items-center justify-center rounded-full px-1 text-[11px] font-bold text-white"
              style={{ backgroundColor: "var(--store-accent)" }}
            >
              {cartCount}
            </span>
          )}
        </Link>
      </header>

      {/* Hero + Live Search */}
      <section
        className="px-5 pt-3 pb-12 text-center"
        style={{ backgroundColor: "var(--store-primary)" }}
      >
        <p className="text-[11px] font-semibold uppercase tracking-widest opacity-80">
          {config.hero.kicker}
        </p>
        <h1
          className="mt-2 text-3xl sm:text-4xl font-bold tracking-tight"
          style={{ color: "var(--store-accent)", fontFamily: displayFontFamily }}
        >
          {config.hero.headline}
        </h1>
        <p className="mt-1.5 text-sm opacity-90">{config.hero.subheadline}</p>

        <div className="mx-auto mt-5 max-w-md relative">
          <Search className="h-4 w-4 absolute left-4 top-1/2 -translate-y-1/2 text-neutral-400" />
          <input
            type="search"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="¿Qué se te antoja hoy?"
            className="w-full rounded-full bg-white pl-10 pr-10 py-3 text-sm text-neutral-800 shadow-sm outline-none"
          />
          {search && (
            <button
              type="button"
              onClick={() => setSearch("")}
              className="absolute right-3.5 top-1/2 -translate-y-1/2 text-neutral-400 hover:text-neutral-700 cursor-pointer"
            >
              <X className="h-4 w-4" />
            </button>
          )}
        </div>
      </section>

      {config.hero.divider_style === "wave" && (
        <svg viewBox="0 0 1440 80" className="-mt-7 block w-full" preserveAspectRatio="none">
          <path
            d="M0,40 C360,90 1080,-10 1440,45 L1440,80 L0,80 Z"
            fill={config.colors.bg}
          />
        </svg>
      )}

      <div className="max-w-3xl mx-auto px-4 sm:px-6 pt-4 space-y-8">
        {/* Favorites Strip */}
        {!search && featuredProducts.length > 0 && (
          <section>
            <div className="flex items-center gap-1.5 mb-3">
              <Sparkles className="h-4 w-4" style={{ color: "var(--store-accent)" }} />
              <h2 className="text-lg font-bold" style={{ fontFamily: displayFontFamily }}>
                Los favoritos de la casa
              </h2>
            </div>
            <div className="flex gap-3.5 overflow-x-auto pb-2">
              {featuredProducts.map((p) => {
                const base = p.variants[0];
                const soldOut = isOutOfStock(base);
                return (
                  <div
                    key={p.id}
                    className="w-52 shrink-0 rounded-2xl p-3.5 flex flex-col justify-between shadow-xs"
                    style={{ backgroundColor: "var(--store-surface)" }}
                  >
                    <div>
                      {p.image_url && (
                        // eslint-disable-next-line @next/next/no-img-element
                        <img
                          src={p.image_url}
                          alt={p.name}
                          className="mb-2.5 h-28 w-full rounded-xl object-cover"
                        />
                      )}
                      <div className="flex items-start justify-between gap-2">
                        <h3 className="text-sm font-bold leading-snug" style={{ fontFamily: displayFontFamily }}>
                          {p.name}
                        </h3>
                        {!soldOut && (
                          <button
                            type="button"
                            onClick={() => handleQuickAdd(p)}
                            className="flex h-7 w-7 shrink-0 items-center justify-center rounded-full text-white shadow-xs cursor-pointer"
                            style={{ backgroundColor: "var(--store-accent)" }}
                          >
                            <Plus className="h-4 w-4" />
                          </button>
                        )}
                      </div>
                      {p.description && (
                        <p className="mt-1 text-xs opacity-70 line-clamp-2">{p.description}</p>
                      )}
                    </div>
                    <p
                      className="mt-3 text-sm font-bold"
                      style={{ color: "var(--store-accent)" }}
                    >
                      {base ? formatCOP(base.price) : ""}
                    </p>
                  </div>
                );
              })}
            </div>
          </section>
        )}

        {/* Sticky Category Pills */}
        {!search && categories.length > 0 && (
          <nav
            aria-label="Categorías"
            className="sticky top-14 z-20 -mx-4 px-4 py-2.5 flex gap-2 overflow-x-auto"
            style={{ backgroundColor: "var(--store-bg)" }}
          >
            <button
              type="button"
              onClick={() => setActiveCategory("all")}
              className="shrink-0 rounded-full px-4 py-1.5 text-xs font-semibold border transition cursor-pointer"
              style={
                activeCategory === "all"
                  ? {
                      backgroundColor: "var(--store-accent)",
                      color: "#fff",
                      borderColor: "var(--store-accent)",
                    }
                  : { borderColor: "rgba(0,0,0,0.14)" }
              }
            >
              Todos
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
                      ? {
                          backgroundColor: "var(--store-accent)",
                          color: "#fff",
                          borderColor: "var(--store-accent)",
                        }
                      : { borderColor: "rgba(0,0,0,0.14)" }
                  }
                >
                  {c.name}
                </button>
              );
            })}
          </nav>
        )}

        {/* Catalog List */}
        <section className="space-y-1 divide-y divide-dashed divide-black/15">
          {filteredProducts.length === 0 ? (
            <div className="py-12 text-center text-sm opacity-70">
              No encontramos productos disponibles en este momento.
            </div>
          ) : (
            filteredProducts.map((p) => {
              const base = p.variants[0];
              const soldOut = isOutOfStock(base);
              return (
                <div
                  key={p.id}
                  className="py-4 flex items-center justify-between gap-4"
                >
                  {p.image_url && (
                    // eslint-disable-next-line @next/next/no-img-element
                    <img
                      src={p.image_url}
                      alt={p.name}
                      className="h-20 w-20 shrink-0 rounded-xl object-cover"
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
                    </div>
                    {p.description && (
                      <p className="mt-1 text-xs sm:text-sm opacity-75 line-clamp-2">
                        {p.description}
                      </p>
                    )}
                    <div className="mt-2 flex items-center gap-2">
                      <span
                        className="text-sm font-bold"
                        style={{ color: "var(--store-accent)" }}
                      >
                        {base ? formatCOP(base.price) : ""}
                      </span>
                      {p.variants.length > 1 && (
                        <span className="text-[11px] opacity-60">
                          · {p.variants.length} opciones
                        </span>
                      )}
                    </div>
                  </div>

                  {!soldOut && (
                    <button
                      type="button"
                      onClick={() => handleQuickAdd(p)}
                      className="flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-white shadow-sm transition hover:scale-105 cursor-pointer"
                      style={{ backgroundColor: "var(--store-accent)" }}
                      aria-label={`Agregar ${p.name}`}
                    >
                      <Plus className="h-5 w-5" />
                    </button>
                  )}
                </div>
              );
            })
          )}
        </section>
      </div>

      {/* Sticky Bottom Cart Bar */}
      {cartCount > 0 && (
        <div className="fixed bottom-4 inset-x-0 z-30 px-4">
          <Link
            href={`/store/${slug}/checkout`}
            className="mx-auto max-w-xl flex items-center justify-between rounded-full px-6 py-3.5 text-sm font-bold text-white shadow-lg transition hover:opacity-95"
            style={{ backgroundColor: "var(--store-accent)" }}
          >
            <span className="inline-flex items-center gap-2">
              <ShoppingBag className="h-4 w-4" />
              Ver pedido ({cartCount})
            </span>
            <span>{formatCOP(cartSubtotal)}</span>
          </Link>
        </div>
      )}

      {/* Variant & Modifiers Picker Modal */}
      {selectedProduct && (
        <div className="fixed inset-0 z-50 flex items-end sm:items-center justify-center bg-black/45 p-0 sm:p-4">
          <div className="w-full max-w-md rounded-t-3xl sm:rounded-3xl bg-white p-6 text-neutral-900 shadow-2xl space-y-5 max-h-[88vh] overflow-y-auto">
            <div className="flex items-start justify-between gap-3">
              <div>
                <h3 className="text-lg font-bold" style={{ fontFamily: displayFontFamily }}>
                  {selectedProduct.name}
                </h3>
                {selectedProduct.description && (
                  <p className="text-xs text-neutral-500 mt-0.5">{selectedProduct.description}</p>
                )}
              </div>
              <button
                type="button"
                onClick={() => setSelectedProduct(null)}
                className="p-1 rounded-full hover:bg-neutral-100 cursor-pointer"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            {selectedProduct.image_url && (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={selectedProduct.image_url}
                alt={selectedProduct.name}
                className="h-44 w-full rounded-2xl object-cover"
              />
            )}

            {selectedProduct.variants.length > 1 && (
              <div className="space-y-2">
                <p className="text-xs font-semibold uppercase tracking-wide text-neutral-500">
                  Elige una opción
                </p>
                {selectedProduct.variants.map((v) => (
                  <label
                    key={v.id}
                    className="flex items-center justify-between rounded-xl border p-3 text-sm cursor-pointer"
                  >
                    <span className="flex items-center gap-2">
                      <input
                        type="radio"
                        name="variant"
                        checked={selectedVariantId === v.id}
                        onChange={() => setSelectedVariantId(v.id ?? null)}
                      />
                      {v.label}
                    </span>
                    <span className="font-semibold">{formatCOP(v.price)}</span>
                  </label>
                ))}
              </div>
            )}

            {selectedProduct.modifier_groups.map((g) => (
              <div key={g.id} className="space-y-2">
                <p className="text-xs font-semibold uppercase tracking-wide text-neutral-500">
                  {g.name} {g.is_required ? "(Obligatorio)" : "(Opcional)"}
                </p>
                {g.modifiers.map((m) => {
                  const checked = selectedModifiers.some((sm) => sm.name === m.name);
                  return (
                    <label
                      key={m.id}
                      className="flex items-center justify-between rounded-xl border p-2.5 text-sm cursor-pointer"
                    >
                      <span className="flex items-center gap-2">
                        <input
                          type="checkbox"
                          checked={checked}
                          onChange={(e) => {
                            if (e.target.checked) {
                              setSelectedModifiers((prev) => [
                                ...prev,
                                {
                                  modifier_id: m.id,
                                  group_name: g.name,
                                  name: m.name,
                                  price_delta: m.price_delta,
                                },
                              ]);
                            } else {
                              setSelectedModifiers((prev) =>
                                prev.filter((sm) => sm.name !== m.name)
                              );
                            }
                          }}
                        />
                        {m.name}
                      </span>
                      {m.price_delta > 0 && (
                        <span className="text-xs font-medium text-neutral-600">
                          +{formatCOP(m.price_delta)}
                        </span>
                      )}
                    </label>
                  );
                })}
              </div>
            ))}

            <div className="flex items-center justify-between gap-3 pt-2">
              <div className="flex items-center gap-3 rounded-full border px-3 py-1.5">
                <button
                  type="button"
                  onClick={() => setModalQty((q) => Math.max(1, q - 1))}
                  className="cursor-pointer"
                >
                  <Minus className="h-4 w-4" />
                </button>
                <span className="text-sm font-bold w-5 text-center">{modalQty}</span>
                <button
                  type="button"
                  onClick={() => setModalQty((q) => q + 1)}
                  className="cursor-pointer"
                >
                  <Plus className="h-4 w-4" />
                </button>
              </div>

              <button
                type="button"
                onClick={confirmModalAdd}
                className="flex-1 rounded-full py-3 text-sm font-bold text-white cursor-pointer"
                style={{ backgroundColor: "var(--store-accent)" }}
              >
                Agregar al pedido
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
