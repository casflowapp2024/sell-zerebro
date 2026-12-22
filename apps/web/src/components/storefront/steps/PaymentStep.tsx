"use client";

import { useState } from "react";
import { ArrowLeft, Check, Copy } from "lucide-react";
import { ImageUploadField } from "@/components/ui/ImageUploadField";
import { OrderSummaryCard } from "@/components/storefront/OrderSummaryCard";
import type { CartItem } from "@/store/cartStore";
import type { OrderQuote } from "@/lib/storefront/useOrderQuote";
import type { PublicStorefront } from "@/types/zerebro";

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

interface Props {
  slug: string;
  store: PublicStorefront;
  items: CartItem[];
  quote: OrderQuote | null;
  quoteError: string | null;
  fulfillmentType: string;
  couponCodeInput: string;
  setCouponCodeInput: (v: string) => void;
  appliedCouponCode: string | null;
  onApplyCoupon: () => void;
  onRemoveCoupon: () => void;

  paymentMethod: "transfer" | "cash" | "wompi";
  setPaymentMethod: (v: "transfer" | "cash" | "wompi") => void;
  proofPreviewUrl: string | null;
  onProofUpload: (file: File) => Promise<{ image_key: string; image_url: string }>;
  onProofUploaded: (result: { image_key: string; image_url: string }) => void;
  onProofRemove: () => void;
  proofReference: string;
  setProofReference: (v: string) => void;
  notes: string;
  setNotes: (v: string) => void;

  submitting: boolean;
  submitError: string | null;
  blocked: boolean;
  onBack: () => void;
  onSubmit: () => void;
}

/** Step 3: payment method, transfer proof, and final confirmation. */
export function PaymentStep({
  slug,
  store,
  items,
  quote,
  quoteError,
  fulfillmentType,
  couponCodeInput,
  setCouponCodeInput,
  appliedCouponCode,
  onApplyCoupon,
  onRemoveCoupon,
  paymentMethod,
  setPaymentMethod,
  proofPreviewUrl,
  onProofUpload,
  onProofUploaded,
  onProofRemove,
  proofReference,
  setProofReference,
  notes,
  setNotes,
  submitting,
  submitError,
  blocked,
  onBack,
  onSubmit,
}: Props) {
  const { config } = store;
  const [copiedKey, setCopiedKey] = useState<string | null>(null);

  return (
    <div className="space-y-5">
      <button
        type="button"
        onClick={onBack}
        className="inline-flex items-center gap-1.5 text-sm font-semibold cursor-pointer"
        style={{ color: "var(--store-accent)" }}
      >
        <ArrowLeft className="h-4 w-4" /> Volver
      </button>

      <section className="rounded-2xl border border-black/10 p-5 space-y-3 bg-white">
        <h2 className="text-base font-bold">¿Cómo quieres pagar?</h2>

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
                  onUpload={onProofUpload}
                  onUploaded={onProofUploaded}
                  onRemove={onProofRemove}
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

      {submitError && (
        <p className="rounded-xl bg-red-50 px-4 py-3 text-xs text-red-700">{submitError}</p>
      )}

      <button
        type="button"
        disabled={submitting || blocked}
        onClick={onSubmit}
        className="w-full rounded-full py-3.5 text-sm font-bold text-white shadow-md transition hover:opacity-95 disabled:opacity-50 cursor-pointer disabled:cursor-not-allowed"
        style={{ backgroundColor: "var(--store-accent)" }}
      >
        {submitting
          ? "Confirmando pedido..."
          : quoteError
            ? "Revisa tu pedido"
            : `Hacer pedido · ${formatCOP(quote?.total ?? 0)}`}
      </button>
    </div>
  );
}
