"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import {
  ChevronDown,
  ChevronUp,
  FileSpreadsheet,
  MapPin,
  Package,
  Plus,
  Sparkles,
  Tag,
  Trash2,
  X,
} from "lucide-react";
import { catalogApi, deliveryApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import { NumericInput } from "@/components/ui/NumericInput";
import { ImageUploadField } from "@/components/ui/ImageUploadField";
import { CatalogImportExportModal } from "@/components/catalog/CatalogImportExportModal";
import { ModifierGroupsEditor, validateModifierGroups } from "@/components/catalog/ModifierGroupsEditor";
import { WEEKDAY_LABELS_ES, WEEKDAY_ORDER } from "@/lib/storefront/hours";
import type { DeliveryZone, Product, ProductCategory } from "@/types/zerebro";

type ViewMode = "products" | "categories" | "zones";

const MAX_PROMO_PERCENTAGE = 100;
const MONTH_LABELS_ES = [
  "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
  "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
];

function formatCOPInline(v: number): string {
  return `$ ${Math.round(v).toLocaleString("es-CO")}`;
}

function emptyProduct(): Product {
  return {
    name: "",
    description: "",
    category_id: null,
    image_key: null,
    image_url: null,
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
  const [editingCategoryId, setEditingCategoryId] = useState<number | null>(null);
  const [editCategoryName, setEditCategoryName] = useState("");

  // Product modal state
  const [editingProduct, setEditingProduct] = useState<Product | null>(null);
  const [savingProduct, setSavingProduct] = useState(false);
  const [uploadingImage, setUploadingImage] = useState(false);
  const [modalError, setModalError] = useState<string | null>(null);
  const [showImportExportModal, setShowImportExportModal] = useState(false);

  // Quick zone form
  const [zoneName, setZoneName] = useState("");
  const [zoneCost, setZoneCost] = useState("6000");
  const [zoneAliases, setZoneAliases] = useState("");
  const [zoneFreeShipping, setZoneFreeShipping] = useState("");

  // Zone inline edit
  const [editingZoneId, setEditingZoneId] = useState<number | null>(null);
  const [zoneDraft, setZoneDraft] = useState({
    name: "",
    cost: "",
    aliases: "",
    minOrderAmount: "",
    freeShipping: "",
    estimatedMinutes: "",
  });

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

  function openProductModal(product: Product) {
    setModalError(null);
    setUploadingImage(false);
    setEditingProduct(product);
  }

  function closeProductModal() {
    setModalError(null);
    setUploadingImage(false);
    setEditingProduct(null);
  }

  async function handleProductImageUpload(file: File) {
    setUploadingImage(true);
    try {
      return await catalogApi.uploadProductImage(params.orgId, file);
    } finally {
      setUploadingImage(false);
    }
  }

  function handleProductImageUploaded(uploaded: { image_key: string; image_url: string }) {
    setEditingProduct((prev) =>
      prev ? { ...prev, image_key: uploaded.image_key, image_url: uploaded.image_url } : prev
    );
  }

  function handleProductImageRemove() {
    setEditingProduct((prev) => (prev ? { ...prev, image_key: null, image_url: null } : prev));
  }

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

  function startEditCategory(c: ProductCategory) {
    setEditingCategoryId(c.id ?? null);
    setEditCategoryName(c.name);
  }

  function cancelEditCategory() {
    setEditingCategoryId(null);
    setEditCategoryName("");
  }

  async function saveEditCategory(c: ProductCategory) {
    const name = editCategoryName.trim();
    if (!c.id || !name) return;
    try {
      const updated = await catalogApi.updateCategory(params.orgId, c.id, { ...c, name });
      setCategories((prev) => prev.map((item) => (item.id === c.id ? updated : item)));
      cancelEditCategory();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo actualizar la categoría.");
    }
  }

  async function toggleCategoryActive(c: ProductCategory) {
    if (!c.id) return;
    const nextActive = !c.is_active;
    setCategories((prev) =>
      prev.map((item) => (item.id === c.id ? { ...item, is_active: nextActive } : item))
    );
    try {
      await catalogApi.updateCategory(params.orgId, c.id, { ...c, is_active: nextActive });
    } catch (err) {
      setCategories((prev) =>
        prev.map((item) => (item.id === c.id ? { ...item, is_active: !nextActive } : item))
      );
      setError(err instanceof ApiError ? err.message : "No se pudo actualizar la categoría.");
    }
  }

  async function moveCategory(index: number, dir: -1 | 1) {
    const target = index + dir;
    const a = categories[index];
    const b = categories[target];
    if (!a?.id || !b?.id) return;

    const reordered = [...categories];
    [reordered[index], reordered[target]] = [reordered[target], reordered[index]];
    setCategories(reordered);
    try {
      const [updatedA, updatedB] = await Promise.all([
        catalogApi.updateCategory(params.orgId, a.id, { ...a, position: target }),
        catalogApi.updateCategory(params.orgId, b.id, { ...b, position: index }),
      ]);
      setCategories((prev) =>
        prev.map((item) => {
          if (item.id === updatedA.id) return updatedA;
          if (item.id === updatedB.id) return updatedB;
          return item;
        })
      );
    } catch (err) {
      setCategories(categories);
      setError(err instanceof ApiError ? err.message : "No se pudo reordenar la categoría.");
    }
  }

  async function handleToggleProductActive(product: Product) {
    if (!product.id) return;
    const nextActive = !product.is_active;
    // Optimistic update: the toggle should feel instant, since a merchant flips this
    // mid-rush when something runs out. Revert on failure instead of waiting on the
    // network round-trip first.
    setProducts((prev) =>
      prev.map((item) => (item.id === product.id ? { ...item, is_active: nextActive } : item))
    );
    try {
      const updated = await catalogApi.updateProduct(params.orgId, product.id, {
        ...product,
        is_active: nextActive,
      });
      setProducts((prev) => prev.map((item) => (item.id === updated.id ? updated : item)));
    } catch (err) {
      setProducts((prev) =>
        prev.map((item) => (item.id === product.id ? { ...item, is_active: !nextActive } : item))
      );
      setError(err instanceof ApiError ? err.message : "No se pudo actualizar la disponibilidad.");
    }
  }

  async function handleSaveProduct(e: React.FormEvent) {
    e.preventDefault();
    if (!editingProduct || uploadingImage) return;

    const modifierGroupsError = validateModifierGroups(editingProduct.modifier_groups);
    if (modifierGroupsError) {
      setModalError(modifierGroupsError);
      return;
    }

    setSavingProduct(true);
    setModalError(null);
    try {
      if (editingProduct.id) {
        const updated = await catalogApi.updateProduct(params.orgId, editingProduct.id, editingProduct);
        setProducts((prev) => prev.map((p) => (p.id === updated.id ? updated : p)));
      } else {
        const created = await catalogApi.createProduct(params.orgId, editingProduct);
        setProducts((prev) => [...prev, created]);
      }
      closeProductModal();
    } catch (err) {
      setModalError(err instanceof ApiError ? err.message : "No se pudo guardar el producto.");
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
        free_shipping_threshold: zoneFreeShipping.trim() ? Number(zoneFreeShipping) : null,
        aliases: zoneAliases
          .split(",")
          .map((a) => a.trim())
          .filter(Boolean),
      });
      setZones((prev) => [...prev, created]);
      setZoneName("");
      setZoneCost("6000");
      setZoneAliases("");
      setZoneFreeShipping("");
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo crear la zona.");
    }
  }

  function startEditZone(z: DeliveryZone) {
    setEditingZoneId(z.id ?? null);
    setZoneDraft({
      name: z.name,
      cost: String(z.cost),
      aliases: z.aliases.join(", "),
      minOrderAmount: z.min_order_amount != null ? String(z.min_order_amount) : "",
      freeShipping: z.free_shipping_threshold != null ? String(z.free_shipping_threshold) : "",
      estimatedMinutes: z.estimated_minutes != null ? String(z.estimated_minutes) : "",
    });
  }

  function cancelEditZone() {
    setEditingZoneId(null);
  }

  async function saveEditZone(z: DeliveryZone) {
    const name = zoneDraft.name.trim();
    if (!z.id || !name) return;
    try {
      const updated = await deliveryApi.updateZone(params.orgId, z.id, {
        ...z,
        name,
        cost: Number(zoneDraft.cost) || 0,
        aliases: zoneDraft.aliases
          .split(",")
          .map((a) => a.trim())
          .filter(Boolean),
        min_order_amount: zoneDraft.minOrderAmount.trim() ? Number(zoneDraft.minOrderAmount) : null,
        free_shipping_threshold: zoneDraft.freeShipping.trim() ? Number(zoneDraft.freeShipping) : null,
        estimated_minutes: zoneDraft.estimatedMinutes.trim() ? Number(zoneDraft.estimatedMinutes) : null,
      });
      setZones((prev) => prev.map((item) => (item.id === z.id ? updated : item)));
      cancelEditZone();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo actualizar la zona.");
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

        <div className="flex flex-wrap items-center gap-2.5">
          <button
            type="button"
            onClick={() => setShowImportExportModal(true)}
            className="inline-flex items-center gap-2 rounded-xl border border-[var(--border)] bg-white px-4 py-2.5 text-sm font-medium hover:bg-[var(--muted)]/50 cursor-pointer"
          >
            <FileSpreadsheet className="h-4 w-4 text-[var(--primary)]" /> Importar / Exportar
          </button>

          {view === "products" && (
            <button
              type="button"
              onClick={() => openProductModal(emptyProduct())}
              className="inline-flex items-center gap-2 rounded-xl bg-[var(--primary)] px-4 py-2.5 text-sm font-medium text-white hover:opacity-90 cursor-pointer"
            >
              <Plus className="h-4 w-4" /> Nuevo producto
            </button>
          )}
        </div>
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
                  <th className="px-4 py-3">Disponible</th>
                  <th className="px-4 py-3 text-right">Acciones</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-[var(--border)]">
                {products.map((p) => (
                  <tr
                    key={p.id}
                    className={`hover:bg-[var(--muted)]/30 ${p.is_active ? "" : "opacity-60"}`}
                  >
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-3">
                        {p.image_url ? (
                          // eslint-disable-next-line @next/next/no-img-element
                          <img
                            src={p.image_url}
                            alt={p.name}
                            className="h-10 w-10 shrink-0 rounded-lg border border-[var(--border)] object-cover"
                          />
                        ) : (
                          <div className="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-[var(--muted)] text-[var(--muted-foreground)]">
                            <Package className="h-4 w-4" />
                          </div>
                        )}
                        <div className="min-w-0">
                          <div className="flex items-center gap-2">
                            <span className="font-medium truncate">{p.name}</span>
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
                        </div>
                      </div>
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
                    <td className="px-4 py-3">
                      <button
                        type="button"
                        onClick={() => handleToggleProductActive(p)}
                        className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold cursor-pointer ${
                          p.is_active
                            ? "bg-emerald-100 text-emerald-800 hover:bg-emerald-200"
                            : "bg-red-100 text-red-700 hover:bg-red-200"
                        }`}
                      >
                        {p.is_active ? "Disponible" : "Agotado"}
                      </button>
                    </td>
                    <td className="px-4 py-3 text-right space-x-2">
                      <button
                        type="button"
                        onClick={() => openProductModal(structuredClone(p))}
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
            {categories.map((c, idx) => {
              const isEditing = editingCategoryId === c.id;
              return (
                <div key={c.id} className="flex items-center justify-between gap-2 px-4 py-3 text-sm">
                  <div className="flex items-center gap-1 shrink-0">
                    <button
                      type="button"
                      onClick={() => moveCategory(idx, -1)}
                      disabled={idx === 0}
                      aria-label="Mover arriba"
                      className="rounded-lg p-1 hover:bg-[var(--muted)] disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
                    >
                      <ChevronUp className="h-3.5 w-3.5" />
                    </button>
                    <button
                      type="button"
                      onClick={() => moveCategory(idx, 1)}
                      disabled={idx === categories.length - 1}
                      aria-label="Mover abajo"
                      className="rounded-lg p-1 hover:bg-[var(--muted)] disabled:opacity-30 disabled:cursor-not-allowed cursor-pointer"
                    >
                      <ChevronDown className="h-3.5 w-3.5" />
                    </button>
                  </div>

                  {isEditing ? (
                    <input
                      autoFocus
                      value={editCategoryName}
                      onChange={(e) => setEditCategoryName(e.target.value)}
                      onKeyDown={(e) => {
                        if (e.key === "Enter") void saveEditCategory(c);
                        if (e.key === "Escape") cancelEditCategory();
                      }}
                      className="flex-1 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                  ) : (
                    <span className={`flex-1 font-medium ${!c.is_active ? "opacity-50" : ""}`}>
                      {c.name}
                      {!c.is_active && (
                        <span className="ml-2 text-[11px] font-normal text-[var(--muted-foreground)]">
                          Inactiva
                        </span>
                      )}
                    </span>
                  )}

                  <label className="flex items-center gap-1.5 text-[11px] text-[var(--muted-foreground)] shrink-0 cursor-pointer">
                    <input
                      type="checkbox"
                      checked={c.is_active}
                      onChange={() => toggleCategoryActive(c)}
                    />
                    Activa
                  </label>

                  {isEditing ? (
                    <div className="flex items-center gap-1 shrink-0">
                      <button
                        type="button"
                        onClick={() => saveEditCategory(c)}
                        className="rounded-lg px-2 py-1 text-xs font-medium text-[var(--primary)] hover:bg-emerald-50 cursor-pointer"
                      >
                        Guardar
                      </button>
                      <button
                        type="button"
                        onClick={cancelEditCategory}
                        className="rounded-lg px-2 py-1 text-xs text-[var(--muted-foreground)] hover:bg-[var(--muted)] cursor-pointer"
                      >
                        Cancelar
                      </button>
                    </div>
                  ) : (
                    <div className="flex items-center gap-1 shrink-0">
                      <button
                        type="button"
                        onClick={() => startEditCategory(c)}
                        className="rounded-lg px-2 py-1 text-xs font-medium hover:bg-[var(--muted)] cursor-pointer"
                      >
                        Editar
                      </button>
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
                  )}
                </div>
              );
            })}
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
            className="grid gap-3 sm:grid-cols-5 rounded-2xl border border-[var(--border)] bg-white p-4"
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
              type="number"
              min={0}
              placeholder="Envío gratis desde (opcional)"
              value={zoneFreeShipping}
              onChange={(e) => setZoneFreeShipping(e.target.value)}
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
            {zones.map((z) => {
              const isEditing = editingZoneId === z.id;
              if (isEditing) {
                return (
                  <div key={z.id} className="grid gap-2 sm:grid-cols-3 p-4">
                    <input
                      autoFocus
                      placeholder="Barrio / Zona"
                      value={zoneDraft.name}
                      onChange={(e) => setZoneDraft({ ...zoneDraft, name: e.target.value })}
                      className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                    <input
                      type="number"
                      min={0}
                      placeholder="Costo domicilio"
                      value={zoneDraft.cost}
                      onChange={(e) => setZoneDraft({ ...zoneDraft, cost: e.target.value })}
                      className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                    <input
                      placeholder="Alias separados por coma"
                      value={zoneDraft.aliases}
                      onChange={(e) => setZoneDraft({ ...zoneDraft, aliases: e.target.value })}
                      className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                    <input
                      type="number"
                      min={0}
                      placeholder="Monto mínimo de pedido"
                      value={zoneDraft.minOrderAmount}
                      onChange={(e) => setZoneDraft({ ...zoneDraft, minOrderAmount: e.target.value })}
                      className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                    <input
                      type="number"
                      min={0}
                      placeholder="Envío gratis desde"
                      value={zoneDraft.freeShipping}
                      onChange={(e) => setZoneDraft({ ...zoneDraft, freeShipping: e.target.value })}
                      className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                    <input
                      type="number"
                      min={0}
                      placeholder="Minutos estimados"
                      value={zoneDraft.estimatedMinutes}
                      onChange={(e) =>
                        setZoneDraft({ ...zoneDraft, estimatedMinutes: e.target.value })
                      }
                      className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                    />
                    <div className="flex items-center gap-2 sm:col-span-3">
                      <button
                        type="button"
                        onClick={() => saveEditZone(z)}
                        className="rounded-lg bg-[var(--primary)] px-3 py-1.5 text-xs font-medium text-white cursor-pointer"
                      >
                        Guardar
                      </button>
                      <button
                        type="button"
                        onClick={cancelEditZone}
                        className="rounded-lg px-3 py-1.5 text-xs text-[var(--muted-foreground)] hover:bg-[var(--muted)] cursor-pointer"
                      >
                        Cancelar
                      </button>
                    </div>
                  </div>
                );
              }

              return (
                <div key={z.id} className="flex items-center justify-between px-4 py-3 text-sm">
                  <div>
                    <p className="font-medium">
                      {z.name} ·{" "}
                      <span className="text-[var(--primary)]">
                        $ {z.cost.toLocaleString("es-CO")}
                      </span>
                    </p>
                    {z.aliases.length > 0 && (
                      <p className="text-xs text-[var(--muted-foreground)]">
                        Alias: {z.aliases.join(", ")}
                      </p>
                    )}
                    <p className="text-xs text-[var(--muted-foreground)] flex flex-wrap gap-x-3">
                      {z.min_order_amount != null && (
                        <span>Pedido mínimo $ {z.min_order_amount.toLocaleString("es-CO")}</span>
                      )}
                      {z.estimated_minutes != null && <span>~{z.estimated_minutes} min</span>}
                    </p>
                    {z.free_shipping_threshold != null && (
                      <p className="text-xs text-emerald-700">
                        Envío gratis desde $ {z.free_shipping_threshold.toLocaleString("es-CO")}
                      </p>
                    )}
                  </div>
                  <div className="flex items-center gap-1 shrink-0">
                    <button
                      type="button"
                      onClick={() => startEditZone(z)}
                      className="rounded-lg px-2 py-1 text-xs font-medium hover:bg-[var(--muted)] cursor-pointer"
                    >
                      Editar
                    </button>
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
                </div>
              );
            })}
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
                onClick={closeProductModal}
                className="p-1 rounded-lg hover:bg-[var(--muted)] cursor-pointer"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            {modalError && (
              <div className="rounded-xl bg-red-50 px-3.5 py-2.5 text-xs text-red-700">
                {modalError}
              </div>
            )}

            <ImageUploadField
              label="Imagen del producto"
              helperText="JPG, PNG, WebP o GIF · Máx. 5 MB"
              previewUrl={editingProduct.image_url}
              onUpload={handleProductImageUpload}
              onUploaded={handleProductImageUploaded}
              onRemove={handleProductImageRemove}
            />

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
                  checked={editingProduct.is_active}
                  onChange={(e) =>
                    setEditingProduct({ ...editingProduct, is_active: e.target.checked })
                  }
                />
                Disponible para pedidos
              </label>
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

            {/* Promotion */}
            <div className="rounded-xl border border-[var(--border)] p-3 space-y-3">
              <label className="flex items-center gap-1.5 text-xs font-semibold cursor-pointer">
                <input
                  type="checkbox"
                  checked={editingProduct.promotion.enabled}
                  onChange={(e) =>
                    setEditingProduct({
                      ...editingProduct,
                      promotion: { ...editingProduct.promotion, enabled: e.target.checked },
                    })
                  }
                />
                Activar promoción
              </label>

              {editingProduct.promotion.enabled && (
                <div className="space-y-3 pl-1">
                  <div className="flex flex-wrap items-center gap-2">
                    {(["percentage", "fixed"] as const).map((type) => (
                      <button
                        key={type}
                        type="button"
                        onClick={() =>
                          setEditingProduct({
                            ...editingProduct,
                            promotion: { ...editingProduct.promotion, discount_type: type },
                          })
                        }
                        className={`rounded-full px-3 py-1 text-[11px] font-semibold border cursor-pointer ${
                          editingProduct.promotion.discount_type === type
                            ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                            : "border-[var(--border)]"
                        }`}
                      >
                        {type === "percentage" ? "Porcentaje" : "Monto fijo"}
                      </button>
                    ))}
                    <NumericInput
                      min={0}
                      max={
                        editingProduct.promotion.discount_type === "percentage"
                          ? MAX_PROMO_PERCENTAGE
                          : undefined
                      }
                      value={editingProduct.promotion.discount_value ?? 0}
                      onChange={(discount_value) =>
                        setEditingProduct({
                          ...editingProduct,
                          promotion: { ...editingProduct.promotion, discount_value },
                        })
                      }
                      className="w-24 rounded-lg border border-[var(--border)] px-2.5 py-1 text-xs"
                    />
                    <span className="text-[11px] opacity-60">
                      {editingProduct.promotion.discount_type === "percentage" ? "%" : "pesos"}
                    </span>
                  </div>

                  <div className="flex flex-wrap items-center gap-2">
                    <span className="text-[11px] font-medium opacity-70">Vigencia:</span>
                    {(["permanent", "scheduled"] as const).map((sched) => (
                      <button
                        key={sched}
                        type="button"
                        onClick={() =>
                          setEditingProduct({
                            ...editingProduct,
                            promotion: { ...editingProduct.promotion, schedule_type: sched },
                          })
                        }
                        className={`rounded-full px-3 py-1 text-[11px] font-semibold border cursor-pointer ${
                          editingProduct.promotion.schedule_type === sched
                            ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                            : "border-[var(--border)]"
                        }`}
                      >
                        {sched === "permanent" ? "Permanente" : "Programada"}
                      </button>
                    ))}
                  </div>

                  {editingProduct.promotion.schedule_type === "scheduled" && (
                    <div className="space-y-2">
                      <div>
                        <p className="text-[11px] font-medium opacity-70 mb-1">
                          Días de la semana (vacío = todos)
                        </p>
                        <div className="flex flex-wrap gap-1.5">
                          {WEEKDAY_ORDER.map((wd) => {
                            const days = editingProduct.promotion.days ?? [];
                            const active = days.includes(wd);
                            return (
                              <button
                                key={wd}
                                type="button"
                                onClick={() =>
                                  setEditingProduct({
                                    ...editingProduct,
                                    promotion: {
                                      ...editingProduct.promotion,
                                      days: active ? days.filter((d) => d !== wd) : [...days, wd],
                                    },
                                  })
                                }
                                className={`rounded-full px-2.5 py-1 text-[11px] font-medium border cursor-pointer ${
                                  active
                                    ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                                    : "border-[var(--border)]"
                                }`}
                              >
                                {WEEKDAY_LABELS_ES[wd].slice(0, 3)}
                              </button>
                            );
                          })}
                        </div>
                      </div>
                      <div>
                        <p className="text-[11px] font-medium opacity-70 mb-1">
                          Meses (vacío = todos)
                        </p>
                        <div className="flex flex-wrap gap-1.5">
                          {MONTH_LABELS_ES.map((label, idx) => {
                            const monthNum = idx + 1;
                            const months = editingProduct.promotion.months ?? [];
                            const active = months.includes(monthNum);
                            return (
                              <button
                                key={monthNum}
                                type="button"
                                onClick={() =>
                                  setEditingProduct({
                                    ...editingProduct,
                                    promotion: {
                                      ...editingProduct.promotion,
                                      months: active
                                        ? months.filter((m) => m !== monthNum)
                                        : [...months, monthNum],
                                    },
                                  })
                                }
                                className={`rounded-full px-2.5 py-1 text-[11px] font-medium border cursor-pointer ${
                                  active
                                    ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                                    : "border-[var(--border)]"
                                }`}
                              >
                                {label.slice(0, 3)}
                              </button>
                            );
                          })}
                        </div>
                      </div>
                    </div>
                  )}

                  {editingProduct.variants[0] && editingProduct.promotion.discount_value ? (
                    <p className="rounded-lg bg-emerald-50 px-3 py-2 text-[11px] font-medium text-emerald-800">
                      Antes {formatCOPInline(editingProduct.variants[0].price)} · Ahora{" "}
                      {formatCOPInline(
                        editingProduct.promotion.discount_type === "percentage"
                          ? Math.max(
                              0,
                              editingProduct.variants[0].price *
                                (1 - (editingProduct.promotion.discount_value ?? 0) / 100)
                            )
                          : Math.max(
                              0,
                              editingProduct.variants[0].price -
                                (editingProduct.promotion.discount_value ?? 0)
                            )
                      )}
                    </p>
                  ) : null}
                </div>
              )}
            </div>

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
                  className={`space-y-2 rounded-xl border border-[var(--border)] p-2.5 ${
                    v.is_active ? "" : "opacity-60"
                  }`}
                >
                  <div className="grid grid-cols-12 gap-2 items-center">
                    <input
                      placeholder="Etiqueta (ej: Personal)"
                      value={v.label}
                      onChange={(e) => {
                        const next = [...editingProduct.variants];
                        next[idx] = { ...next[idx], label: e.target.value };
                        setEditingProduct({ ...editingProduct, variants: next });
                      }}
                      className="col-span-6 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
                    />
                    <NumericInput
                      min={0}
                      placeholder="Precio"
                      value={v.price}
                      onChange={(price) => {
                        const next = [...editingProduct.variants];
                        next[idx] = { ...next[idx], price };
                        setEditingProduct({ ...editingProduct, variants: next });
                      }}
                      className="col-span-5 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs"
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
                        className="col-span-1 flex justify-center text-red-500 cursor-pointer"
                      >
                        <Trash2 className="h-3.5 w-3.5" />
                      </button>
                    )}
                  </div>
                  <div className="grid grid-cols-12 gap-2 items-center">
                    <label className="col-span-3 flex items-center gap-1 text-[11px]">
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
                    <NumericInput
                      min={0}
                      disabled={!v.track_inventory}
                      value={v.quantity}
                      onChange={(quantity) => {
                        const next = [...editingProduct.variants];
                        next[idx] = { ...next[idx], quantity };
                        setEditingProduct({ ...editingProduct, variants: next });
                      }}
                      className="col-span-3 rounded-lg border border-[var(--border)] px-2 py-1.5 text-xs disabled:opacity-40"
                    />
                    <label className="col-span-6 flex items-center justify-end gap-1.5 text-[11px] font-medium">
                      <input
                        type="checkbox"
                        checked={v.is_active}
                        onChange={(e) => {
                          const next = [...editingProduct.variants];
                          next[idx] = { ...next[idx], is_active: e.target.checked };
                          setEditingProduct({ ...editingProduct, variants: next });
                        }}
                      />
                      Disponible
                    </label>
                  </div>
                </div>
              ))}
            </div>

            {/* Modifier Groups */}
            <ModifierGroupsEditor
              groups={editingProduct.modifier_groups}
              onChange={(modifier_groups) => setEditingProduct({ ...editingProduct, modifier_groups })}
              otherProducts={products.filter((p) => p.id !== editingProduct.id)}
            />

            <div className="flex justify-end gap-2 pt-3 border-t border-[var(--border)]">
              <button
                type="button"
                onClick={closeProductModal}
                className="rounded-xl border border-[var(--border)] px-4 py-2 text-sm cursor-pointer"
              >
                Cancelar
              </button>
              <button
                type="submit"
                disabled={savingProduct || uploadingImage}
                className="rounded-xl bg-[var(--primary)] px-5 py-2 text-sm font-medium text-white disabled:opacity-50 cursor-pointer"
              >
                {savingProduct ? "Guardando..." : uploadingImage ? "Subiendo imagen..." : "Guardar producto"}
              </button>
            </div>
          </form>
        </div>
      )}

      {showImportExportModal && (
        <CatalogImportExportModal
          orgId={params.orgId}
          initialEntity={view}
          categories={categories}
          products={products}
          zones={zones}
          onClose={() => setShowImportExportModal(false)}
          onCategoriesChange={setCategories}
          onProductsChange={setProducts}
          onZonesChange={setZones}
        />
      )}
    </div>
  );
}
