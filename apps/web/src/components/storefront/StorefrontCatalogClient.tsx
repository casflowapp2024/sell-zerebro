"use client";

import { useMemo, useState } from "react";
import { Minus, Plus, ShoppingBag, X } from "lucide-react";
import { CartSheet } from "@/components/storefront/CartSheet";
import { SocialIconsBar } from "@/components/storefront/SocialIconsBar";
import { SectionStack } from "@/components/storefront/sections/SectionStack";
import { SECTION_REGISTRY, type SectionProps } from "@/components/storefront/sections/registry";
import { resolveStorefrontFonts } from "@/lib/fonts/storefrontFonts";
import { describeNextOpening, findTodayWeekday, todaysClosingLabel } from "@/lib/storefront/hours";
import {
  cheapestVariant,
  filterProducts,
  isProductOutOfStock,
  isVariantOutOfStock,
} from "@/lib/storefront/catalogFilters";
import {
  countSelectedInGroup,
  modifierGroupHeaderLabel,
  unmetModifierGroupMessages,
} from "@/lib/storefront/modifierGroups";
import { useCartStore, type CartModifier } from "@/store/cartStore";
import { useCartUiStore } from "@/store/cartUiStore";
import type { DeliveryZone, Product, ProductCategory, PublicStorefront } from "@/types/zerebro";

interface Props {
  store: PublicStorefront;
  categories: ProductCategory[];
  products: Product[];
  zones: DeliveryZone[];
}

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

