"use client";

import { CartItemList } from "./CartItemList";
import type { CartItem } from "@/store/cartStore";
import type { OrderQuote } from "@/lib/storefront/useOrderQuote";

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

interface Props {
  slug: string;
  items: CartItem[];
  quote: OrderQuote | null;
  quoteError: string | null;
  fulfillmentType: string;
  couponCodeInput: string;
  setCouponCodeInput: (v: string) => void;
  appliedCouponCode: string | null;
  onApplyCoupon: () => void;
  onRemoveCoupon: () => void;
  /** The cart step shows the editable item list (qty steppers, remove); every other
   * step shows a compact, read-only recap instead — the customer can still see
   * exactly what they're buying without re-editing quantities mid-checkout. */
  editable?: boolean;
}

/**
 * Shown on every step of checkout (cart, info, payment) so the customer always sees
 * what they're buying, can apply a coupon from anywhere, and sees the live total
 * update as they fill in fulfillment/payment details — never just at the very end.
 */
export function OrderSummaryCard({
  slug,
  items,
  quote,
  quoteError,
  fulfillmentType,
  couponCodeInput,
  setCouponCodeInput,
  appliedCouponCode,
  onApplyCoupon,
  onRemoveCoupon,
  editable = false,
}: Props) {
  return (
    <div className="space-y-4">
      {editable ? (
        <CartItemList slug={slug} />
      ) : (
        <section
          className="rounded-2xl p-4 divide-y divide-black/10 text-sm"
          style={{ backgroundColor: "var(--store-surface)" }}
        >
          {items.map((item) => (
            <div
              key={item.key}
              className="py-2 first:pt-0 last:pb-0 flex items-center justify-between gap-3"
            >
              <span className="min-w-0 truncate">
                {item.quantity}× {item.productName}{" "}
                <span className="opacity-60">({item.variantLabel})</span>
              </span>
              <span className="font-semibold shrink-0">
                {formatCOP(item.unitPrice * item.quantity)}
              </span>
            </div>
          ))}
        </section>
      )}

      {/* Coupon */}
      <section className="rounded-2xl border border-black/10 p-4 space-y-2 bg-white">
        <h3 className="text-sm font-bold">¿Tienes un cupón?</h3>
        {appliedCouponCode ? (
          <div className="flex items-center justify-between rounded-xl bg-emerald-50 px-3.5 py-2.5 text-sm">
            <span className="font-mono font-semibold text-emerald-800">
              {quote?.applied_coupon?.code ?? appliedCouponCode}
              {quote?.applied_coupon && ` (${quote.applied_coupon.label})`}
            </span>
            <button
              type="button"
              onClick={onRemoveCoupon}
              className="text-xs font-medium text-emerald-800 underline cursor-pointer"
            >
              Quitar
            </button>
          </div>
        ) : (
          <div className="flex gap-2">
            <input
              placeholder="Ej: BIENVENIDA20"
              value={couponCodeInput}
              onChange={(e) => setCouponCodeInput(e.target.value.toUpperCase())}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  onApplyCoupon();
                }
              }}
              className="flex-1 rounded-xl border border-black/15 px-3.5 py-2.5 text-sm font-mono uppercase"
            />
            <button
              type="button"
              onClick={onApplyCoupon}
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

      {/* Totals */}
      {quote && (
        <section className="rounded-2xl border border-black/10 p-4 bg-white space-y-2 text-sm">
          <div className="flex justify-between">
            <span className="opacity-75">Subtotal</span>
            <span>{formatCOP(quote.subtotal)}</span>
          </div>
          {fulfillmentType === "delivery" && (
            <div className="flex justify-between">
              <span className="opacity-75">Domicilio</span>
              <span>{formatCOP(quote.delivery_cost)}</span>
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
    </div>
  );
}
