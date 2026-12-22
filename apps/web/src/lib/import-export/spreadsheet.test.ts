import { describe, expect, it } from "vitest";
import type { DeliveryZone, Product, ProductCategory } from "@/types/zerebro";
import {
  parseCategoryRows,
  parseCsvMatrix,
  parseProductRows,
  parseZoneRows,
} from "./spreadsheet";

describe("parseCsvMatrix", () => {
  it("parses a simple comma-delimited file", () => {
    const rows = parseCsvMatrix("nombre,precio\nPan,4000\nTorta,20000");
    expect(rows).toEqual([
      ["nombre", "precio"],
      ["Pan", "4000"],
      ["Torta", "20000"],
    ]);
  });

  it("detects a semicolon-delimited file (common from Excel in Spanish locales)", () => {
    const rows = parseCsvMatrix("nombre;precio\nPan;4000");
    expect(rows).toEqual([
      ["nombre", "precio"],
      ["Pan", "4000"],
    ]);
  });

  it("keeps a comma inside a quoted cell from being treated as a delimiter", () => {
    const rows = parseCsvMatrix('nombre,alias\nBocagrande,"Boca, Laguito"');
    expect(rows).toEqual([
      ["nombre", "alias"],
      ["Bocagrande", "Boca, Laguito"],
    ]);
  });

  it("keeps a newline inside a quoted cell from breaking the row", () => {
    const rows = parseCsvMatrix('nombre,descripcion\nPan,"Horneado\ncada mañana"');
    expect(rows).toEqual([
      ["nombre", "descripcion"],
      ["Pan", "Horneado\ncada mañana"],
    ]);
  });

  it("unescapes a doubled quote inside a quoted cell", () => {
    const rows = parseCsvMatrix('nombre\n"Pan ""Especial"""');
    expect(rows).toEqual([["nombre"], ['Pan "Especial"']]);
  });

  it("strips a UTF-8 BOM from the start of the file", () => {
    const rows = parseCsvMatrix("﻿nombre,precio\nPan,4000");
    expect(rows[0]).toEqual(["nombre", "precio"]);
  });

  it("skips blank lines", () => {
    const rows = parseCsvMatrix("nombre,precio\n\nPan,4000\n\n");
    expect(rows).toEqual([
      ["nombre", "precio"],
      ["Pan", "4000"],
    ]);
  });
});

describe("parseCategoryRows", () => {
  const existing: ProductCategory[] = [
    { id: 1, name: "Panes", position: 0, is_active: true },
  ];

  it("matches an existing category case- and accent-insensitively for an update", () => {
    const matrix = [
      ["nombre", "activo"],
      ["panes", "si"],
    ];
    const result = parseCategoryRows(matrix, existing);
    expect(result.errors).toEqual([]);
    expect(result.updateCount).toBe(1);
    expect(result.createCount).toBe(0);
    expect(result.items[0].category.id).toBe(1);
  });

  it("treats an unseen name as a new category to create", () => {
    const matrix = [
      ["nombre", "activo"],
      ["Bebidas", "si"],
    ];
    const result = parseCategoryRows(matrix, existing);
    expect(result.createCount).toBe(1);
    expect(result.items[0].category.id).toBeUndefined();
  });

  it("recognizes accented and aliased headers (e.g. 'name' instead of 'nombre')", () => {
    const matrix = [
      ["Name", "Activo"],
      ["Bebidas", "si"],
    ];
    const result = parseCategoryRows(matrix, []);
    expect(result.errors).toEqual([]);
    expect(result.items[0].category.name).toBe("Bebidas");
  });

  it("rejects an invalid boolean value for 'activo' with a row-specific error", () => {
    const matrix = [
      ["nombre", "activo"],
      ["Bebidas", "tal vez"],
    ];
    const result = parseCategoryRows(matrix, []);
    expect(result.items).toHaveLength(0);
    expect(result.errors[0]).toContain("Fila 2");
  });

  it("rejects a duplicate category name within the same file", () => {
    const matrix = [
      ["nombre"],
      ["Bebidas"],
      ["bebidas"],
    ];
    const result = parseCategoryRows(matrix, []);
    expect(result.items).toHaveLength(1);
    expect(result.errors[0]).toContain("duplicada");
  });

  it("reports missing required columns instead of crashing on an empty file", () => {
    const result = parseCategoryRows([], []);
    expect(result.errors[0]).toContain("vacío");
  });
});

