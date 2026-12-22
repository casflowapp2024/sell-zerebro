"use client";

import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { Plus, Tag, X } from "lucide-react";
import { couponApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import { NumericInput } from "@/components/ui/NumericInput";
import type { Coupon, CouponDiscountType } from "@/types/zerebro";

function emptyCoupon(): Coupon {
  return {
    code: "",
    description: "",
    discount_type: "percentage",
    discount_value: 10,
    is_active: true,
  };
}

function formatCOP(v: number): string {
  return `$ ${Math.round(v).toLocaleString("es-CO")}`;
}

function discountLabel(c: Coupon): string {
  if (c.discount_type === "free_delivery") return "Domicilio gratis";
  if (c.discount_type === "percentage") return `-${c.discount_value}%`;
  return `-${formatCOP(c.discount_value)}`;
}

// Converts a <input type="datetime-local"> value (local time, no timezone) to an ISO
// instant, and back. Coupons deal in whole days in practice, so this is a convenience
// rather than something requiring the storefront-timezone precision schedule.ts uses.
function toDatetimeLocal(iso?: string | null): string {
  if (!iso) return "";
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return "";
  const pad = (n: number) => String(n).padStart(2, "0");
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function fromDatetimeLocal(value: string): string | null {
  if (!value) return null;
  const d = new Date(value);
  return Number.isNaN(d.getTime()) ? null : d.toISOString();
}

export default function CouponsAdminPage() {
  const params = useParams<{ orgId: string }>();
  const [coupons, setCoupons] = useState<Coupon[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const [editing, setEditing] = useState<Coupon | null>(null);
  const [saving, setSaving] = useState(false);
  const [modalError, setModalError] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    couponApi
      .list(params.orgId)
      .then((list) => {
        if (active) {
          setCoupons(list);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof ApiError ? err.message : "Error cargando los cupones.");
        setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [params.orgId]);

  async function handleSave(e: React.FormEvent) {
    e.preventDefault();
    if (!editing) return;
    setSaving(true);
    setModalError(null);
    try {
      if (editing.id) {
        const updated = await couponApi.update(params.orgId, editing.id, editing);
        setCoupons((prev) => prev.map((c) => (c.id === updated.id ? updated : c)));
      } else {
        const created = await couponApi.create(params.orgId, editing);
        setCoupons((prev) => [created, ...prev]);
      }
      setEditing(null);
    } catch (err) {
      setModalError(err instanceof ApiError ? err.message : "No se pudo guardar el cupón.");
    } finally {
      setSaving(false);
    }
  }

  async function handleDelete(coupon: Coupon) {
    if (!coupon.id) return;
    await couponApi.delete(params.orgId, coupon.id);
    setCoupons((prev) => prev.filter((c) => c.id !== coupon.id));
  }

  return (
    <div className="max-w-5xl mx-auto">
      <div className="flex flex-wrap items-center justify-between gap-4 mb-6">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Cupones</h1>
          <p className="text-sm text-[var(--muted-foreground)]">
            Códigos de descuento que tus clientes pueden usar en la tienda o por WhatsApp.
          </p>
        </div>
        <button
          type="button"
          onClick={() => setEditing(emptyCoupon())}
          className="inline-flex items-center gap-2 rounded-xl bg-[var(--primary)] px-4 py-2.5 text-sm font-medium text-white hover:opacity-90 cursor-pointer"
        >
          <Plus className="h-4 w-4" /> Nuevo cupón
        </button>
      </div>

      {error && (
        <div className="mb-4 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      {loading ? (
        <p className="text-sm text-[var(--muted-foreground)]">Cargando...</p>
      ) : coupons.length === 0 ? (
        <div className="rounded-2xl border border-[var(--border)] bg-white p-10 text-center text-sm text-[var(--muted-foreground)]">
          Aún no tienes cupones. Haz clic en <strong>Nuevo cupón</strong> para crear el primero.
        </div>
      ) : (
        <div className="rounded-2xl border border-[var(--border)] bg-white overflow-hidden">
          <table className="w-full text-left text-sm">
            <thead className="border-b border-[var(--border)] bg-[var(--muted)]/50 text-xs uppercase text-[var(--muted-foreground)]">
              <tr>
                <th className="px-4 py-3">Código</th>
                <th className="px-4 py-3">Descuento</th>
                <th className="px-4 py-3">Usos</th>
                <th className="px-4 py-3">Límite por cliente</th>
                <th className="px-4 py-3">Estado</th>
                <th className="px-4 py-3 text-right">Acciones</th>
              </tr>
            </thead>
            <tbody className="divide-y divide-[var(--border)]">
              {coupons.map((c) => (
                <tr key={c.id} className={`hover:bg-[var(--muted)]/30 ${c.is_active ? "" : "opacity-60"}`}>
                  <td className="px-4 py-3">
                    <div className="flex items-center gap-2">
                      <Tag className="h-3.5 w-3.5 text-[var(--primary)]" />
                      <span className="font-mono font-semibold">{c.code}</span>
                    </div>
                    {c.description && (
                      <p className="text-xs text-[var(--muted-foreground)] mt-0.5">{c.description}</p>
                    )}
                  </td>
                  <td className="px-4 py-3 font-medium">{discountLabel(c)}</td>
                  <td className="px-4 py-3 text-xs">
                    {c.used_count ?? 0}
                    {c.usage_limit != null ? ` / ${c.usage_limit}` : ""}
                  </td>
                  <td className="px-4 py-3 text-xs">{c.per_customer_limit ?? "Sin límite"}</td>
                  <td className="px-4 py-3">
                    <span
                      className={`rounded-full px-2.5 py-0.5 text-[11px] font-semibold ${
                        c.is_active ? "bg-emerald-100 text-emerald-800" : "bg-neutral-100 text-neutral-600"
                      }`}
                    >
                      {c.is_active ? "Activo" : "Inactivo"}
                    </span>
                  </td>
                  <td className="px-4 py-3 text-right space-x-2">
                    <button
                      type="button"
                      onClick={() => setEditing(structuredClone(c))}
                      className="text-xs font-medium text-[var(--primary)] hover:underline cursor-pointer"
                    >
                      Editar
                    </button>
                    <button
                      type="button"
                      onClick={() => void handleDelete(c)}
                      className="text-xs text-red-600 hover:underline cursor-pointer"
                    >
                      Eliminar
                    </button>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {editing && (
        <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
          <form
            onSubmit={handleSave}
            className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl bg-white p-6 shadow-xl space-y-4"
          >
            <div className="flex items-center justify-between border-b border-[var(--border)] pb-3">
              <h2 className="text-lg font-semibold">{editing.id ? "Editar cupón" : "Nuevo cupón"}</h2>
              <button
                type="button"
                onClick={() => setEditing(null)}
                className="p-1 rounded-lg hover:bg-[var(--muted)] cursor-pointer"
              >
                <X className="h-5 w-5" />
              </button>
            </div>

            {modalError && (
              <div className="rounded-xl bg-red-50 px-3.5 py-2.5 text-xs text-red-700">{modalError}</div>
            )}

            <div>
              <label className="block text-xs font-medium mb-1">Código</label>
              <input
                required
                placeholder="Ej: BIENVENIDA20"
                value={editing.code}
                onChange={(e) => setEditing({ ...editing, code: e.target.value.toUpperCase() })}
                className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm font-mono uppercase"
              />
            </div>

            <div>
              <label className="block text-xs font-medium mb-1">Descripción (opcional)</label>
              <input
                placeholder="Ej: 20% de descuento de bienvenida"
                value={editing.description ?? ""}
                onChange={(e) => setEditing({ ...editing, description: e.target.value })}
                className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
              />
            </div>

            <div>
              <label className="block text-xs font-medium mb-1.5">Tipo de descuento</label>
              <div className="flex flex-wrap gap-2">
                {(
                  [
                    ["percentage", "Porcentaje"],
                    ["fixed", "Monto fijo"],
                    ["free_delivery", "Domicilio gratis"],
                  ] as [CouponDiscountType, string][]
                ).map(([type, label]) => (
                  <button
                    key={type}
                    type="button"
                    onClick={() => setEditing({ ...editing, discount_type: type })}
                    className={`rounded-full px-3.5 py-1.5 text-xs font-semibold border cursor-pointer ${
                      editing.discount_type === type
                        ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                        : "border-[var(--border)]"
                    }`}
                  >
                    {label}
                  </button>
                ))}
              </div>
            </div>

            {editing.discount_type !== "free_delivery" && (
              <div className="grid grid-cols-2 gap-3">
                <div>
                  <label className="block text-xs font-medium mb-1">
                    Valor {editing.discount_type === "percentage" ? "(%)" : "(pesos)"}
                  </label>
                  <NumericInput
                    min={0}
                    max={editing.discount_type === "percentage" ? 100 : undefined}
                    value={editing.discount_value}
                    onChange={(discount_value) => setEditing({ ...editing, discount_value })}
                    className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                  />
                </div>
                <div>
                  <label className="block text-xs font-medium mb-1">Tope máximo (opcional)</label>
                  <NumericInput
                    min={0}
                    value={editing.max_discount_amount ?? 0}
                    onChange={(v) => setEditing({ ...editing, max_discount_amount: v || null })}
                    className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                  />
                </div>
              </div>
            )}

            <div>
              <label className="block text-xs font-medium mb-1">Pedido mínimo (opcional)</label>
              <NumericInput
                min={0}
                value={editing.min_order_amount ?? 0}
                onChange={(v) => setEditing({ ...editing, min_order_amount: v || null })}
                className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
              />
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs font-medium mb-1">Empieza (opcional)</label>
                <input
                  type="datetime-local"
                  value={toDatetimeLocal(editing.starts_at)}
                  onChange={(e) =>
                    setEditing({ ...editing, starts_at: fromDatetimeLocal(e.target.value) })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-medium mb-1">Termina (opcional)</label>
                <input
                  type="datetime-local"
                  value={toDatetimeLocal(editing.ends_at)}
                  onChange={(e) =>
                    setEditing({ ...editing, ends_at: fromDatetimeLocal(e.target.value) })
                  }
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs font-medium mb-1">
                  Límite total de usos (opcional)
                </label>
                <NumericInput
                  min={0}
                  value={editing.usage_limit ?? 0}
                  onChange={(v) => setEditing({ ...editing, usage_limit: v || null })}
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
              <div>
                <label className="block text-xs font-medium mb-1">
                  Límite por cliente (opcional)
                </label>
                <NumericInput
                  min={0}
                  value={editing.per_customer_limit ?? 0}
                  onChange={(v) => setEditing({ ...editing, per_customer_limit: v || null })}
                  className="w-full rounded-xl border border-[var(--border)] px-3 py-2 text-sm"
                />
              </div>
            </div>

            <label className="flex items-center gap-1.5 text-sm font-medium cursor-pointer">
              <input
                type="checkbox"
                checked={editing.is_active}
                onChange={(e) => setEditing({ ...editing, is_active: e.target.checked })}
              />
              Cupón activo
            </label>

            <div className="flex justify-end gap-2 pt-3 border-t border-[var(--border)]">
              <button
                type="button"
                onClick={() => setEditing(null)}
                className="rounded-xl border border-[var(--border)] px-4 py-2 text-sm cursor-pointer"
              >
                Cancelar
              </button>
              <button
                type="submit"
                disabled={saving}
                className="rounded-xl bg-[var(--primary)] px-5 py-2 text-sm font-medium text-white disabled:opacity-50 cursor-pointer"
              >
                {saving ? "Guardando..." : "Guardar cupón"}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
}
