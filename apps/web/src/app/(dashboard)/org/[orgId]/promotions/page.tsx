"use client";

import { useParams } from "next/navigation";
import { useState } from "react";
import { Percent, Tag, Truck } from "lucide-react";
import { CouponsTab } from "@/components/promotions/CouponsTab";
import { ProductDiscountsTab } from "@/components/promotions/ProductDiscountsTab";
import { FreeShippingTab } from "@/components/promotions/FreeShippingTab";

type ViewMode = "coupons" | "discounts" | "free_shipping";

export default function PromotionsAdminPage() {
  const params = useParams<{ orgId: string }>();
  const [view, setView] = useState<ViewMode>("coupons");

  return (
    <div className="max-w-5xl mx-auto">
      <div className="mb-4">
        <h1 className="text-2xl font-semibold tracking-tight">Promociones</h1>
        <p className="text-sm text-[var(--muted-foreground)]">
          Cupones, descuentos por producto y envío gratis, todo en un solo lugar.
        </p>
      </div>

      <div className="flex items-center gap-5 border-b border-[var(--border)] pb-3 mb-6">
        {(
          [
            ["coupons", "Cupones", Tag],
            ["discounts", "Descuentos por producto", Percent],
            ["free_shipping", "Envío gratis", Truck],
          ] as const
        ).map(([id, label, Icon]) => {
          const active = view === id;
          return (
            <button
              key={id}
              type="button"
              onClick={() => setView(id)}
              className={`flex items-center gap-1.5 text-sm transition cursor-pointer ${
                active
                  ? "text-[var(--foreground)] font-medium"
                  : "text-[var(--muted-foreground)] hover:opacity-80"
              }`}
            >
              <Icon className={`h-4 w-4 ${active ? "text-[var(--primary)]" : "opacity-60"}`} />
              {label}
            </button>
          );
        })}
      </div>

      {view === "coupons" && <CouponsTab orgId={params.orgId} />}
      {view === "discounts" && <ProductDiscountsTab orgId={params.orgId} />}
      {view === "free_shipping" && <FreeShippingTab orgId={params.orgId} />}
    </div>
  );
}
