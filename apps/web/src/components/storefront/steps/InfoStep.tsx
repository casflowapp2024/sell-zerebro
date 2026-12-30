"use client";

import { useState } from "react";
import { ArrowLeft } from "lucide-react";
import { OrderSummaryCard } from "@/components/storefront/OrderSummaryCard";
import type { ScheduleDay } from "@/lib/storefront/schedule";
import { validateCustomerInfo, type FieldErrors } from "@/lib/storefront/checkoutValidation";
import {
  COUNTRY_DIAL_OPTIONS,
  buildE164Phone,
  detectDefaultCountryISO,
  splitPhoneWithDialCode,
} from "@/lib/phone/countryDialCodes";
import type { CartItem } from "@/store/cartStore";
import type { OrderQuote } from "@/lib/storefront/useOrderQuote";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

interface Props {
  slug: string;
  store: PublicStorefront;
  zones: DeliveryZone[];
  items: CartItem[];
  quote: OrderQuote | null;
  quoteError: string | null;
  couponCodeInput: string;
  setCouponCodeInput: (v: string) => void;
  appliedCouponCode: string | null;
  onApplyCoupon: () => void;
  onRemoveCoupon: () => void;

  customerName: string;
  setCustomerName: (v: string) => void;
  customerPhone: string;
  setCustomerPhone: (v: string) => void;
  customerEmail: string;
  setCustomerEmail: (v: string) => void;
  fulfillmentType: "delivery" | "pickup" | "digital";
  setFulfillmentType: (v: "delivery" | "pickup" | "digital") => void;
  selectedZoneId: number | null;
  setSelectedZoneId: (v: number | null) => void;
  deliveryAddress: string;
  setDeliveryAddress: (v: string) => void;
  deliveryDetails: string;
  setDeliveryDetails: (v: string) => void;
  wantsSchedule: boolean;
  setWantsSchedule: (v: boolean) => void;
  scheduleDays: ScheduleDay[];
  scheduledDayIndex: number;
  onSelectScheduleDay: (idx: number) => void;
  scheduledSlotIso: string | null;
  setScheduledSlotIso: (v: string | null) => void;

  onBack: () => void;
  onContinue: () => void;
}

/** Step 2: who receives the order, where it goes, and when — validated in Spanish
 * before advancing, instead of relying on the browser's native (English) "required"
 * popup. */
