"use client";

import { Minus, Plus, Trash2 } from "lucide-react";
import { useCartStore } from "@/store/cartStore";

interface Props {
  slug: string;
}

function formatCOP(val: number): string {
  return `$ ${Math.round(val).toLocaleString("es-CO")}`;
}

/**
 * The itemized cart list with quantity steppers. Used both by the standalone
 * /checkout page and by CartSheet's "items" view, so there is exactly one definition
 * of how a cart line renders and behaves.
 */
export function CartItemList({ slug }: Props) {
  const allItems = useCartStore((s) => s.items);
  const updateQty = useCartStore((s) => s.updateQty);
  const items = allItems.filter((i) => i.storeSlug === slug);

  return (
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
            <button type="button" onClick={() => updateQty(item.key, -1)} className="p-0.5 cursor-pointer">
              {item.quantity === 1 ? (
                <Trash2 className="h-3.5 w-3.5 text-red-600" />
              ) : (
                <Minus className="h-3.5 w-3.5" />
              )}
            </button>
            <span className="text-xs font-bold w-4 text-center">{item.quantity}</span>
            <button type="button" onClick={() => updateQty(item.key, 1)} className="p-0.5 cursor-pointer">
              <Plus className="h-3.5 w-3.5" />
            </button>
          </div>
        </div>
      ))}
    </section>
  );
}
