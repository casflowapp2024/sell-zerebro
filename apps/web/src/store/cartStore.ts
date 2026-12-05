import { create } from "zustand";
import { persist } from "zustand/middleware";

export interface CartModifier {
  modifier_id?: number;
  group_name?: string;
  name: string;
  price_delta: number;
}

export interface CartItem {
  key: string;
  storeSlug: string;
  productId: number;
  variantId: number;
  productName: string;
  variantLabel: string;
  unitPrice: number;
  quantity: number;
  modifiers: CartModifier[];
  notes?: string;
}

interface CartState {
  items: CartItem[];
  addItem: (item: Omit<CartItem, "key">) => void;
  updateQty: (key: string, delta: number) => void;
  removeItem: (key: string) => void;
  clearStore: (storeSlug: string) => void;
}

function buildKey(item: Omit<CartItem, "key">): string {
  const modKey = item.modifiers
    .map((m) => `${m.name}:${m.price_delta}`)
    .sort()
    .join("|");
  return `${item.storeSlug}:${item.productId}:${item.variantId}:${modKey}`;
}

export const useCartStore = create<CartState>()(
  persist(
    (set) => ({
      items: [],
      addItem: (item) =>
        set((state) => {
          const key = buildKey(item);
          const existing = state.items.find((i) => i.key === key);
          if (existing) {
            return {
              items: state.items.map((i) =>
                i.key === key ? { ...i, quantity: i.quantity + item.quantity } : i
              ),
            };
          }
          return { items: [...state.items, { ...item, key }] };
        }),
      updateQty: (key, delta) =>
        set((state) => ({
          items: state.items
            .map((i) => (i.key === key ? { ...i, quantity: i.quantity + delta } : i))
            .filter((i) => i.quantity > 0),
        })),
      removeItem: (key) =>
        set((state) => ({
          items: state.items.filter((i) => i.key !== key),
        })),
      clearStore: (storeSlug) =>
        set((state) => ({
          items: state.items.filter((i) => i.storeSlug !== storeSlug),
        })),
    }),
    { name: "zerebro-cart-v1" }
  )
);
