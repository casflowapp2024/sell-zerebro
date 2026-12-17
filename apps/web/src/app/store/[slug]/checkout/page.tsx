"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { ArrowLeft, Check, Copy, Minus, Plus, Trash2 } from "lucide-react";
import { apiRequest, ApiError } from "@/lib/api/client";
import { resolveStorefrontFonts } from "@/lib/fonts/storefrontFonts";
import { useCartStore } from "@/store/cartStore";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

interface OrderQuote {
  subtotal: number;
  delivery_cost: number;
  payment_fee: number;
  surcharge_percent: number;
  total: number;
  meets_zone_minimum: boolean;
  missing_for_min: number;
}

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

export default function StoreCheckoutPage() {
  const params = useParams<{ slug: string }>();
  const router = useRouter();
  const slug = params.slug;

  const allItems = useCartStore((s) => s.items);
  const updateQty = useCartStore((s) => s.updateQty);
  const clearStore = useCartStore((s) => s.clearStore);

  const items = useMemo(
    () => allItems.filter((i) => i.storeSlug === slug),
    [allItems, slug]
  );

  const [store, setStore] = useState<PublicStorefront | null>(null);
  const [zones, setZones] = useState<DeliveryZone[]>([]);
  const [loading, setLoading] = useState(true);

  // Customer & fulfillment form
  const [customerName, setCustomerName] = useState("");
  const [customerPhone, setCustomerPhone] = useState("");
  const [customerEmail, setCustomerEmail] = useState("");
  const [fulfillmentType, setFulfillmentType] = useState<"delivery" | "pickup" | "digital">("delivery");
  const [selectedZoneId, setSelectedZoneId] = useState<number | null>(null);
  const [zoneSearch, setZoneSearch] = useState("");
  const [deliveryAddress, setDeliveryAddress] = useState("");
  const [deliveryDetails, setDeliveryDetails] = useState("");
  const [paymentMethod, setPaymentMethod] = useState<"transfer" | "cash" | "wompi">("transfer");
  const [proofReference, setProofReference] = useState("");
  const [notes, setNotes] = useState("");
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  const [quote, setQuote] = useState<OrderQuote | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    Promise.all([
      apiRequest<PublicStorefront>(`/public/stores/${encodeURIComponent(slug)}`),
      apiRequest<DeliveryZone[]>(`/public/stores/${encodeURIComponent(slug)}/delivery-zones`),
    ])
      .then(([s, z]) => {
        if (!active) return;
        setStore(s);
        setZones(z);
        if (!s.config.fulfillment_modes.delivery_enabled) {
          if (s.config.fulfillment_modes.pickup_enabled) setFulfillmentType("pickup");
          else if (s.config.fulfillment_modes.digital_enabled) setFulfillmentType("digital");
        }
        if (!s.config.payment_methods.transfer_enabled) {
          if (s.config.payment_methods.cash_enabled) setPaymentMethod("cash");
          else if (s.config.payment_methods.wompi_enabled) setPaymentMethod("wompi");
        }
        setLoading(false);
      })
      .catch(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [slug]);

  // Live server-authoritative quote whenever items, zone, fulfillment, or payment method changes
  useEffect(() => {
    if (items.length === 0) return;
    let active = true;
    apiRequest<OrderQuote>(`/public/stores/${encodeURIComponent(slug)}/orders/quote`, {
      method: "POST",
      body: JSON.stringify({
        fulfillment_type: fulfillmentType,
        delivery_zone_id: fulfillmentType === "delivery" ? selectedZoneId : null,
        payment_method: paymentMethod,
        items: items.map((i) => ({
          product_id: i.productId,
          variant_id: i.variantId,
          quantity: i.quantity,
          selected_modifiers: i.modifiers,
        })),
      }),
    })
      .then((q) => {
        if (active) setQuote(q);
      })
      .catch(() => {});
    return () => {
      active = false;
    };
  }, [slug, items, fulfillmentType, selectedZoneId, paymentMethod]);

  const filteredZones = useMemo(() => {
    const q = zoneSearch.trim().toLowerCase();
    if (!q) return zones;
    return zones.filter(
      (z) =>
        z.name.toLowerCase().includes(q) ||
        z.aliases.some((a) => a.toLowerCase().includes(q))
    );
  }, [zones, zoneSearch]);

  const selectedZone = zones.find((z) => z.id === selectedZoneId) ?? null;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);
    setSubmitting(true);
    try {
      const created = await apiRequest<{ public_code: string }>(
        `/public/stores/${encodeURIComponent(slug)}/orders`,
        {
          method: "POST",
          body: JSON.stringify({
            customer_name: customerName,
            customer_phone: customerPhone,
            customer_email: customerEmail || null,
            fulfillment_type: fulfillmentType,
            delivery_zone_id: fulfillmentType === "delivery" ? selectedZoneId : null,
            delivery_address: fulfillmentType === "delivery" ? deliveryAddress : null,
            delivery_details: fulfillmentType === "delivery" ? deliveryDetails : null,
            payment_method: paymentMethod,
            payment_proof_key:
              paymentMethod === "transfer" && proofReference.trim()
                ? proofReference.trim()
                : null,
            notes: notes.trim() || null,
            items: items.map((i) => ({
              product_id: i.productId,
              variant_id: i.variantId,
              quantity: i.quantity,
              selected_modifiers: i.modifiers,
            })),
          }),
        }
      );
      clearStore(slug);
      router.push(`/store/${slug}/pedido/${created.public_code}`);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos confirmar tu pedido.");
    } finally {
      setSubmitting(false);
    }
  }

  if (loading) {
    return <main className="min-h-screen flex items-center justify-center text-sm opacity-70">Cargando pedido...</main>;
  }

  if (!store) {
    return <main className="min-h-screen flex items-center justify-center text-sm">Tienda no encontrada.</main>;
  }

  const { organization, config } = store;
  const { displayFontFamily, bodyFontFamily } = resolveStorefrontFonts(config.typography);

  return (
    <main
      className="min-h-screen pb-16"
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
      <header
        className="sticky top-0 z-20 px-5 py-4 flex items-center gap-3"
        style={{ backgroundColor: "var(--store-primary)" }}
      >
        <Link
          href={`/store/${slug}`}
          className="inline-flex items-center gap-1.5 text-sm font-semibold"
          style={{ color: "var(--store-accent)" }}
        >
          <ArrowLeft className="h-4 w-4" />
          Seguir comprando
        </Link>
        <span
          className="ml-auto text-sm font-bold uppercase tracking-wide"
          style={{ color: "var(--store-accent)", fontFamily: displayFontFamily }}
        >
          {organization.name}
        </span>
      </header>

      <div className="max-w-2xl mx-auto px-4 pt-6 space-y-6">
        <h1 className="text-2xl font-bold" style={{ fontFamily: displayFontFamily }}>
          Tu pedido
        </h1>

        {items.length === 0 ? (
          <div
            className="rounded-2xl p-8 text-center space-y-3"
            style={{ backgroundColor: "var(--store-surface)" }}
          >
            <p className="text-sm opacity-80">Tu carrito está vacío.</p>
            <Link
              href={`/store/${slug}`}
              className="inline-block rounded-full px-5 py-2.5 text-sm font-semibold text-white"
              style={{ backgroundColor: "var(--store-accent)" }}
            >
              Explorar catálogo
            </Link>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-6">
            {/* Cart Items */}
            <section
              className="rounded-2xl p-4 divide-y divide-black/10"
              style={{ backgroundColor: "var(--store-surface)" }}
            >
              {items.map((item) => (
                <div key={item.key} className="py-3 first:pt-0 last:pb-0 flex items-center justify-between gap-3">
                  <div className="min-w-0">
                    <p className="text-sm font-bold">{item.productName}</p>
                    <p className="text-xs opacity-70">
                      {item.variantLabel} · {formatCOP(item.unitPrice)} c/u
                    </p>
                  </div>
                  <div className="flex items-center gap-2 rounded-full bg-white px-2.5 py-1 border border-black/10">
                    <button
                      type="button"
                      onClick={() => updateQty(item.key, -1)}
                      className="p-0.5 cursor-pointer"
                    >
                      {item.quantity === 1 ? (
                        <Trash2 className="h-3.5 w-3.5 text-red-600" />
                      ) : (
                        <Minus className="h-3.5 w-3.5" />
                      )}
                    </button>
                    <span className="text-xs font-bold w-4 text-center">{item.quantity}</span>
                    <button
                      type="button"
                      onClick={() => updateQty(item.key, 1)}
                      className="p-0.5 cursor-pointer"
                    >
                      <Plus className="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              ))}
            </section>

            {/* Step 1: Who receives */}
            <section className="rounded-2xl border border-black/10 p-5 space-y-3 bg-white">
              <h2 className="text-base font-bold">1. ¿Quién recibe?</h2>
              <div className="grid sm:grid-cols-2 gap-3">
                <input
                  required
                  placeholder="Nombre completo"
                  value={customerName}
                  onChange={(e) => setCustomerName(e.target.value)}
                  className="rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
                />
                <input
                  required
                  type="tel"
                  placeholder="Celular WhatsApp (ej: 300 123 4567)"
                  value={customerPhone}
                  onChange={(e) => setCustomerPhone(e.target.value)}
                  className="rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
                />
              </div>
              {fulfillmentType === "digital" && (
                <input
                  type="email"
                  required
                  placeholder="Correo electrónico para entrega digital"
                  value={customerEmail}
                  onChange={(e) => setCustomerEmail(e.target.value)}
                  className="w-full rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
                />
              )}
            </section>

            {/* Step 2: Fulfillment & Delivery Zones */}
            <section className="rounded-2xl border border-black/10 p-5 space-y-4 bg-white">
              <h2 className="text-base font-bold">2. ¿Dónde lo entregamos?</h2>
              <div className="flex flex-wrap gap-2">
                {config.fulfillment_modes.delivery_enabled && (
                  <button
                    type="button"
                    onClick={() => setFulfillmentType("delivery")}
                    className="rounded-full px-4 py-1.5 text-xs font-semibold border cursor-pointer"
                    style={
                      fulfillmentType === "delivery"
                        ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                        : { borderColor: "rgba(0,0,0,0.15)" }
                    }
                  >
                    A domicilio
                  </button>
                )}
                {config.fulfillment_modes.pickup_enabled && (
                  <button
                    type="button"
                    onClick={() => setFulfillmentType("pickup")}
                    className="rounded-full px-4 py-1.5 text-xs font-semibold border cursor-pointer"
                    style={
                      fulfillmentType === "pickup"
                        ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                        : { borderColor: "rgba(0,0,0,0.15)" }
                    }
                  >
                    Recoger en tienda
                  </button>
                )}
                {config.fulfillment_modes.digital_enabled && (
                  <button
                    type="button"
                    onClick={() => setFulfillmentType("digital")}
                    className="rounded-full px-4 py-1.5 text-xs font-semibold border cursor-pointer"
                    style={
                      fulfillmentType === "digital"
                        ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                        : { borderColor: "rgba(0,0,0,0.15)" }
                    }
                  >
                    Entrega digital
                  </button>
                )}
              </div>

              {fulfillmentType === "delivery" && (
                <div className="space-y-3">
                  <div>
                    <label className="block text-xs font-medium mb-1 opacity-75">
                      Escribe y elige tu barrio
                    </label>
                    <input
                      placeholder="Buscar barrio..."
                      value={zoneSearch}
                      onChange={(e) => setZoneSearch(e.target.value)}
                      className="w-full rounded-xl border border-black/15 px-3.5 py-2 text-sm mb-2"
                    />
                    <div className="max-h-40 overflow-y-auto rounded-xl border border-black/10 divide-y divide-black/5">
                      {filteredZones.map((z) => (
                        <button
                          key={z.id}
                          type="button"
                          onClick={() => setSelectedZoneId(z.id ?? null)}
                          className={`w-full flex items-center justify-between px-3.5 py-2 text-sm text-left cursor-pointer ${
                            selectedZoneId === z.id ? "bg-emerald-50 font-semibold" : "hover:bg-neutral-50"
                          }`}
                        >
                          <span>{z.name}</span>
                          <span>{formatCOP(z.cost)}</span>
                        </button>
                      ))}
                    </div>
                    {selectedZone && (
                      <p className="mt-2 rounded-xl bg-emerald-50 px-3 py-2 text-xs font-medium text-emerald-800">
                        Domicilio {formatCOP(quote?.delivery_cost ?? selectedZone.cost)} · Entrega en {selectedZone.name}
                      </p>
                    )}
                  </div>

                  <input
                    required
                    placeholder="Dirección (Ej: Carrera 3 # 8-120)"
                    value={deliveryAddress}
                    onChange={(e) => setDeliveryAddress(e.target.value)}
                    className="w-full rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
                  />
                  <input
                    placeholder="Apto, torre, casa o indicaciones (opcional)"
                    value={deliveryDetails}
                    onChange={(e) => setDeliveryDetails(e.target.value)}
                    className="w-full rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
                  />
                </div>
              )}
            </section>

            {/* Step 3: Payment */}
            <section className="rounded-2xl border border-black/10 p-5 space-y-3 bg-white">
              <h2 className="text-base font-bold">3. ¿Cómo quieres pagar?</h2>

              {config.payment_methods.transfer_enabled && (
                <div className="rounded-xl border border-black/15 p-3.5 space-y-3">
                  <label className="flex items-center gap-2 text-sm font-semibold cursor-pointer">
                    <input
                      type="radio"
                      name="payment"
                      checked={paymentMethod === "transfer"}
                      onChange={() => setPaymentMethod("transfer")}
                    />
                    Pago por transferencia
                  </label>

                  {paymentMethod === "transfer" && (
                    <div className="space-y-2.5 pl-5">
                      {config.payment_methods.transfer_accounts.map((acc, idx) => (
                        <div
                          key={idx}
                          className="flex items-center justify-between rounded-xl bg-neutral-50 px-3 py-2 text-xs"
                        >
                          <div>
                            <p className="font-semibold">{acc.bank_name}</p>
                            <p className="font-mono">{acc.account_number}</p>
                            <p className="opacity-70">{acc.account_holder}</p>
                          </div>
                          <button
                            type="button"
                            onClick={() => {
                              void navigator.clipboard.writeText(acc.account_number);
                              setCopiedKey(`${idx}`);
                              setTimeout(() => setCopiedKey(null), 1500);
                            }}
                            className="inline-flex items-center gap-1 rounded-lg border bg-white px-2.5 py-1 text-xs font-medium cursor-pointer"
                          >
                            {copiedKey === `${idx}` ? (
                              <>
                                <Check className="h-3 w-3 text-emerald-600" /> Copiado
                              </>
                            ) : (
                              <>
                                <Copy className="h-3 w-3" /> Copiar
                              </>
                            )}
                          </button>
                        </div>
                      ))}

                      <div>
                        <label className="block text-xs font-medium mb-1">
                          Número de comprobante / referencia{" "}
                          {config.payment_methods.transfer_require_proof ? "(obligatorio)" : "(opcional)"}
                        </label>
                        <input
                          required={config.payment_methods.transfer_require_proof}
                          placeholder="Ej: Ref Nequi #847291"
                          value={proofReference}
                          onChange={(e) => setProofReference(e.target.value)}
                          className="w-full rounded-xl border border-black/15 px-3 py-2 text-xs"
                        />
                      </div>
                    </div>
                  )}
                </div>
              )}

              {config.payment_methods.cash_enabled && (
                <label className="flex items-center gap-2 rounded-xl border border-black/15 p-3.5 text-sm font-semibold cursor-pointer">
                  <input
                    type="radio"
                    name="payment"
                    checked={paymentMethod === "cash"}
                    onChange={() => setPaymentMethod("cash")}
                  />
                  Efectivo al recibir
                </label>
              )}

              {config.payment_methods.wompi_enabled && (
                <label className="flex items-center justify-between rounded-xl border border-black/15 p-3.5 text-sm font-semibold cursor-pointer">
                  <span className="flex items-center gap-2">
                    <input
                      type="radio"
                      name="payment"
                      checked={paymentMethod === "wompi"}
                      onChange={() => setPaymentMethod("wompi")}
                    />
                    Pagar en línea (Tarjeta, PSE, Nequi · Wompi)
                  </span>
                  {config.payment_methods.wompi_surcharge_percent > 0 && (
                    <span className="text-xs opacity-70">
                      +{config.payment_methods.wompi_surcharge_percent}%
                    </span>
                  )}
                </label>
              )}

              <textarea
                rows={2}
                placeholder="¿Algo que debamos saber? (opcional) Ej: sin cebolla, timbre dañado..."
                value={notes}
                onChange={(e) => setNotes(e.target.value)}
                className="w-full rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
              />
            </section>

            {/* Summary */}
            {quote && (
              <section className="rounded-2xl border border-black/10 p-5 bg-white space-y-2 text-sm">
                <h2 className="text-base font-bold mb-2">Resumen</h2>
                <div className="flex justify-between">
                  <span className="opacity-75">Subtotal</span>
                  <span>{formatCOP(quote.subtotal)}</span>
                </div>
                {fulfillmentType === "delivery" && (
                  <div className="flex justify-between">
                    <span className="opacity-75">Domicilio</span>
                    <span>{selectedZone ? formatCOP(quote.delivery_cost) : "—"}</span>
                  </div>
                )}
                {quote.payment_fee > 0 && (
                  <div className="flex justify-between">
                    <span className="opacity-75">
                      Costo de transacción ({quote.surcharge_percent}%)
                    </span>
                    <span>{formatCOP(quote.payment_fee)}</span>
                  </div>
                )}
                <div className="flex justify-between border-t border-black/10 pt-2 text-base font-bold">
                  <span>Total</span>
                  <span style={{ color: "var(--store-accent)" }}>{formatCOP(quote.total)}</span>
                </div>
              </section>
            )}

            {error && (
              <p className="rounded-xl bg-red-50 px-4 py-3 text-xs text-red-700">{error}</p>
            )}

            <button
              type="submit"
              disabled={submitting}
              className="w-full rounded-full py-3.5 text-sm font-bold text-white shadow-md transition hover:opacity-95 disabled:opacity-50 cursor-pointer"
              style={{ backgroundColor: "var(--store-accent)" }}
            >
              {submitting
                ? "Confirmando pedido..."
                : `Hacer pedido · ${formatCOP(quote?.total ?? 0)}`}
            </button>
          </form>
        )}
      </div>
    </main>
  );
}
