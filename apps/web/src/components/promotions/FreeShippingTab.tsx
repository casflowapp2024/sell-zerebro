"use client";

import { useEffect, useState } from "react";
import { deliveryApi } from "@/lib/api/zerebro";
import { ApiError } from "@/lib/api/client";
import { NumericInput } from "@/components/ui/NumericInput";
import type { DeliveryZone } from "@/types/zerebro";

export function FreeShippingTab({ orgId }: { orgId: string }) {
  const [zones, setZones] = useState<DeliveryZone[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [drafts, setDrafts] = useState<Record<number, string>>({});
  const [savingId, setSavingId] = useState<number | null>(null);

  useEffect(() => {
    let active = true;
    deliveryApi
      .listZones(orgId)
      .then((list) => {
        if (!active) return;
        setZones(list);
        setDrafts(
          Object.fromEntries(
            list.filter((z) => z.id != null).map((z) => [z.id as number, z.free_shipping_threshold != null ? String(z.free_shipping_threshold) : ""])
          )
        );
        setLoading(false);
      })
      .catch((err) => {
        if (!active) return;
        setError(err instanceof ApiError ? err.message : "Error cargando las zonas de domicilio.");
        setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [orgId]);

  async function saveThreshold(zone: DeliveryZone) {
    if (!zone.id) return;
    const raw = drafts[zone.id] ?? "";
    setSavingId(zone.id);
    try {
      const updated = await deliveryApi.updateZone(orgId, zone.id, {
        ...zone,
        free_shipping_threshold: raw.trim() ? Number(raw) : null,
      });
      setZones((prev) => prev.map((z) => (z.id === updated.id ? updated : z)));
    } catch (err) {
      setError(err instanceof ApiError ? err.message : "No se pudo actualizar la zona.");
    } finally {
      setSavingId(null);
    }
  }

  if (loading) return <p className="text-sm text-[var(--muted-foreground)]">Cargando...</p>;

  return (
    <div>
      <p className="text-sm text-[var(--muted-foreground)] mb-6">
        Monto mínimo de pedido a partir del cual el domicilio sale gratis, por barrio. El costo y
        las demás reglas de cada zona se configuran en Catálogo y Domicilios.
      </p>

      {error && (
        <div className="mb-4 rounded-xl bg-red-50 px-4 py-3 text-sm text-red-700">{error}</div>
      )}

      {zones.length === 0 ? (
        <div className="rounded-2xl border border-[var(--border)] bg-white p-10 text-center text-sm text-[var(--muted-foreground)]">
          Aún no has configurado barrios de domicilio. Crea alguno en Catálogo y Domicilios primero.
        </div>
      ) : (
        <div className="rounded-2xl border border-[var(--border)] bg-white divide-y divide-[var(--border)]">
          {zones.map((z) => {
            if (!z.id) return null;
            const changed = (drafts[z.id] ?? "") !== (z.free_shipping_threshold != null ? String(z.free_shipping_threshold) : "");
            return (
              <div key={z.id} className="flex items-center justify-between gap-3 px-4 py-3">
                <div className="min-w-0">
                  <p className="font-medium truncate">{z.name}</p>
                  <p className="text-xs text-[var(--muted-foreground)]">
                    Domicilio $ {z.cost.toLocaleString("es-CO")}
                  </p>
                </div>
                <div className="flex items-center gap-2 shrink-0">
                  <span className="text-xs text-[var(--muted-foreground)]">Envío gratis desde</span>
                  <NumericInput
                    min={0}
                    placeholder="Sin umbral"
                    value={drafts[z.id] ? Number(drafts[z.id]) : 0}
                    onChange={(v) => setDrafts((prev) => ({ ...prev, [z.id as number]: v ? String(v) : "" }))}
                    className="w-32 rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-sm"
                  />
                  <button
                    type="button"
                    disabled={!changed || savingId === z.id}
                    onClick={() => void saveThreshold(z)}
                    className="rounded-lg bg-[var(--primary)] px-3 py-1.5 text-xs font-medium text-white disabled:opacity-40 cursor-pointer"
                  >
                    {savingId === z.id ? "Guardando..." : "Guardar"}
                  </button>
                </div>
              </div>
            );
          })}
        </div>
      )}
    </div>
  );
}
