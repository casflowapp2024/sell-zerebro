import { useEffect, useRef, useState } from "react";
import { apiRequest, ApiError } from "@/lib/api/client";
import type { CartItem } from "@/store/cartStore";
import type { AppliedCoupon } from "@/types/zerebro";

export interface OrderQuote {
  subtotal: number;
  delivery_cost: number;
  payment_fee: number;
  surcharge_percent: number;
  discount: number;
  applied_coupon?: AppliedCoupon | null;
  total: number;
  meets_zone_minimum: boolean;
  missing_for_min: number;
  free_shipping_threshold?: number | null;
  missing_for_free_shipping: number;
}

interface UseOrderQuoteOptions {
  fulfillmentType: string;
  deliveryZoneId: number | null;
  paymentMethod: string;
  /** The customer's phone, once known, so a coupon's per-customer limit can be
   * checked accurately even at preview time — omit while the customer hasn't
   * entered it yet. */
  customerPhone?: string;
  /** A coupon code to try applying. An invalid/inactive/expired code surfaces as
   * `error`, not a thrown exception the caller has to catch. */
  couponCode?: string | null;
}

const DEBOUNCE_MS = 300;

/**
 * Fetches the server-authoritative quote for the given cart, re-fetching whenever
 * `items` or the fulfillment/payment/coupon options change. Debounced so a burst of
 * quantity taps (or any other rapid change) issues one request instead of one per
 * tap, and a response is dropped if a newer request has since been issued, so a slow
 * response to an old request can never overwrite a fresher one.
 *
 * Callers must pass a referentially stable `items` array (e.g. via useMemo keyed off
 * the underlying cart store state) — a new array identity on every render would reset
 * the debounce timer on every render, not just on real changes.
 */
export function useOrderQuote(
  slug: string,
  items: CartItem[],
  opts: UseOrderQuoteOptions
): { quote: OrderQuote | null; error: string | null } {
  const [quote, setQuote] = useState<OrderQuote | null>(null);
  const [error, setError] = useState<string | null>(null);
  const requestIdRef = useRef(0);

  useEffect(() => {
    // Nothing to fetch for an empty cart. No setState here on purpose: the empty case
    // is handled by overriding the returned value below, not by synchronously
    // deriving state inside the effect.
    if (items.length === 0) return;

    const thisRequestId = ++requestIdRef.current;

    const timer = setTimeout(() => {
      apiRequest<OrderQuote>(`/public/stores/${encodeURIComponent(slug)}/orders/quote`, {
        method: "POST",
        body: JSON.stringify({
          fulfillment_type: opts.fulfillmentType,
          delivery_zone_id: opts.fulfillmentType === "delivery" ? opts.deliveryZoneId : null,
          payment_method: opts.paymentMethod,
          customer_phone: opts.customerPhone || undefined,
          coupon_code: opts.couponCode || undefined,
          items: items.map((i) => ({
            product_id: i.productId,
            variant_id: i.variantId,
            quantity: i.quantity,
            selected_modifiers: i.modifiers,
          })),
        }),
      })
        .then((q) => {
          // Discard a response that arrived after a newer request was already issued.
          if (requestIdRef.current === thisRequestId) {
            setQuote(q);
            setError(null);
          }
        })
        .catch((err) => {
          if (requestIdRef.current !== thisRequestId) return;
          // A bad coupon code (or any other quote failure) must reach the UI, not
          // vanish silently — the customer typed something and deserves to know why
          // it didn't work.
          setError(err instanceof ApiError ? err.message : "No pudimos calcular tu pedido.");
        });
    }, DEBOUNCE_MS);

    return () => clearTimeout(timer);
  }, [
    slug,
    items,
    opts.fulfillmentType,
    opts.deliveryZoneId,
    opts.paymentMethod,
    opts.customerPhone,
    opts.couponCode,
  ]);

  if (items.length === 0) {
    return { quote: null, error: null };
  }
  return { quote, error };
}