describe("parseZoneRows", () => {
  it("parses the optional numeric columns and splits aliases on comma", () => {
    const matrix = [
      ["nombre", "costo", "alias", "pedido_minimo", "envio_gratis_desde", "minutos_estimados"],
      ["Bocagrande", "6.000", "Boca, Laguito", "25000", "80000", "35"],
    ];
    const result = parseZoneRows(matrix, []);
    expect(result.errors).toEqual([]);
    const zone = result.items[0].zone;
    expect(zone.cost).toBe(6000);
    expect(zone.aliases).toEqual(["Boca", "Laguito"]);
    expect(zone.min_order_amount).toBe(25000);
    expect(zone.free_shipping_threshold).toBe(80000);
    expect(zone.estimated_minutes).toBe(35);
  });

  it("requires 'costo' and reports a clear error when it is missing", () => {
    const matrix = [["nombre", "costo"], ["Bocagrande", ""]];
    const result = parseZoneRows(matrix, []);
    expect(result.items).toHaveLength(0);
    expect(result.errors[0]).toContain("costo");
  });

  it("rejects a negative delivery cost", () => {
    const matrix = [["nombre", "costo"], ["Bocagrande", "-100"]];
    const result = parseZoneRows(matrix, []);
    expect(result.items).toHaveLength(0);
    expect(result.errors[0]).toContain("costo");
  });

  it("matches an existing zone by name for an update and keeps its position", () => {
    const existing: DeliveryZone[] = [
      { id: 5, name: "Bocagrande", cost: 5000, is_active: true, position: 2, aliases: [] },
    ];
    const matrix = [["nombre", "costo"], ["Bocagrande", "7000"]];
    const result = parseZoneRows(matrix, existing);
    expect(result.updateCount).toBe(1);
    expect(result.items[0].zone.id).toBe(5);
    expect(result.items[0].zone.position).toBe(2);
  });
});

describe("parseProductRows", () => {
  it("groups repeated rows with the same product name into one product with multiple variants", () => {
    const matrix = [
      ["nombre", "categoria", "variante", "precio"],
      ["Pizza Margarita", "Pizzas", "Personal", "22000"],
      ["Pizza Margarita", "Pizzas", "Grande", "38000"],
    ];
    const result = parseProductRows(matrix, [], []);
    expect(result.errors).toEqual([]);
    expect(result.items).toHaveLength(1);
    expect(result.items[0].product.variants).toHaveLength(2);
    expect(result.items[0].product.variants.map((v) => v.label)).toEqual(["Personal", "Grande"]);
  });

  it("defaults the variant label to 'Estándar' when left blank", () => {
    const matrix = [
      ["nombre", "precio"],
      ["Guía PDF", "15000"],
    ];
    const result = parseProductRows(matrix, [], []);
    expect(result.items[0].product.variants[0].label).toBe("Estándar");
  });

  it("flags a category name that doesn't exist yet as a newCategory, deduplicated", () => {
    const matrix = [
      ["nombre", "categoria", "precio"],
      ["Pizza", "Pizzas Nuevas", "20000"],
      ["Calzone", "pizzas nuevas", "18000"],
    ];
    const result = parseProductRows(matrix, [], []);
    expect(result.newCategories).toEqual(["Pizzas Nuevas"]);
  });

  it("does not flag a category that already exists", () => {
    const existingCategories: ProductCategory[] = [
      { id: 1, name: "Pizzas", position: 0, is_active: true },
    ];
    const matrix = [
      ["nombre", "categoria", "precio"],
      ["Pizza", "Pizzas", "20000"],
    ];
    const result = parseProductRows(matrix, [], existingCategories);
    expect(result.newCategories).toEqual([]);
  });

  it("requires a non-negative price and reports which row failed", () => {
    const matrix = [
      ["nombre", "precio"],
      ["Pan", "no es un numero"],
    ];
    const result = parseProductRows(matrix, [], []);
    expect(result.items).toHaveLength(0);
    expect(result.errors[0]).toContain("Fila 2");
    expect(result.errors[0]).toContain("precio");
  });

  it("rejects an invalid product type while accepting 'fisico' and 'digital'", () => {
    const matrix = [
      ["nombre", "tipo", "precio"],
      ["Producto", "inventado", "1000"],
    ];
    const result = parseProductRows(matrix, [], []);
    expect(result.items).toHaveLength(0);
    expect(result.errors[0]).toContain("tipo");
  });

  it("matches an existing product by name (update) and preserves its id and slug", () => {
    const existingProducts: Product[] = [
      {
        id: 7,
        slug: "pizza-margarita",
        name: "Pizza Margarita",
        product_type: "physical",
        digital_asset: { auto_deliver_on_paid: true },
        is_active: true,
        is_featured: false,
        is_splittable: false,
        tags: [],
        promotion: { enabled: false },
        position: 0,
        variants: [],
        modifier_groups: [],
      },
    ];
    const matrix = [
      ["nombre", "precio"],
      ["pizza margarita", "22000"],
    ];
    const result = parseProductRows(matrix, existingProducts, []);
    expect(result.updateCount).toBe(1);
    expect(result.items[0].product.id).toBe(7);
    expect(result.items[0].product.slug).toBe("pizza-margarita");
  });

  it("parses thousands-separated prices written with a dot, like Colombian pesos", () => {
    const matrix = [
      ["nombre", "precio"],
      ["Torta", "20.000"],
    ];
    const result = parseProductRows(matrix, [], []);
    expect(result.items[0].product.variants[0].price).toBe(20000);
  });
});
