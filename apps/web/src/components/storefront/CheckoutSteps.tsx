"use client";

import { Check } from "lucide-react";
import type { CartSheetView } from "@/store/cartUiStore";

const STEPS: { id: CartSheetView; label: string }[] = [
  { id: "items", label: "Carrito" },
  { id: "info", label: "Información" },
  { id: "payment", label: "Pago" },
];

interface Props {
  current: CartSheetView;
  /** Only steps at or before the current one are reachable: the customer can always
   * go back to review or edit, but can't skip ahead past what's been validated. */
  onNavigate: (id: CartSheetView) => void;
}

export function CheckoutSteps({ current, onNavigate }: Props) {
  const currentIdx = STEPS.findIndex((s) => s.id === current);

  return (
    <div className="flex items-center mb-4" aria-label="Pasos de la compra">
      {STEPS.map((step, idx) => {
        const done = idx < currentIdx;
        const active = idx === currentIdx;
        const reachable = idx <= currentIdx;
        return (
          <div key={step.id} className="flex items-center flex-1 last:flex-none">
            <button
              type="button"
              disabled={!reachable}
              onClick={() => reachable && onNavigate(step.id)}
              aria-current={active ? "step" : undefined}
              className={`flex items-center gap-1.5 rounded-full px-3 py-1.5 text-xs font-semibold border transition whitespace-nowrap ${
                reachable ? "cursor-pointer" : "cursor-not-allowed opacity-50"
              }`}
              style={
                active
                  ? { backgroundColor: "var(--store-accent)", color: "#fff", borderColor: "var(--store-accent)" }
                  : done
                    ? { borderColor: "var(--store-accent)", color: "var(--store-accent)" }
                    : { borderColor: "rgba(0,0,0,0.15)" }
              }
            >
              {done ? <Check className="h-3 w-3" /> : <span>{idx + 1}</span>}
              {step.label}
            </button>
            {idx < STEPS.length - 1 && <div className="h-px flex-1 mx-2 bg-black/10" />}
          </div>
        );
      })}
    </div>
  );
}