export default function StorefrontCatalogClient({ store, categories, products, zones }: Props) {
  const { organization, config, is_open_now, next_opening_at } = store;
  const slug = organization.slug;
  const { displayFontFamily, bodyFontFamily } = resolveStorefrontFonts(config.typography);

  const allItems = useCartStore((s) => s.items);
  const addItem = useCartStore((s) => s.addItem);
  const openCart = useCartUiStore((s) => s.open);

  const storeItems = useMemo(
    () => allItems.filter((i) => i.storeSlug === slug),
    [allItems, slug]
  );
  const cartCount = storeItems.reduce((acc, i) => acc + i.quantity, 0);
  const cartSubtotal = storeItems.reduce((acc, i) => acc + i.unitPrice * i.quantity, 0);

  const openStatusLabel = useMemo(() => {
    if (is_open_now) {
      const closing = todaysClosingLabel(config.business_hours, organization.timezone);
      return closing ? `Abierto · Cerramos a las ${closing}` : "Abierto";
    }
    const reopening = describeNextOpening(next_opening_at, organization.timezone);
    return reopening ? `Cerrado · Abrimos ${reopening}` : "Cerrado";
  }, [is_open_now, next_opening_at, config.business_hours, organization.timezone]);

  const todayWeekday = useMemo(
    () => findTodayWeekday(organization.timezone),
    [organization.timezone]
  );

  const [hoursOpen, setHoursOpen] = useState(false);
  const [search, setSearch] = useState("");
  const [activeCategory, setActiveCategory] = useState<number | "all">("all");
  const [selectedProduct, setSelectedProduct] = useState<Product | null>(null);
  const [selectedVariantId, setSelectedVariantId] = useState<number | null>(null);
  const [selectedModifiers, setSelectedModifiers] = useState<CartModifier[]>([]);
  const [modalQty, setModalQty] = useState(1);

  const featuredProducts = useMemo(() => products.filter((p) => p.is_featured), [products]);

  const filteredProducts = useMemo(
    () => filterProducts(products, search, activeCategory),
    [products, search, activeCategory]
  );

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
    if (!v || !p.id || !v.id || isVariantOutOfStock(v)) return;
    addItem({
      storeSlug: slug,
      productId: p.id,
      variantId: v.id,
      productName: p.name,
      variantLabel: v.label,
      // effective_price (when present) is the server-resolved, promo-adjusted
      // price. This is display-only: the real charge always comes from the
      // server's own BuildOrderQuote, which recomputes it from product/variant ids
      // regardless of what unitPrice the client stored here.
      unitPrice: v.effective_price ?? v.price,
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
      // See handleQuickAdd: effective_price is the server-resolved promo price,
      // display-only.
      unitPrice: (v.effective_price ?? v.price) + modDelta,
      quantity: modalQty,
      modifiers: selectedModifiers,
    });
    setSelectedProduct(null);
    // A quick-add from the catalog list stays inline (the customer is still
    // browsing); this path went through the variant/modifier picker, so opening the
    // cart confirms what just got added instead of it only being visible in a badge.
    openCart("items");
  }

  const visibleSections = config.layout.sections.filter(
    (s) => s.visible && SECTION_REGISTRY[s.id]
  );

  const sectionProps: Omit<SectionProps, "size" | "isFirstVisible"> = {
    store,
    categories,
    products,
    featuredProducts,
    filteredProducts,
    displayFontFamily,
    search,
    setSearch,
    activeCategory,
    setActiveCategory,
    openStatusLabel,
    hoursOpen,
    setHoursOpen,
    todayWeekday,
    onQuickAdd: handleQuickAdd,
    onOpenDetail: openProductPicker,
    isOutOfStock: isProductOutOfStock,
    cheapestVariant,
    formatCOP,
  };

  const modifierIssues = selectedProduct
    ? unmetModifierGroupMessages(selectedProduct.modifier_groups, selectedModifiers)
    : [];
  const selectedModalVariant = selectedProduct
    ? (selectedProduct.variants.find((v) => v.id === selectedVariantId) ?? selectedProduct.variants[0])
    : undefined;
  const modalTotal = selectedModalVariant
    ? ((selectedModalVariant.effective_price ?? selectedModalVariant.price) +
        selectedModifiers.reduce((acc, m) => acc + m.price_delta, 0)) *
      modalQty
    : 0;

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
      {/* Sticky Header + Social Icons */}
      <div className="sticky top-0 z-30 shadow-xs">
        <header
          className="px-5 py-3.5 flex items-center justify-between"
          style={{ backgroundColor: "var(--store-primary)" }}
        >
          <div className="flex items-center gap-2.5">
            {organization.logo_url && (
              // eslint-disable-next-line @next/next/no-img-element
              <img
                src={organization.logo_url}
                alt={organization.name}
                className="h-8 w-8 rounded-full object-cover"
              />
            )}
            <span
              className="text-base font-bold uppercase tracking-wide"
              style={{ color: "var(--store-accent)", fontFamily: displayFontFamily }}
            >
              {organization.name}
            </span>
            <button
              type="button"
              onClick={() => {
                setHoursOpen(true);
                document.getElementById("horarios-tienda")?.scrollIntoView({ behavior: "smooth" });
              }}
              className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold cursor-pointer ${
                is_open_now ? "bg-emerald-950/15 text-emerald-950" : "bg-red-950/15 text-red-950"
              }`}
            >
              {openStatusLabel}
            </button>
          </div>

          <button
            type="button"
            onClick={() => openCart("items")}
            className="relative inline-flex items-center justify-center rounded-full p-2 transition hover:opacity-80 cursor-pointer"
            aria-label="Ver tu pedido"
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
          </button>
        </header>

        <SocialIconsBar socialLinks={config.social_links} />
      </div>

      {/* Closed Store Notice */}
      {!is_open_now && (
        <div className="px-5 py-2.5 text-center text-xs font-medium bg-amber-50 text-amber-900">
          {config.fulfillment_modes.scheduled_enabled ? (
            <>
              Cerrado en este momento
              {describeNextOpening(next_opening_at, organization.timezone) &&
                ` · Abrimos ${describeNextOpening(next_opening_at, organization.timezone)}`}
              . Puedes armar tu pedido y programarlo para cuando abramos.
            </>
          ) : (
            <>Cerrado en este momento. Puedes ver el catálogo y volver cuando abramos.</>
          )}
        </div>
      )}

      {/* Sections, in the order (and visibility/size) configured by the dashboard */}
      <SectionStack sections={visibleSections} sectionProps={sectionProps} />

      {/* Sticky Bottom Cart Bar: opens the sheet in place, no page navigation */}
      {cartCount > 0 && (
        <div className="fixed bottom-4 inset-x-0 z-30 px-4">
          <button
            type="button"
            onClick={() => openCart("items")}
            className="mx-auto flex w-full max-w-xl cursor-pointer items-center justify-between rounded-full px-6 py-3.5 text-sm font-bold text-white shadow-lg transition hover:opacity-95"
            style={{ backgroundColor: "var(--store-accent)" }}
          >
            <span className="inline-flex items-center gap-2">
              <ShoppingBag className="h-4 w-4" />
              Ver pedido ({cartCount})
            </span>
            <span>{formatCOP(cartSubtotal)}</span>
          </button>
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
                    <span className="flex items-center gap-1.5 font-semibold">
                      {v.effective_price !== undefined && (
                        <span className="text-xs font-normal opacity-50 line-through">
                          {formatCOP(v.price)}
                        </span>
                      )}
                      {formatCOP(v.effective_price ?? v.price)}
                    </span>
                  </label>
                ))}
              </div>
            )}

            {selectedProduct.modifier_groups.map((g) => {
              const exclusive = g.max_select === 1;
              const selectedCount = countSelectedInGroup(g, selectedModifiers);
              const atMax = selectedCount >= g.max_select;
              return (
                <div key={g.id} className="space-y-2">
                  <p className="text-xs font-semibold uppercase tracking-wide text-neutral-500">
                    {modifierGroupHeaderLabel(g)}
                  </p>
                  {g.modifiers.map((m) => {
                    const checked = selectedModifiers.some((sm) => sm.modifier_id === m.id);
                    const disabled = !checked && !exclusive && atMax;
                    return (
                      <label
                        key={m.id}
                        className={`flex items-center justify-between rounded-xl border p-2.5 text-sm ${
                          disabled ? "opacity-40 cursor-not-allowed" : "cursor-pointer"
                        }`}
                      >
                        <span className="flex items-center gap-2">
                          <input
                            type={exclusive ? "radio" : "checkbox"}
                            name={exclusive ? `modifier-group-${g.id}` : undefined}
                            checked={checked}
                            disabled={disabled}
                            onChange={(e) => {
                              const selection: CartModifier = {
                                modifier_id: m.id,
                                group_name: g.name,
                                name: m.name,
                                price_delta: m.price_delta,
                              };
                              if (exclusive) {
                                setSelectedModifiers((prev) => [
                                  ...prev.filter((sm) => !g.modifiers.some((gm) => gm.id === sm.modifier_id)),
                                  selection,
                                ]);
                              } else if (e.target.checked) {
                                setSelectedModifiers((prev) => [...prev, selection]);
                              } else {
                                setSelectedModifiers((prev) => prev.filter((sm) => sm.modifier_id !== m.id));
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
                  {!exclusive && atMax && (
                    <p className="text-[11px] text-neutral-500">Máximo {g.max_select} opciones</p>
                  )}
                </div>
              );
            })}

            <div className="space-y-2 pt-2">
              {modifierIssues.length > 0 && (
                <p className="text-xs text-red-600 text-center">{modifierIssues[0]}</p>
              )}
              <div className="flex items-center justify-between gap-3">
                <div className="flex items-center gap-3 rounded-full border px-3 py-1.5">
                  <button type="button" onClick={() => setModalQty((q) => Math.max(1, q - 1))} className="cursor-pointer">
                    <Minus className="h-4 w-4" />
                  </button>
                  <span className="text-sm font-bold w-5 text-center">{modalQty}</span>
                  <button type="button" onClick={() => setModalQty((q) => q + 1)} className="cursor-pointer">
                    <Plus className="h-4 w-4" />
                  </button>
                </div>

                <button
                  type="button"
                  onClick={confirmModalAdd}
                  disabled={modifierIssues.length > 0}
                  className="flex-1 rounded-full py-3 text-sm font-bold text-white cursor-pointer disabled:opacity-40 disabled:cursor-not-allowed"
                  style={{ backgroundColor: "var(--store-accent)" }}
                >
                  Agregar al pedido · {formatCOP(modalTotal)}
                </button>
              </div>
            </div>
          </div>
        </div>
      )}

      <CartSheet slug={slug} store={store} zones={zones} />
    </div>
  );
}
