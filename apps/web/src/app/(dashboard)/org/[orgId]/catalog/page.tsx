"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { MapPin, Package, Plus, Sparkles, Tag, Trash2, X } from "lucide-react";
import { catalogApi, deliveryApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import type { DeliveryZone, Product, ProductCategory } from "@/types/zerebro";

type ViewMode = "products" | "categories" | "zones";

function emptyProduct(): Product {
  return {
    name: "",
    description: "",
    category_id: null,
    product_type: "physical",
    digital_asset: { auto_deliver_on_paid: true, download_url: "", delivery_instructions: "" },
    is_active: true,
    is_featured: false,
    is_splittable: false,
    tags: [],
    promotion: { enabled: false, discount_type: "percentage", discount_value: 10, schedule_type: "permanent" },
    position: 0,
    variants: [
      {
        label: "Estándar",
        price: 0,
        is_active: true,
        quantity: 0,
        low_stock_threshold: 5,
        track_inventory: false,
      },
    ],
    modifier_groups: [],
  };
}

export default function CatalogAdminPage() {
  const params = useParams<{ orgId: string }>();
  const [view, setView] = useState<ViewMode>("products");
  const [categories, setCategories] = useState<ProductCategory[]>([]);
  const [products, setProducts] = useState<Product[]>([]);
  const [zones, setZones] = useState<DeliveryZone[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  // Quick category form
  const [newCategoryName, setNewCategoryName] = useState("");

  // Product modal state
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [savingProduct, setSavingProduct] = useState(false);

  // Quick zone form
  const [zoneName, setZoneName] = useState("");
  const [zoneCost, setZoneCost] = useState("6000");
  const [zoneAliases, setZoneAliases] = useState("");

  useEffect(() => {
    let active = true;
    Promise.all([
      catalogApi.listCategories(params.orgId),
      catalogApi.listProducts(params.orgId),
      deliveryApi.listZones(params.orgId),
    ])
      .then(([cats, prods, zns]) => {
        if (!active) return;
        setCategories(cats);
        setProducts(prods);
        setZones(zns);
        setLoading(false);
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof ApiError ? err.message : "Error cargando el catálogo.");
        setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [params.orgId]);

  async function handleCreateCategory(e: React.FormEvent) {
    e.preventDefault();
    if (!newCategoryName.trim()) return;
    try {
      const created = await catalogApi.createCategory(params.orgId, {
        name: newCategoryName.trim(),
        position: categories.length,
        is_active: true,
      });
      setCategories((prev) => [...prev, created]);
      setNewCategoryName("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo crear la categoría.");
    }
  }

  async function handleSaveProduct(e: React.FormEvent) {
    e.preventDefault();
    if (!editingProduct) return;
    setSavingProduct(true);
    setError(null);
    try {
      if (editingProduct.id) {
        const updated = await catalogApi.updateProduct(params.orgId, editingProduct.id, editingProduct);
        setProducts((prev) => prev.map((p) => (p.id === updated.id ? updated : p)));
      } else {
        const created = await catalogApi.createProduct(params.orgId, editingProduct);
        setProducts((prev) => [...prev, created]);
      }
      setEditingProduct(null);
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo guardar el producto.");
    } finally {
      setSavingProduct(false);
    }
  }

  async function handleCreateZone(e: React.FormEvent) {
    e.preventDefault();
    if (!zoneName.trim()) return;
    try {
      const created = await deliveryApi.createZone(params.orgId, {
        name: zoneName.trim(),
        cost: Number(zoneCost) || 0,
        is_active: true,
        position: zones.length,
        aliases: zoneAliases
          .split(",")
          .map((a) => a.trim())
          .filter(Boolean),
      });
      setZones((prev) => [...prev, created]);
      setZoneName("");
      setZoneCost("6000");
      setZoneAliases("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo crear la zona.");
    }
  }

  return (
    <div className="max-w-6xl mx-auto">
      <div className="flex flex-wrap items-center justify-between gap-4 mb-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Catálogo y Zonas de Domicilio</h1>
          <p className="text-sm text-[var(--muted-foreground)]">
            Administra tus productos, variantes, adiciones, entregas digitales y tarifas por barrio.
          </p>
        </div>

        {view === "products" && (
          <button
            type="button"
            onClick={() => setEditingProduct(emptyProduct())}
            className="inline-flex items-center gap-2 rounded-xl bg-[var(--primary)] px-4 py-2.5 text-sm font-medium text-white hover:opacity-90 cursor-pointer"
          >
            <Plus className="h-4 w-4" /> Nuevo producto
          </button>
        )}
      </div>

      {/* Inline sub-view navigation bar */}
      <div className="flex items-center gap-5 border-b border-[var(--border)] pb-3 mb-6">
        {(
          [
            ["products", `Productos (${products.length})`, Package],
            ["categories", `Categorías (${categories.length})`, Tag],
            ["zones", `Zonas de domicilio (${zones.length})`, MapPin],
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

      {error && (
        <div className="mb-4 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      {loading ? (
        <p className="text-sm text-[var(--muted-foreground)]">Cargando...</p>
      ) : view === "products" ? (
        <div className="rounded-2xl border border-[var(--border)] bg-white overflow-hidden">
          {products.length === 0 ? (
            <div className="p-10 text-center text-sm text-[var(--muted-foreground)]">
              Aún no tienes productos. Haz clic en <strong>Nuevo producto</strong> para crear el primero.
            </div>
          ) : (
            <table className="w-full text-left text-sm">
              <thead className="border-b border-[var(--border)] bg-[var(--muted)]/50 text-xs uppercase text-[var(--muted-foreground)]">
                <tr>
                  <th className="px-4 py-3">Producto</th>
                  <th className="px-4 py-3">Categoría</th>
                  <th className="px-4 py-3">Tipo</th>
                  <th className="px-4 py-3">Precio base</th>
                  <th className="px-4 py-3">Variantes / Adiciones</th>
                  <th className="px-4 py-3 text-right">Acciones</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border)]">
                {products.map((p) => (
                  <tr key={p.id} className="hover:bg-[var(--muted)]/30">
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-2">
                        <span className="font-medium">{p.name}</span>
                        {p.is_featured && (
                          <span className="inline-flex items-center gap-0.5 rounded-full bg-amber-100 px-2 py-0.5 text-[10px] font-medium text-amber-800">
                            <Sparkles className="h-2.5 w-2.5" /> Favorito
                          </span>
                        )}
                        {p.is_splittable && (
                          <span className="rounded-full bg-emerald-100 px-2 py-0.5 text-[10px] font-medium text-emerald-800">
                            Mitad y mitad
                          </span>
                        )}
                      </div>
                      <p className="text-xs text-[var(--muted-foreground)] font-mono">/{p.slug}</p>
                    </td>
                    <td className="px-4 py-3 text-xs">{p.category_name || "Sin categoría"}</td>
                    <td className="px-4 py-3 text-xs">
                      {p.product_type === "digital" ? "Digital" : "Físico"}
                    </td>
                    <td className="px-4 py-3 font-medium">
                      $ {(p.variants[0]?.price ?? 0).toLocaleString("es-CO")}
                    </td>
                    <td className="px-4 py-3 text-xs text-[var(--muted-foreground)]">
                      {p.variants.length} var · {p.modifier_groups.length} grupos adic.
                    </td>
                    <td className="px-4 py-3 text-right space-x-2">
                      <button
                        type="button"
                        onClick={() => setEditingProduct(structuredClone(p))}
                        className="text-xs font-medium text-[var(--primary)] hover:underline cursor-pointer"
                      >
                        Editar
                      </button>
                      <button
                        type="button"
                        onClick={async () => {
                          if (!p.id) return;
                          await catalogApi.deleteProduct(params.orgId, p.id);
                          setProducts((prev) => prev.filter((item) => item.id !== p.id));
                        }}
                        className="text-xs text-red-600 hover:underline cursor-pointer"
                      >
                        Eliminar
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      ) : view === "categories" ? (
        <div className="space-y-4 max-w-xl">
          <form onSubmit={handleCreateCategory} className="flex gap-2">
            <input
              value={newCategoryName}
              onChange={(e) => setNewCategoryName(e.target.value)}
              placeholder="Ej: Panes artesanales, Pizzas, Cursos digitales..."
              className="flex-1 rounded-xl border border-[var(--border)] bg-white px-3.5 py-2 text-sm"
            />
            <button
              type="submit"
              className="rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white cursor-pointer"
            >
              Agregar
            </button>
          </form>

          <div className="rounded-2xl border border-[var(--border)] bg-white divide-y divide-[var(--border)]">
            {categories.map((c) => (
              <div key={c.id} className="flex items-center justify-between px-4 py-3 text-sm">
                <span className="font-medium">{c.name}</span>
                <button
                  type="button"
                  onClick={async () => {
                    if (!c.id) return;
                    await catalogApi.deleteCategory(params.orgId, c.id);
                    setCategories((prev) => prev.filter((item) => item.id !== c.id));
                  }}
                  className="text-red-500 hover:bg-red-50 p-1.5 rounded-lg cursor-pointer"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            ))}
            {categories.length === 0 && (
              <p className="p-6 text-center text-sm text-[var(--muted-foreground)]">
                Sin categorías creadas todavía.
              </p>
            )}
          </div>
        </div>
      ) : (
        <div className="space-y-6">
          <form
            onSubmit={handleCreateZone}
            className="grid gap-3 sm:grid-cols-4 rounded-2xl border border-[var(--border)] bg-white p-4"
          >
            <input
              required
              placeholder="Barrio / Zona (ej: Bocagrande)"
              value={zoneName}
              onChange={(e) => setZoneName(e.target.value)}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <input
              type="number"
              min={0}
              required
              placeholder="Costo domicilio"
              value={zoneCost}
              onChange={(e) => setZoneCost(e.target.value)}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <input
              placeholder="Alias separados por coma (ej: Boca, Laguito)"
              value={zoneAliases}
              onChange={(e) => setZoneAliases(e.target.value)}
              className="rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
            />
            <button
              type="submit"
              className="rounded-xl bg-[var(--primary)] px-4 py-2 text-sm font-medium text-white cursor-pointer"
            >
              Agregar zona
            </button>
          </form>

          <div className="rounded-2xl border border-[var(--border)] bg-white divide-y divide-[var(--border)]">
            {zones.map((z) => (
              <div key={z.id} className="flex items-center justify-between px-4 py-3 text-sm">
                <div>
                  <p className="font-medium">
                    {z.name} · <span className="text-[var(--primary)]">$ {z.cost.toLocaleString("es-CO")}</span>
                  </p>
                  {z.aliases.length > 0 && (
                    <p className="text-xs text-[var(--muted-foreground)]">
                      Alias: {z.aliases.join(", ")}
                    </p>
                  )}
                </div>
                <button
                  type="button"
                  onClick={async () => {
                    if (!z.id) return;
                    await deliveryApi.deleteZone(params.orgId, z.id);
                    setZones((prev) => prev.filter((item) => item.id !== z.id));
                  }}
                  className="text-red-500 hover:bg-red-50 p-1.5 rounded-lg cursor-pointer"
                >
                  <Trash2 className="h-4 w-4" />
                </button>
              </div>
            ))}
            {zones.length === 0 && (
              <p className="p-6 text-center text-sm text-[var(--muted-foreground)]">
                Aún no has configurado barrios de domicilio.
              </p>
            )}
          </div>
        </div>
      )}

      {/* Product Editor Modal */}
      {editingProduct && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <form
            onSubmit={handleSaveProduct}
            className="max-h-[90vh] w-full max-w-2xl overflow-y-auto rounded-2xl bg-white p-6 shadow-xl space-y-5"
          >
            <div className="flex items-center justify-between border-b border-[var(--border)] pb-3">
              <h2 className="text-lg font-semibold">
                {editingProduct.id ? "Editar producto" : "Nuevo producto"}
              </h2>
              <button
                type="button"
                onClick={() => setEditingProduct(null)}
                className="p-1 rounded-lg hover:bg-[var(--muted)] cursor-pointer"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <div>
                <label className="block text-xs font-medium mb-1">Nombre</label>
                <input
                  required
                  value={editingProduct.name}
                  onChange={(e) => setEditingProduct({ ...editingProduct, name: e.target.value })}
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-medium mb-1">Categoría</label>
                <select
                  value={editingProduct.category_id ?? ""}
                  onChange={(e) =>
                    setEditingProduct({
                      ...editingProduct,
                      category_id: e.target.value ? Number(e.target.value) : null,
                    })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm bg-white"
                >
                  <option value="">Sin categoría</option>
                  {categories.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name}
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div>
              <label className="block text-xs font-medium mb-1">Descripción</label>
              <textarea
                rows={2}
                value={editingProduct.description ?? ""}
                onChange={(e) =>
                  setEditingProduct({ ...editingProduct, description: e.target.value })
                }
                className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
              />
            </div>

            <div className="flex flex-wrap gap-4 text-xs">
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  checked={editingProduct.is_featured}
                  onChange={(e) =>
                    setEditingProduct({ ...editingProduct, is_featured: e.target.checked })
                  }
                />
                Destacado (Favoritos)
              </label>
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  checked={editingProduct.is_splittable}
                  onChange={(e) =>
                    setEditingProduct({ ...editingProduct, is_splittable: e.target.checked })
                  }
                />
                Permite mitad y mitad
              </label>
              <label className="flex items-center gap-1.5 cursor-pointer">
                <input
                  type="checkbox"
                  checked={editingProduct.product_type === "digital"}
                  onChange={(e) =>
                    setEditingProduct({
                      ...editingProduct,
                      product_type: e.target.checked ? "digital" : "physical",
                    })
                  }
                />
                Producto digital
              </label>
            </div>

            {editingProduct.product_type === "digital" && (
              <div className="rounded-xl bg-[var(--muted)]/50 p-3 space-y-2">
                <p className="text-xs font-semibold">Entrega digital</p>
                <input
                  placeholder="URL de descarga o acceso (ej: https://...)"
                  value={editingProduct.digital_asset.download_url ?? ""}
                  onChange={(e) =>
                    setEditingProduct({
                      ...editingProduct,
                      digital_asset: {
                        ...editingProduct.digital_asset,
                        download_url: e.target.value,
                      },
                    })
                  }
                  className="w-full rounded-lg border border-[var(--border)] bg-white px-3 py-1.5 text-xs"
                />
              </div>
            )}

            {/* Variants */}
            <div className="space-y-2">
              <div className="flex items-center justify-between">
                <span className="text-xs font-semibold uppercase tracking-wide">
                  Variantes y Precios
                </span>
                <button
                  type="button"
                  onClick={() =>
                    setEditingProduct({
                      ...editingProduct,
                      variants: [
                        ...editingProduct.variants,
                        {
                          label: "Grande",
                          price: 0,
                          is_active: true,
                          quantity: 0,
                          low_stock_threshold: 5,
                          track_inventory: false,
                        },
                      ],
                    })
                  }
                  className="text-xs text-[var(--primary)] font-medium hover:underline cursor-pointer"
                >
                  + Agregar variante
                </button>
              </div>

              {editingProduct.variants.map((v, idx) => (
                <div
                  key={idx}
                  className="grid grid-cols-12 gap-2 items-center rounded-xl border border-[var(--border)] p-2.5"
                >
                  <input
                    placeholder="Etiqueta (ej: Personal)"
                    value={v.label}
                    onChange={(e) => {
                      const next = [...editingProduct.variants];
                      next[idx] = { ...next[idx], label: e.target.value };
                      setEditingProduct({ ...editingProduct, variants: next });
                    }}
                    className="col-span-4 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                  />
                  <input
                    type="number"
                    min={0}
                    placeholder="Precio"
                    value={v.price}
                    onChange={(e) => {
                      const next = [...editingProduct.variants];
                      next[idx] = { ...next[idx], price: Number(e.target.value) || 0 };
                      setEditingProduct({ ...editingProduct, variants: next });
                    }}
                    className="col-span-3 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                  />
                  <label className="col-span-2 flex items-center gap-1 text-[11px]">
                    <input
                      type="checkbox"
                      checked={v.track_inventory}
                      onChange={(e) => {
                        const next = [...editingProduct.variants];
                        next[idx] = { ...next[idx], track_inventory: e.target.checked };
                        setEditingProduct({ ...editingProduct, variants: next });
                      }}
                    />
                    Stock
                  </label>
                  <input
                    type="number"
                    min={0}
                    disabled={!v.track_inventory}
                    value={v.quantity}
                    onChange={(e) => {
                      const next = [...editingProduct.variants];
                      next[idx] = { ...next[idx], quantity: Number(e.target.value) || 0 };
                      setEditingProduct({ ...editingProduct, variants: next });
                    }}
                    className="col-span-2 rounded-lg border border-[var(--border)] px-2 py-1.5 text-xs disabled:opacity-40"
                  />
                  {editingProduct.variants.length > 1 && (
                    <button
                      type="button"
                      onClick={() =>
                        setEditingProduct({
                          ...editingProduct,
                          variants: editingProduct.variants.filter((_, i) => i !== idx),
                        })
                      }
                      className="col-span-1 text-red-500 cursor-pointer"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  )}
                </div>
              ))}
            </div>

            <div className="flex justify-end gap-2 pt-3 border-t border-[var(--border)]">
              <button
                type="button"
                onClick={() => setEditingProduct(null)}
                className="rounded-xl border border-[var(--border)] px-4 py-2 text-sm cursor-pointer"
              >
                Cancelar
              </button>
              <button
                type="submit"
                disabled={savingProduct}
                className="rounded-xl bg-[var(--primary)] px-5 py-2 text-sm font-medium text-white disabled:opacity-50 cursor-pointer"
              >
                {savingProduct ? "Guardando..." : "Guardar producto"}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