export function InfoStep({
  slug,
  store,
  zones,
  items,
  quote,
  quoteError,
  couponCodeInput,
  setCouponCodeInput,
  appliedCouponCode,
  onApplyCoupon,
  onRemoveCoupon,
  customerName,
  setCustomerName,
  customerPhone,
  setCustomerPhone,
  customerEmail,
  setCustomerEmail,
  fulfillmentType,
  setFulfillmentType,
  selectedZoneId,
  setSelectedZoneId,
  deliveryAddress,
  setDeliveryAddress,
  deliveryDetails,
  setDeliveryDetails,
  wantsSchedule,
  setWantsSchedule,
  scheduleDays,
  scheduledDayIndex,
  onSelectScheduleDay,
  scheduledSlotIso,
  setScheduledSlotIso,
  onBack,
  onContinue,
}: Props) {
  const { config } = store;
  const [zoneSearch, setZoneSearch] = useState("");
  const [fieldErrors, setFieldErrors] = useState<FieldErrors>({});
  const defaultCountryISO = detectDefaultCountryISO(store.organization?.timezone);
  const parsedPhone = splitPhoneWithDialCode(customerPhone, defaultCountryISO);
  const [countryISO, setCountryISO] = useState<string>(parsedPhone.iso);
  const localPhone = parsedPhone.localNumber;

  const filteredZones = zones.filter((z) => {
    const q = zoneSearch.trim().toLowerCase();
    if (!q) return true;
    return z.name.toLowerCase().includes(q) || z.aliases.some((a) => a.toLowerCase().includes(q));
  });
  const selectedZone = zones.find((z) => z.id === selectedZoneId) ?? null;
  const safeDayIndex = Math.min(scheduledDayIndex, Math.max(scheduleDays.length - 1, 0));

  const storeCannotTakeOrder = !store.is_open_now && !config.fulfillment_modes.scheduled_enabled;

  function handleContinue() {
    const errors = validateCustomerInfo({
      customerName,
      customerPhone,
      customerEmail,
      fulfillmentType,
      selectedZoneId,
      deliveryAddress,
      wantsSchedule,
      scheduledSlotIso,
    });
    setFieldErrors(errors);
    if (Object.keys(errors).length === 0) onContinue();
  }

  return (
    <div className="space-y-5">
      <button
        type="button"
        onClick={onBack}
        className="inline-flex items-center gap-1.5 text-sm font-semibold cursor-pointer"
        style={{ color: "var(--store-accent)" }}
      >
        <ArrowLeft className="h-4 w-4" /> Volver al carrito
      </button>

      {/* Who receives */}
      <section className="rounded-2xl border border-black/10 p-5 space-y-3 bg-white">
        <h2 className="text-base font-bold">¿Quién recibe?</h2>
        <div className="grid sm:grid-cols-2 gap-3">
          <div>
            <input
              placeholder="Nombre completo"
              value={customerName}
              onChange={(e) => setCustomerName(e.target.value)}
              className={`w-full rounded-xl border px-3.5 py-2.5 text-sm ${
                fieldErrors.customerName ? "border-red-400" : "border-black/15"
              }`}
            />
            {fieldErrors.customerName && (
              <p className="mt-1 text-xs text-red-600">{fieldErrors.customerName}</p>
            )}
          </div>
          <div>
            <div
              className={`flex rounded-xl border overflow-hidden bg-white ${
                fieldErrors.customerPhone ? "border-red-400" : "border-black/15"
              }`}
            >
              <select
                aria-label="Indicativo de país"
                value={countryISO}
                onChange={(e) => {
                  const nextISO = e.target.value;
                  setCountryISO(nextISO);
                  if (localPhone) {
                    setCustomerPhone(buildE164Phone(nextISO, localPhone));
                  }
                }}
                className="bg-black/[0.03] border-r border-black/10 px-2.5 py-2.5 text-xs font-medium text-neutral-800 focus:outline-none cursor-pointer"
              >
                {COUNTRY_DIAL_OPTIONS.map((c) => (
                  <option key={c.iso} value={c.iso}>
                    {c.iso} +{c.dialCode}
                  </option>
                ))}
              </select>
              <input
                type="tel"
                placeholder="Celular WhatsApp (ej: 300 123 4567)"
                value={localPhone}
                onChange={(e) =>
                  setCustomerPhone(buildE164Phone(countryISO, e.target.value))
                }
                className="flex-1 min-w-0 px-3 py-2.5 text-sm focus:outline-none"
              />
            </div>
            {fieldErrors.customerPhone && (
              <p className="mt-1 text-xs text-red-600">{fieldErrors.customerPhone}</p>
            )}
          </div>
        </div>
        {fulfillmentType === "digital" && (
          <div>
            <input
              type="email"
              placeholder="Correo electrónico para entrega digital"
              value={customerEmail}
              onChange={(e) => setCustomerEmail(e.target.value)}
              className={`w-full rounded-xl border px-3.5 py-2.5 text-sm ${
                fieldErrors.customerEmail ? "border-red-400" : "border-black/15"
              }`}
            />
            {fieldErrors.customerEmail && (
              <p className="mt-1 text-xs text-red-600">{fieldErrors.customerEmail}</p>
            )}
          </div>
        )}
      </section>

      {/* Fulfillment & Delivery Zones */}
      <section className="rounded-2xl border border-black/10 p-5 space-y-4 bg-white">
        <h2 className="text-base font-bold">¿Dónde lo entregamos?</h2>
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
              <div
                className={`max-h-40 overflow-y-auto rounded-xl border divide-y divide-black/5 ${
                  fieldErrors.selectedZoneId ? "border-red-400" : "border-black/10"
                }`}
              >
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
              {fieldErrors.selectedZoneId && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.selectedZoneId}</p>
              )}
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

            <div>
              <input
                placeholder="Dirección (Ej: Carrera 3 # 8-120)"
                value={deliveryAddress}
                onChange={(e) => setDeliveryAddress(e.target.value)}
                className={`w-full rounded-xl border px-3.5 py-2.5 text-sm ${
                  fieldErrors.deliveryAddress ? "border-red-400" : "border-black/15"
                }`}
              />
              {fieldErrors.deliveryAddress && (
                <p className="mt-1 text-xs text-red-600">{fieldErrors.deliveryAddress}</p>
              )}
            </div>
            <input
              placeholder="Apto, torre, casa o indicaciones (opcional)"
              value={deliveryDetails}
              onChange={(e) => setDeliveryDetails(e.target.value)}
              className="w-full rounded-xl border border-black/15 px-3.5 py-2.5 text-sm"
            />
          </div>
        )}
      </section>

      {/* Scheduling */}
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
                      onClick={() => onSelectScheduleDay(idx)}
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
          {fieldErrors.scheduledSlotIso && (
            <p className="text-xs text-red-600">{fieldErrors.scheduledSlotIso}</p>
          )}
        </section>
      )}

      {!config.fulfillment_modes.scheduled_enabled && !store.is_open_now && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-xs text-red-700">
          La tienda está cerrada en este momento y no acepta pedidos programados. Vuelve cuando
          abramos para confirmar tu pedido.
        </p>
      )}

      <OrderSummaryCard
        slug={slug}
        items={items}
        quote={quote}
        quoteError={quoteError}
        fulfillmentType={fulfillmentType}
        couponCodeInput={couponCodeInput}
        setCouponCodeInput={setCouponCodeInput}
        appliedCouponCode={appliedCouponCode}
        onApplyCoupon={onApplyCoupon}
        onRemoveCoupon={onRemoveCoupon}
      />

      <button
        type="button"
        disabled={storeCannotTakeOrder || Boolean(quoteError)}
        onClick={handleContinue}
        className="w-full rounded-full py-3.5 text-sm font-bold text-white shadow-md transition hover:opacity-95 disabled:opacity-50 cursor-pointer disabled:cursor-not-allowed"
        style={{ backgroundColor: "var(--store-accent)" }}
      >
        {storeCannotTakeOrder ? "La tienda está cerrada" : "Continuar al pago"}
      </button>
    </div>
  );
}
