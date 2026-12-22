"use client";

import { useMemo, useState } from "react";
import { Check, Copy } from "lucide-react";
import { apiRequest, ApiError } from "@/lib/api/client";
import { ImageUploadField } from "@/components/ui/ImageUploadField";
import { buildScheduleDays } from "@/lib/storefront/schedule";
import { useOrderQuote } from "@/lib/storefront/useOrderQuote";
import { useCartStore } from "@/store/cartStore";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

interface Props {
  slug: string;
  store: PublicStorefront;
  zones: DeliveryZone[];
  /** Only affects spacing: the sheet is tighter than the full page. */
  variant: "sheet" | "page";
  onSuccess: (publicCode: string) => void;
}

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

/**
 * The customer-info, fulfillment, scheduling, and payment steps of checkout, plus the
 * live quote summary and submit button. Deliberately does not render the cart's item
 * list (see CartItemList) — this is "fill out the order," that is "look at what's in
 * it," and the cart sheet needs them as two separately navigable views.
 */
export function CheckoutForm({ slug, store, zones, variant, onSuccess }: Props) {
  const { organization, config } = store;

  const allItems = useCartStore((s) => s.items);
  const clearStore = useCartStore((s) => s.clearStore);
  const items = useMemo(() => allItems.filter((i) => i.storeSlug === slug), [allItems, slug]);

  const [customerName, setCustomerName] = useState("");
  const [customerPhone, setCustomerPhone] = useState("");
  const [customerEmail, setCustomerEmail] = useState("");
  const [fulfillmentType, setFulfillmentType] = useState<"delivery" | "pickup" | "digital">(() => {
    if (config.fulfillment_modes.delivery_enabled) return "delivery";
    if (config.fulfillment_modes.pickup_enabled) return "pickup";
    return "digital";
  });
  const [selectedZoneId, setSelectedZoneId] = useState<number | null>(null);
  const [zoneSearch, setZoneSearch] = useState("");
  const [deliveryAddress, setDeliveryAddress] = useState("");
  const [deliveryDetails, setDeliveryDetails] = useState("");
  const [paymentMethod, setPaymentMethod] = useState<"transfer" | "cash" | "wompi">(() => {
    if (config.payment_methods.transfer_enabled) return "transfer";
    if (config.payment_methods.cash_enabled) return "cash";
    return "wompi";
  });
  // The uploaded transfer receipt is what actually satisfies a merchant's "proof
  // required" rule (payment_proof_key). The reference text is a separate, always-
  // optional convenience for customers whose bank gives no clear screenshot — it
  // travels in `notes`, never as a stand-in for the real proof key.
  const [proofImageKey, setProofImageKey] = useState<string | null>(null);
  const [proofPreviewUrl, setProofPreviewUrl] = useState<string | null>(null);
  const [proofReference, setProofReference] = useState("");
  const [notes, setNotes] = useState("");
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  // Scheduling: when the store is closed, or the customer just prefers to order ahead.
  const [wantsSchedule, setWantsSchedule] = useState(() => !store.is_open_now && config.fulfillment_modes.scheduled_enabled);
  const [scheduledDayIndex, setScheduledDayIndex] = useState(0);
  const [scheduledSlotIso, setScheduledSlotIso] = useState<string | null>(() => {
    if (store.is_open_now || !config.fulfillment_modes.scheduled_enabled) return null;
    const firstDay = buildScheduleDays(config.business_hours, organization.timezone)[0];
    return firstDay?.slots[0]?.at.toISOString() ?? null;
  });

  const [submitting, setSubmitting] = useState(false);
  const [error, setError] = useState<string | null>(null);

  const [couponCodeInput, setCouponCodeInput] = useState("");
  const [appliedCouponCode, setAppliedCouponCode] = useState<string | null>(null);

  const { quote, error: quoteError } = useOrderQuote(slug, items, {
    fulfillmentType,
    deliveryZoneId: selectedZoneId,
    paymentMethod,
    customerPhone,
    couponCode: appliedCouponCode,
  });

  function handleApplyCoupon() {
    const code = couponCodeInput.trim();
    if (code) setAppliedCouponCode(code);
  }

  function handleRemoveCoupon() {
    setAppliedCouponCode(null);
    setCouponCodeInput("");
  }

  async function handleProofUpload(file: File) {
    const formData = new FormData();
    formData.append("file", file);
    const result = await apiRequest<{ proof_key: string }>(
      `/public/stores/${encodeURIComponent(slug)}/payment-proof`,
      { method: "POST", body: formData }
    );
    // The upload response only carries the storage key (it's not resolved to a public
    // URL for an order that doesn't exist yet), so the preview is the picked file
    // itself rather than anything the server returns.
    return { image_key: result.proof_key, image_url: URL.createObjectURL(file) };
  }

  function handleProofUploaded(result: { image_key: string; image_url: string }) {
    setProofImageKey(result.image_key);
    setProofPreviewUrl(result.image_url);
  }

  function handleProofRemove() {
    setProofImageKey(null);
    setProofPreviewUrl(null);
  }

  // store/zones never change after the initial load, so this is safe to treat as a
  // fixed list rather than something that needs re-syncing.
  const scheduleDays = useMemo(
    () => buildScheduleDays(config.business_hours, organization.timezone),
    [config.business_hours, organization.timezone]
  );
  const safeDayIndex = Math.min(scheduledDayIndex, Math.max(scheduleDays.length - 1, 0));

  function handleSelectScheduleDay(idx: number) {
    setScheduledDayIndex(idx);
    const firstSlot = scheduleDays[idx]?.slots[0];
    setScheduledSlotIso(firstSlot ? firstSlot.at.toISOString() : null);
  }

  const filteredZones = useMemo(() => {
    const q = zoneSearch.trim().toLowerCase();
    if (!q) return zones;
    return zones.filter(
      (z) => z.name.toLowerCase().includes(q) || z.aliases.some((a) => a.toLowerCase().includes(q))
    );
  }, [zones, zoneSearch]);

  const selectedZone = zones.find((z) => z.id === selectedZoneId) ?? null;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError(null);

    if (
      paymentMethod === "transfer" &&
      config.payment_methods.transfer_require_proof &&
      !proofImageKey
    ) {
      setError("Sube una foto de tu comprobante de transferencia para confirmar el pedido.");
      return;
    }

    setSubmitting(true);
    try {
      const combinedNotes = [
        proofReference.trim() ? `Referencia de pago: ${proofReference.trim()}` : null,
        notes.trim() || null,
      ]
        .filter(Boolean)
        .join(" · ");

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
            payment_proof_key: paymentMethod === "transfer" ? proofImageKey : null,
            notes: combinedNotes || null,
            scheduled_for: wantsSchedule ? scheduledSlotIso : null,
            coupon_code: appliedCouponCode,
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
      onSuccess(created.public_code);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No pudimos confirmar tu pedido.");
    } finally {
      setSubmitting(false);
    }
  }

  const storeCannotTakeOrder = !store.is_open_now && !config.fulfillment_modes.scheduled_enabled;
  const scheduleIncomplete = wantsSchedule && !scheduledSlotIso;
  // A quote error while a coupon is applied means that coupon is invalid/expired/
  // exhausted — submitting would just fail the same way server-side, so block it
  // and let the inline message (rendered next to the coupon field) explain why.
  const couponInvalid = Boolean(appliedCouponCode && quoteError);
  const blocked = storeCannotTakeOrder || scheduleIncomplete || couponInvalid;

  return (
    <form onSubmit={handleSubmit} className={variant === "sheet" ? "space-y-5" : "space-y-6"}>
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
              <label className="block text-xs font-medium mb-1 opacity-75">Escribe y elige tu barrio</label>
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
                  Domicilio {formatCOP(quote?.delivery_cost ?? selectedZone.cost)} · Entrega en{" "}
                  {selectedZone.name}
                </p>
              )}
              {selectedZone &&
                quote &&
                quote.free_shipping_threshold != null &&
                (quote.missing_for_free_shipping > 0 ? (
                  <div className="mt-2 space-y-1.5">
                    <p className="text-xs font-medium" style={{ color: "var(--store-accent)" }}>
                      Te faltan {formatCOP(quote.missing_for_free_shipping)} para el domicilio
                      gratis.
                    </p>
                    <div className="h-1.5 w-full overflow-hidden rounded-full bg-black/10">
                      <div
                        className="h-full rounded-full transition-all"
                        style={{
                          width: `${Math.min(100, (quote.subtotal / quote.free_shipping_threshold) * 100)}%`,
                          backgroundColor: "var(--store-accent)",
                        }}
                      />
                    </div>
                  </div>
                ) : (
                  <p className="mt-2 rounded-xl bg-emerald-50 px-3 py-2 text-xs font-bold text-emerald-800">
                    ¡Domicilio gratis desbloqueado!
                  </p>
                ))}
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

      {/* Step 2b: Scheduling */}
      {config.fulfillment_modes.scheduled_enabled && (
        <section className="rounded-2xl border border-black/10 p-5 space-y-3 bg-white">
          <h2 className="text-base font-bold">¿Cuándo lo quieres?</h2>
          <div className="flex flex-wrap gap-2">
            <button
              type="button"
              disabled={!store.is_open_now}
              onClick={() => setWantsSchedule(false)}
              className="rounded-full px-4 py-1.5 text-xs font-semibold border cursor-pointer disabled:cursor-not-allowed disabled:opacity-40"
              style={
                !wantsSchedule
                  ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                  : { borderColor: "rgba(0,0,0,0.15)" }
              }
            >
              Lo antes posible
            </button>
            <button
              type="button"
              onClick={() => setWantsSchedule(true)}
              className="rounded-full px-4 py-1.5 text-xs font-semibold border cursor-pointer"
              style={
                wantsSchedule
                  ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                  : { borderColor: "rgba(0,0,0,0.15)" }
              }
            >
              Programar
            </button>
          </div>

          {!store.is_open_now && (
            <p className="rounded-xl bg-amber-50 px-3 py-2 text-xs text-amber-800">
              La tienda está cerrada en este momento. Programa tu pedido para cuando abramos.
            </p>
          )}

          {wantsSchedule &&
            (scheduleDays.length === 0 ? (
              <p className="text-xs opacity-70">No hay horarios disponibles para programar en este momento.</p>
            ) : (
              <div className="space-y-3">
                <div className="flex gap-2 overflow-x-auto pb-1">
                  {scheduleDays.map((day, idx) => (
                    <button
                      key={day.weekday + idx}
                      type="button"
                      onClick={() => handleSelectScheduleDay(idx)}
                      className="shrink-0 rounded-full px-3.5 py-1.5 text-xs font-semibold border cursor-pointer"
                      style={
                        idx === safeDayIndex
                          ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                          : { borderColor: "rgba(0,0,0,0.15)" }
                      }
                    >
                      {day.label}
                    </button>
                  ))}
                </div>
                <div className="flex flex-wrap gap-2">
                  {scheduleDays[safeDayIndex]?.slots.map((slot) => (
                    <button
                      key={slot.at.toISOString()}
                      type="button"
                      onClick={() => setScheduledSlotIso(slot.at.toISOString())}
                      className="rounded-lg border px-3 py-1.5 text-xs font-medium cursor-pointer"
                      style={
                        scheduledSlotIso === slot.at.toISOString()
                          ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                          : { borderColor: "rgba(0,0,0,0.15)" }
                      }
                    >
                      {slot.label}
                    </button>
                  ))}
                </div>
              </div>
            ))}
        </section>
      )}

      {!config.fulfillment_modes.scheduled_enabled && !store.is_open_now && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-xs text-red-700">
          La tienda está cerrada en este momento y no acepta pedidos programados. Vuelve cuando
          abramos para confirmar tu pedido.
        </p>
      )}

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

                <ImageUploadField
                  label={`Foto del comprobante ${
                    config.payment_methods.transfer_require_proof ? "(obligatorio)" : "(opcional)"
                  }`}
                  helperText="JPG, PNG, WebP o GIF. Máximo 5 MB."
                  previewUrl={proofPreviewUrl}
                  onUpload={handleProofUpload}
                  onUploaded={handleProofUploaded}
                  onRemove={handleProofRemove}
                />

                <div>
                  <label className="block text-xs font-medium mb-1">
                    Número de referencia (opcional)
                  </label>
                  <input
                    placeholder="Ej: Ref Nequi #847291"
                    value={proofReference}
                    onChange={(e) => setProofReference(e.target.value)}
                    className="w-full rounded-xl border border-black/15 px-3 py-2 text-xs"
                  />
                  <p className="mt-1 text-[11px] opacity-60">
                    Algunos bancos no dan una captura clara: si prefieres, escribe aquí el número de
                    tu transferencia.
                  </p>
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
              <span className="text-xs opacity-70">+{config.payment_methods.wompi_surcharge_percent}%</span>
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

      {/* Coupon */}
      <section className="rounded-2xl border border-black/10 p-5 space-y-2 bg-white">
        <h2 className="text-base font-bold">¿Tienes un cupón?</h2>
        {appliedCouponCode ? (
          <div className="flex items-center justify-between rounded-xl bg-emerald-50 px-3.5 py-2.5 text-sm">
            <span className="font-mono font-semibold text-emerald-800">
              {quote?.applied_coupon?.code ?? appliedCouponCode}
              {quote?.applied_coupon && ` (${quote.applied_coupon.label})`}
            </span>
            <button
              type="button"
              onClick={handleRemoveCoupon}
              className="text-xs font-medium text-emerald-800 underline cursor-pointer"
            >
              Quitar
            </button>
          </div>
        ) : (
          // A nested <form> here (this already sits inside the page's main
          // checkout <form>) is invalid HTML: the submit event bubbles up and
          // also fires the outer form's onSubmit, placing the order early with
          // whatever fields happen to be filled in and wiping the rest. Plain
          // elements plus an explicit button type="button" avoid that entirely.
          <div className="flex gap-2">
            <input
              placeholder="Ej: BIENVENIDA20"
              value={couponCodeInput}
              onChange={(e) => setCouponCodeInput(e.target.value.toUpperCase())}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  handleApplyCoupon();
                }
              }}
              className="flex-1 rounded-xl border border-black/15 px-3.5 py-2.5 text-sm font-mono uppercase"
            />
            <button
              type="button"
              onClick={handleApplyCoupon}
              className="rounded-xl px-4 py-2.5 text-sm font-semibold text-white cursor-pointer"
              style={{ backgroundColor: "var(--store-accent)" }}
            >
              Aplicar
            </button>
          </div>
        )}
        {quoteError && (
          <p className="rounded-lg bg-red-50 px-3 py-2 text-xs text-red-700">{quoteError}</p>
        )}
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
          {quote.discount > 0 && (
            <div className="flex justify-between text-emerald-700">
              <span>Cupón {quote.applied_coupon?.code}</span>
              <span>-{formatCOP(quote.discount)}</span>
            </div>
          )}
          {quote.payment_fee > 0 && (
            <div className="flex justify-between">
              <span className="opacity-75">Costo de transacción ({quote.surcharge_percent}%)</span>
              <span>{formatCOP(quote.payment_fee)}</span>
            </div>
          )}
          <div className="flex justify-between border-t border-black/10 pt-2 text-base font-bold">
            <span>Total</span>
            <span style={{ color: "var(--store-accent)" }}>{formatCOP(quote.total)}</span>
          </div>
        </section>
      )}

      {error && <p className="rounded-xl bg-red-50 px-4 py-3 text-xs text-red-700">{error}</p>}

      <button
        type="submit"
        disabled={submitting || blocked}
        className="w-full rounded-full py-3.5 text-sm font-bold text-white shadow-md transition hover:opacity-95 disabled:opacity-50 cursor-pointer disabled:cursor-not-allowed"
        style={{ backgroundColor: "var(--store-accent)" }}
      >
        {submitting
          ? "Confirmando pedido..."
          : storeCannotTakeOrder
            ? "La tienda está cerrada"
            : scheduleIncomplete
              ? "Elige una hora para tu pedido"
              : couponInvalid
                ? "Corrige o quita el cupón"
                : `Hacer pedido · ${formatCOP(quote?.total ?? 0)}`}
      </button>
    </form>
  );
}
