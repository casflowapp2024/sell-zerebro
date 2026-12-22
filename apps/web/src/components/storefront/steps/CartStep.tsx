"use client";

import { OrderSummaryCard } from "@/components/storefront/OrderSummaryCard";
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
  couponCodeInput: string;
  setCouponCodeInput: (v: string) => void;
  appliedCouponCode: string | null;
  onApplyCoupon: () => void;
  onRemoveCoupon: () => void;
  onContinue: () => void;
}

/** Step 1: review the cart, adjust quantities, and optionally apply a coupon before
 * moving on to delivery and payment details. */
export function CartStep({
  slug,
  items,
  quote,
  quoteError,
  couponCodeInput,
  setCouponCodeInput,
  appliedCouponCode,
  onApplyCoupon,
  onRemoveCoupon,
  onContinue,
}: Props) {
  return (
    <div className="space-y-5">
      <OrderSummaryCard
        slug={slug}
        items={items}
        quote={quote}
        quoteError={quoteError}
        fulfillmentType=""
        couponCodeInput={couponCodeInput}
        setCouponCodeInput={setCouponCodeInput}
        appliedCouponCode={appliedCouponCode}
        onApplyCoupon={onApplyCoupon}
        onRemoveCoupon={onRemoveCoupon}
        editable
      />

      <button
        type="button"
        disabled={Boolean(quoteError)}
        onClick={onContinue}
        className="w-full rounded-full py-3.5 text-sm font-bold text-white shadow-md transition hover:opacity-95 disabled:opacity-50 cursor-pointer disabled:cursor-not-allowed"
        style={{ backgroundColor: "var(--store-accent)" }}
      >
        Continuar · {formatCOP(quote?.total ?? 0)}
      </button>
    </div>
  );
}
