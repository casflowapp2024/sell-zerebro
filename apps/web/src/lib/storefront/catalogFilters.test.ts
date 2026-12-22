import { describe, expect, it } from "vitest";
import type { Product, ProductVariant } from "@/types/zerebro";
import { cheapestVariant, filterProducts, isProductOutOfStock, isVariantOutOfStock } from "./catalogFilters";

function variant(overrides: Partial<ProductVariant> = {}): ProductVariant {
  return {
    label: "Estándar",
    price: 10000,
    is_active: true,
    quantity: 0,
    low_stock_threshold: 0,
    track_inventory: false,
    ...overrides,
  };
}

function product(overrides: Partial<Product> = {}): Product {
  return {
    name: "Producto",
    description: "",
    product_type: "physical",
    digital_asset: { auto_deliver_on_paid: false },
    is_active: true,
    is_featured: false,
    is_splittable: false,
    tags: [],
    promotion: { enabled: false },
    position: 0,
    variants: [variant()],
    modifier_groups: [],
    ...overrides,
  };
}

describe("isVariantOutOfStock", () => {
  it("is in stock when inventory isn't tracked", () => {
    expect(isVariantOutOfStock(variant({ track_inventory: false }))).toBe(false);
  });

  it("is out of stock when tracked quantity minus reserved is zero or less", () => {
    expect(isVariantOutOfStock(variant({ track_inventory: true, quantity: 2, reserved: 2 }))).toBe(true);
    expect(isVariantOutOfStock(variant({ track_inventory: true, quantity: 3, reserved: 1 }))).toBe(false);
  });

  it("is out of stock when inactive, regardless of quantity", () => {
    expect(isVariantOutOfStock(variant({ is_active: false, track_inventory: false }))).toBe(true);
  });

  it("is out of stock when the variant is missing", () => {
    expect(isVariantOutOfStock(undefined)).toBe(true);
  });
});

describe("isProductOutOfStock", () => {
  it("is NOT out of stock when at least one variant still has stock", () => {
    const p = product({
      variants: [
        variant({ label: "Personal", track_inventory: true, quantity: 0 }),
        variant({ label: "Familiar", track_inventory: true, quantity: 5 }),
      ],
    });
    expect(isProductOutOfStock(p)).toBe(false);
  });

  it("is out of stock only when every variant is out of stock", () => {
    const p = product({
      variants: [
        variant({ label: "Personal", track_inventory: true, quantity: 0 }),
        variant({ label: "Familiar", track_inventory: true, quantity: 0 }),
      ],
    });
    expect(isProductOutOfStock(p)).toBe(true);
  });
});

describe("cheapestVariant", () => {
  it("picks the lowest price among variants", () => {
    const p = product({
      variants: [variant({ label: "Familiar", price: 30000 }), variant({ label: "Personal", price: 12000 })],
    });
    expect(cheapestVariant(p)?.label).toBe("Personal");
  });

  it("uses the promo-adjusted price when one applies", () => {
    const p = product({
      variants: [
        variant({ label: "Personal", price: 12000 }),
        variant({ label: "Familiar", price: 30000, effective_price: 9000 }),
      ],
    });
    expect(cheapestVariant(p)?.label).toBe("Familiar");
  });
});

describe("filterProducts", () => {
  const products = [
    product({ name: "Pizza Margarita", category_id: 1, tags: ["vegetariana"] }),
    product({
      name: "Pizza Pepperoni",
      category_id: 1,
      variants: [variant({ label: "Familiar" }), variant({ label: "Personal" })],
    }),
    product({ name: "Gaseosa", category_id: 2, tags: ["sin gluten"] }),
  ];

  it("combines search and category instead of search overriding category", () => {
    // Regression test for the bug where a search term short-circuited past the
    // category filter entirely.
    const result = filterProducts(products, "pizza", 2);
    expect(result).toHaveLength(0);
  });

  it("matches products by category alone when there's no search text", () => {
    const result = filterProducts(products, "", 1);
    expect(result.map((p) => p.name)).toEqual(["Pizza Margarita", "Pizza Pepperoni"]);
  });

  it("matches a product by its tags", () => {
    const result = filterProducts(products, "sin gluten", "all");
    expect(result.map((p) => p.name)).toEqual(["Gaseosa"]);
  });

  it("matches a product by one of its variant labels", () => {
    const result = filterProducts(products, "familiar", "all");
    expect(result.map((p) => p.name)).toEqual(["Pizza Pepperoni"]);
  });

  it("returns everything when there's no filter active", () => {
    expect(filterProducts(products, "", "all")).toHaveLength(3);
  });
});
