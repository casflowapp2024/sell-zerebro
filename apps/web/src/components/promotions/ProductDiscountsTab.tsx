"use client";

import { useEffect, useState } from "react";
import { catalogApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import { NumericInput } from "@/components/ui/NumericInput";
import { WEEKDAY_LABELS_ES, WEEKDAY_ORDER } from "@/lib/storefront/hours";
import type { Product } from "@/types/zerebro";

const MAX_PROMO_PERCENTAGE = 100;
const MONTH_LABELS_ES = [
  "Enero", "Febrero", "Marzo", "Abril", "Mayo", "Junio",
  "Julio", "Agosto", "Septiembre", "Octubre", "Noviembre", "Diciembre",
];

function formatCOP(v: number): string {
  return `$ ${Math.round(v).toLocaleString("es-CO")}`;
}

function discountLabel(p: Product): string | null {
  if (!p.promotion.enabled || !p.promotion.discount_value) return null;
  return p.promotion.discount_type === "percentage"
    ? `-${p.promotion.discount_value}%`
    : `-${formatCOP(p.promotion.discount_value)}`;
}

export function ProductDiscountsTab({ orgId }: { orgId: string }) {
  const [products, setProducts] = useState<Product[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [editingId, setEditingId] = useState<number | null>(null);
  const [draft, setDraft] = useState<Product | null>(null);
  const [saving, setSaving] = useState(false);

  useEffect(() => {
    let active = true;
    catalogApi
      .listProducts(orgId)
      .then((list) => {
        if (active) {
          setProducts(list);
          setLoading(false);
        }
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof ApiError ? err.message : "Error cargando los productos.");
        setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [orgId]);

  function startEdit(p: Product) {
    setEditingId(p.id ?? null);
    setDraft(structuredClone(p));
  }

  function cancelEdit() {
    setEditingId(null);
    setDraft(null);
  }

  async function saveEdit() {
    if (!draft?.id) return;
    setSaving(true);
    try {
      const updated = await catalogApi.updateProduct(orgId, draft.id, draft);
      setProducts((prev) => prev.map((p) => (p.id === updated.id ? updated : p)));
      cancelEdit();
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo guardar el descuento.");
    } finally {
      setSaving(false);
    }
  }

  if (loading) return <p className="text-sm text-[var(--muted-foreground)]">Cargando...</p>;

  return (
    <div>
      <p className="text-sm text-[var(--muted-foreground)] mb-6">
        Descuentos aplicados directamente sobre el precio de un producto, permanentes o
        programados por día/mes.
      </p>

      {error && (
        <div className="mb-4 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      {products.length === 0 ? (
        <div className="rounded-2xl border border-[var(--border)] bg-white p-10 text-center text-sm text-[var(--muted-foreground)]">
          Aún no tienes productos. Crea alguno en Catálogo para poder asignarle un descuento.
        </div>
      ) : (
        <div className="rounded-2xl border border-[var(--border)] bg-white divide-y divide-[var(--border)]">
          {products.map((p) => {
            const isEditing = editingId === p.id;
            const label = discountLabel(p);
            return (
              <div key={p.id} className="p-4">
                <div className="flex items-center justify-between gap-3">
                  <div className="min-w-0">
                    <p className="font-medium truncate">{p.name}</p>
                    <p className="text-xs text-[var(--muted-foreground)]">
                      Precio base {formatCOP(p.variants[0]?.price ?? 0)}
                    </p>
                  </div>
                  <div className="flex items-center gap-3 shrink-0">
                    {label && (
                      <span className="rounded-full bg-emerald-100 px-2.5 py-0.5 text-[11px] font-semibold text-emerald-800">
                        {label}
                      </span>
                    )}
                    {!isEditing && (
                      <button
                        type="button"
                        onClick={() => startEdit(p)}
                        className="text-xs font-medium text-[var(--primary)] hover:underline cursor-pointer"
                      >
                        Editar descuento
                      </button>
                    )}
                  </div>
                </div>

                {isEditing && draft && (
                  <div className="mt-3 rounded-xl border border-[var(--border)] p-3 space-y-3">
                    <label className="flex items-center gap-1.5 text-xs font-semibold cursor-pointer">
                      <input
                        type="checkbox"
                        checked={draft.promotion.enabled}
                        onChange={(e) =>
                          setDraft({ ...draft, promotion: { ...draft.promotion, enabled: e.target.checked } })
                        }
                      />
                      Activar promoción
                    </label>

                    {draft.promotion.enabled && (
                      <div className="space-y-3 pl-1">
                        <div className="flex flex-wrap items-center gap-2">
                          {(["percentage", "fixed"] as const).map((type) => (
                            <button
                              key={type}
                              type="button"
                              onClick={() =>
                                setDraft({ ...draft, promotion: { ...draft.promotion, discount_type: type } })
                              }
                              className={`rounded-full px-3 py-1 text-[11px] font-semibold border cursor-pointer ${
                                draft.promotion.discount_type === type
                                  ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                                  : "border-[var(--border)]"
                              }`}
                            >
                              {type === "percentage" ? "Porcentaje" : "Monto fijo"}
                            </button>
                          ))}
                          <NumericInput
                            min={0}
                            max={draft.promotion.discount_type === "percentage" ? MAX_PROMO_PERCENTAGE : undefined}
                            value={draft.promotion.discount_value ?? 0}
                            onChange={(discount_value) =>
                              setDraft({ ...draft, promotion: { ...draft.promotion, discount_value } })
                            }
                            className="w-24 rounded-lg border border-[var(--border)] px-2.5 py-1 text-xs"
                          />
                          <span className="text-[11px] opacity-60">
                            {draft.promotion.discount_type === "percentage" ? "%" : "pesos"}
                          </span>
                        </div>

                        <div className="flex flex-wrap items-center gap-2">
                          <span className="text-[11px] font-medium opacity-70">Vigencia:</span>
                          {(["permanent", "scheduled"] as const).map((sched) => (
                            <button
                              key={sched}
                              type="button"
                              onClick={() =>
                                setDraft({ ...draft, promotion: { ...draft.promotion, schedule_type: sched } })
                              }
                              className={`rounded-full px-3 py-1 text-[11px] font-semibold border cursor-pointer ${
                                draft.promotion.schedule_type === sched
                                  ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                                  : "border-[var(--border)]"
                              }`}
                            >
                              {sched === "permanent" ? "Permanente" : "Programada"}
                            </button>
                          ))}
                        </div>

                        {draft.promotion.schedule_type === "scheduled" && (
                          <div className="space-y-2">
                            <div>
                              <p className="text-[11px] font-medium opacity-70 mb-1">
                                Días de la semana (vacío = todos)
                              </p>
                              <div className="flex flex-wrap gap-1.5">
                                {WEEKDAY_ORDER.map((wd) => {
                                  const days = draft.promotion.days ?? [];
                                  const active = days.includes(wd);
                                  return (
                                    <button
                                      key={wd}
                                      type="button"
                                      onClick={() =>
                                        setDraft({
                                          ...draft,
                                          promotion: {
                                            ...draft.promotion,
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
                                {MONTH_LABELS_ES.map((monthLabel, idx) => {
                                  const monthNum = idx + 1;
                                  const months = draft.promotion.months ?? [];
                                  const active = months.includes(monthNum);
                                  return (
                                    <button
                                      key={monthNum}
                                      type="button"
                                      onClick={() =>
                                        setDraft({
                                          ...draft,
                                          promotion: {
                                            ...draft.promotion,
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
                                      {monthLabel.slice(0, 3)}
                                    </button>
                                  );
                                })}
                              </div>
                            </div>
                          </div>
                        )}

                        {draft.variants[0] && draft.promotion.discount_value ? (
                          <p className="rounded-lg bg-emerald-50 px-3 py-2 text-[11px] font-medium text-emerald-800">
                            Antes {formatCOP(draft.variants[0].price)} · Ahora{" "}
                            {formatCOP(
                              draft.promotion.discount_type === "percentage"
                                ? Math.max(0, draft.variants[0].price * (1 - (draft.promotion.discount_value ?? 0) / 100))
                                : Math.max(0, draft.variants[0].price - (draft.promotion.discount_value ?? 0))
                            )}
                          </p>
                        ) : null}
                      </div>
                    )}

                    <div className="flex justify-end gap-2 pt-2 border-t border-[var(--border)]">
                      <button
                        type="button"
                        onClick={cancelEdit}
                        className="rounded-lg border border-[var(--border)] px-3 py-1.5 text-xs cursor-pointer"
                      >
                        Cancelar
                      </button>
                      <button
                        type="button"
                        disabled={saving}
                        onClick={() => void saveEdit()}
                        className="rounded-lg bg-[var(--primary)] px-4 py-1.5 text-xs font-medium text-white disabled:opacity-50 cursor-pointer"
                      >
                        {saving ? "Guardando..." : "Guardar descuento"}
                      </button>
                    </div>
                  </div>
                )}
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
