import { beforeEach, describe, expect, it } from "vitest";
import { useCartStore } from "./cartStore";

function resetStore() {
  useCartStore.setState({ items: [] });
  window.localStorage.clear();
}

describe("cartStore", () => {
  beforeEach(resetStore);

  it("adds a new item with a key derived from store, product, variant and modifiers", () => {
    useCartStore.getState().addItem({
      storeSlug: "la-hornilleria",
      productId: 10,
      variantId: 100,
      productName: "Pan de Arequipe",
      variantLabel: "Unidad",
      unitPrice: 4000,
      quantity: 1,
      modifiers: [],
    });

    const items = useCartStore.getState().items;
    expect(items).toHaveLength(1);
    expect(items[0].key).toBe("la-hornilleria:10:100:");
    expect(items[0].quantity).toBe(1);
  });

  it("merges quantities when the same product, variant and modifiers are added again", () => {
    const item = {
      storeSlug: "la-hornilleria",
      productId: 10,
      variantId: 100,
      productName: "Pan de Arequipe",
      variantLabel: "Unidad",
      unitPrice: 4000,
      quantity: 1,
      modifiers: [],
    };
    useCartStore.getState().addItem(item);
    useCartStore.getState().addItem(item);

    const items = useCartStore.getState().items;
    expect(items).toHaveLength(1);
    expect(items[0].quantity).toBe(2);
  });

  it("treats the same modifiers added in a different order as the same cart line", () => {
    const base = {
      storeSlug: "pizzeria",
      productId: 20,
      variantId: 200,
      productName: "Pizza",
      variantLabel: "Mediana",
      unitPrice: 25000,
      quantity: 1,
    };

    useCartStore.getState().addItem({
      ...base,
      modifiers: [
        { name: "Queso extra", price_delta: 3000 },
        { name: "Champiñones", price_delta: 2500 },
      ],
    });
    useCartStore.getState().addItem({
      ...base,
      modifiers: [
        { name: "Champiñones", price_delta: 2500 },
        { name: "Queso extra", price_delta: 3000 },
      ],
    });

    const items = useCartStore.getState().items;
    expect(items).toHaveLength(1);
    expect(items[0].quantity).toBe(2);
  });

  it("treats different modifiers as a different cart line, even for the same product and variant", () => {
    const base = {
      storeSlug: "pizzeria",
      productId: 20,
      variantId: 200,
      productName: "Pizza",
      variantLabel: "Mediana",
      unitPrice: 25000,
      quantity: 1,
    };

    useCartStore.getState().addItem({ ...base, modifiers: [] });
    useCartStore.getState().addItem({
      ...base,
      modifiers: [{ name: "Queso extra", price_delta: 3000 }],
    });

    expect(useCartStore.getState().items).toHaveLength(2);
  });

  it("removes a line entirely once its quantity drops to zero", () => {
    useCartStore.getState().addItem({
      storeSlug: "la-hornilleria",
      productId: 10,
      variantId: 100,
      productName: "Pan de Arequipe",
      variantLabel: "Unidad",
      unitPrice: 4000,
      quantity: 1,
      modifiers: [],
    });
    const key = useCartStore.getState().items[0].key;

    useCartStore.getState().updateQty(key, -1);

    expect(useCartStore.getState().items).toHaveLength(0);
  });

  it("clears only the items belonging to the given store slug", () => {
    useCartStore.getState().addItem({
      storeSlug: "store-a",
      productId: 1,
      variantId: 1,
      productName: "A",
      variantLabel: "A",
      unitPrice: 1000,
      quantity: 1,
      modifiers: [],
    });
    useCartStore.getState().addItem({
      storeSlug: "store-b",
      productId: 2,
      variantId: 2,
      productName: "B",
      variantLabel: "B",
      unitPrice: 2000,
      quantity: 1,
      modifiers: [],
    });

    useCartStore.getState().clearStore("store-a");

    const items = useCartStore.getState().items;
    expect(items).toHaveLength(1);
    expect(items[0].storeSlug).toBe("store-b");
  });
});
