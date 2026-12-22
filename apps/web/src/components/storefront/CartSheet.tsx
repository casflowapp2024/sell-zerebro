"use client";

import { useRouter } from "next/navigation";
import { BottomSheet } from "./BottomSheet";
import { CheckoutFlow } from "./CheckoutFlow";
import { useCartStore } from "@/store/cartStore";
import { useCartUiStore } from "@/store/cartUiStore";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

interface Props {
  slug: string;
  store: PublicStorefront;
  zones: DeliveryZone[];
}

/**
 * The cart as a bottom sheet: minimizing it (BottomSheet's close) never loses
 * progress, because CheckoutFlow and the sheet itself stay mounted underneath the
 * catalog the whole time — only their visibility and the page's scroll lock change.
 */
export function CartSheet({ slug, store, zones }: Props) {
  const router = useRouter();
  const { isOpen, close } = useCartUiStore();

  const allItems = useCartStore((s) => s.items);
  const items = allItems.filter((i) => i.storeSlug === slug);
  const cartCount = items.reduce((acc, i) => acc + i.quantity, 0);

  function handleSuccess(publicCode: string) {
    close();
    router.push(`/store/${slug}/pedido/${publicCode}`);
  }

  return (
    <BottomSheet open={isOpen} onClose={close} title="Tu pedido">
      <div className="px-4 pb-6 pt-1">
        <h2 className="mb-4 text-lg font-bold">Tu pedido{cartCount > 0 ? ` (${cartCount})` : ""}</h2>

        {items.length === 0 ? (
          <div
            className="space-y-3 rounded-2xl p-8 text-center"
            style={{ backgroundColor: "var(--store-surface)" }}
          >
            <p className="text-sm opacity-80">Tu carrito está vacío.</p>
            <button
              type="button"
              onClick={close}
              className="inline-block cursor-pointer rounded-full px-5 py-2.5 text-sm font-semibold text-white"
              style={{ backgroundColor: "var(--store-accent)" }}
            >
              Explorar catálogo
            </button>
          </div>
        ) : (
          <CheckoutFlow slug={slug} store={store} zones={zones} variant="sheet" onSuccess={handleSuccess} />
        )}
      </div>
    </BottomSheet>
  );
}
