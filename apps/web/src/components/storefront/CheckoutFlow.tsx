"use client";

import { useMemo, useState } from "react";
import { apiRequest, ApiError } from "@/lib/api/client";
import { buildScheduleDays } from "@/lib/storefront/schedule";
import { useOrderQuote } from "@/lib/storefront/useOrderQuote";
import { useCartStore } from "@/store/cartStore";
import { useCartUiStore, type CartSheetView } from "@/store/cartUiStore";
import { CheckoutSteps } from "./CheckoutSteps";
import { CartStep } from "./steps/CartStep";
import { InfoStep } from "./steps/InfoStep";
import { PaymentStep } from "./steps/PaymentStep";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

interface Props {
  slug: string;
  store: PublicStorefront;
  zones: DeliveryZone[];
  /** Only affects spacing: the sheet is tighter than the full page. */
  variant: "sheet" | "page";
  onSuccess: (publicCode: string) => void;
}

/**
 * The full checkout flow as three steps — cart, info, payment — modeled after a
 * familiar e-commerce pattern (cart review, then details, then payment) rather than
 * one long scrolling form. Every step shows the same order summary and lets the
 * customer apply a coupon, so the total is never a surprise only revealed at the end.
 *
 * All state lives here (not split per step) because the live quote needs the
 * customer's fulfillment/payment/coupon choices regardless of which step is showing,
 * and because the three steps must share one coherent "what is this order" state.
 */
export function CheckoutFlow({ slug, store, zones, variant, onSuccess }: Props) {
  const { organization, config } = store;
  const { view, setView } = useCartUiStore();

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

  // Scheduling: when the store is closed, or the customer just prefers to order ahead.
  const [wantsSchedule, setWantsSchedule] = useState(
    () => !store.is_open_now && config.fulfillment_modes.scheduled_enabled
  );
  const [scheduledDayIndex, setScheduledDayIndex] = useState(0);
  const [scheduledSlotIso, setScheduledSlotIso] = useState<string | null>(() => {
    if (store.is_open_now || !config.fulfillment_modes.scheduled_enabled) return null;
    const firstDay = buildScheduleDays(config.business_hours, organization.timezone)[0];
    return firstDay?.slots[0]?.at.toISOString() ?? null;
  });

  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<string | null>(null);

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

  const scheduleDays = useMemo(
    () => buildScheduleDays(config.business_hours, organization.timezone),
    [config.business_hours, organization.timezone]
  );

  function handleSelectScheduleDay(idx: number) {
    setScheduledDayIndex(idx);
    const firstSlot = scheduleDays[idx]?.slots[0];
    setScheduledSlotIso(firstSlot ? firstSlot.at.toISOString() : null);
  }

  async function handleSubmit() {
    setSubmitError(null);

    if (paymentMethod === "transfer" && config.payment_methods.transfer_require_proof && !proofImageKey) {
      setSubmitError("Sube una foto de tu comprobante de transferencia para confirmar el pedido.");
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
      setSubmitError(err instanceof ApiError ? err.message : "No pudimos confirmar tu pedido.");
    } finally {
      setSubmitting(false);
    }
  }

  const storeCannotTakeOrder = !store.is_open_now && !config.fulfillment_modes.scheduled_enabled;
  const scheduleIncomplete = wantsSchedule && !scheduledSlotIso;
  const blocked = storeCannotTakeOrder || scheduleIncomplete || Boolean(quoteError);

  function goTo(next: CartSheetView) {
    setView(next);
  }

  return (
    <div className={variant === "sheet" ? "space-y-4" : "space-y-5"}>
      <CheckoutSteps current={view} onNavigate={goTo} />

      {view === "items" && (
        <CartStep
          slug={slug}
          items={items}
          quote={quote}
          quoteError={quoteError}
          couponCodeInput={couponCodeInput}
          setCouponCodeInput={setCouponCodeInput}
          appliedCouponCode={appliedCouponCode}
          onApplyCoupon={handleApplyCoupon}
          onRemoveCoupon={handleRemoveCoupon}
          onContinue={() => goTo("info")}
        />
      )}

      {view === "info" && (
        <InfoStep
          slug={slug}
          store={store}
          zones={zones}
          items={items}
          quote={quote}
          quoteError={quoteError}
          couponCodeInput={couponCodeInput}
          setCouponCodeInput={setCouponCodeInput}
          appliedCouponCode={appliedCouponCode}
          onApplyCoupon={handleApplyCoupon}
          onRemoveCoupon={handleRemoveCoupon}
          customerName={customerName}
          setCustomerName={setCustomerName}
          customerPhone={customerPhone}
          setCustomerPhone={setCustomerPhone}
          customerEmail={customerEmail}
          setCustomerEmail={setCustomerEmail}
          fulfillmentType={fulfillmentType}
          setFulfillmentType={setFulfillmentType}
          selectedZoneId={selectedZoneId}
          setSelectedZoneId={setSelectedZoneId}
          deliveryAddress={deliveryAddress}
          setDeliveryAddress={setDeliveryAddress}
          deliveryDetails={deliveryDetails}
          setDeliveryDetails={setDeliveryDetails}
          wantsSchedule={wantsSchedule}
          setWantsSchedule={setWantsSchedule}
          scheduleDays={scheduleDays}
          scheduledDayIndex={scheduledDayIndex}
          onSelectScheduleDay={handleSelectScheduleDay}
          scheduledSlotIso={scheduledSlotIso}
          setScheduledSlotIso={setScheduledSlotIso}
          onBack={() => goTo("items")}
          onContinue={() => goTo("payment")}
        />
      )}

      {view === "payment" && (
        <PaymentStep
          slug={slug}
          store={store}
          items={items}
          quote={quote}
          quoteError={quoteError}
          fulfillmentType={fulfillmentType}
          couponCodeInput={couponCodeInput}
          setCouponCodeInput={setCouponCodeInput}
          appliedCouponCode={appliedCouponCode}
          onApplyCoupon={handleApplyCoupon}
          onRemoveCoupon={handleRemoveCoupon}
          paymentMethod={paymentMethod}
          setPaymentMethod={setPaymentMethod}
          proofPreviewUrl={proofPreviewUrl}
          onProofUpload={handleProofUpload}
          onProofUploaded={handleProofUploaded}
          onProofRemove={handleProofRemove}
          proofReference={proofReference}
          setProofReference={setProofReference}
          notes={notes}
          setNotes={setNotes}
          submitting={submitting}
          submitError={submitError}
          blocked={blocked}
          onBack={() => goTo("info")}
          onSubmit={handleSubmit}
        />
      )}
    </div>
  );
}
