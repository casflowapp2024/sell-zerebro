"use client";

import { useParams } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { Check, Clock, RefreshCw, Tag, X } from "lucide-react";
import { ordersApi } from "@/lib/api/zerebro";
import { formatScheduledDateTimeEs } from "@/lib/storefront/hours";
import { useOrgStore } from "@/store/orgStore";
import type { Order, OrderStatus } from "@/types/zerebro";

const COLUMNS: { title: string; statuses: OrderStatus[]; nextStatus?: OrderStatus; nextLabel?: string }[] = [
  { title: "Nuevos / Por confirmar", statuses: ["pending", "confirmed"], nextStatus: "preparing", nextLabel: "A cocina" },
  { title: "En preparación", statuses: ["preparing"], nextStatus: "ready", nextLabel: "Marcar listo" },
  { title: "Listos / En camino", statuses: ["ready", "out_for_delivery"], nextStatus: "completed", nextLabel: "Entregado" },
  { title: "Completados", statuses: ["completed"] },
];

function formatCOP(v: number) {
  return `$ ${Math.round(v).toLocaleString("es-CO")}`;
}

export default function OrdersBoardPage() {
  const params = useParams<{ orgId: string }>();
  const { currentOrg } = useOrgStore();
  const timezone = currentOrg?.timezone || "America/Bogota";
  const [orders, setOrders] = useState<Order[]>([]);
  const [loading, setLoading] = useState(true);
  const [viewingProofUrl, setViewingProofUrl] = useState<string | null>(null);

  useEffect(() => {
    let active = true;
    const load = () => {
      ordersApi
        .list(params.orgId)
        .then((list) => {
          if (active) {
            setOrders(list);
            setLoading(false);
          }
        })
        .catch(() => {
          if (active) setLoading(false);
        });
    };
    load();
    const timer = setInterval(load, 15000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [params.orgId]);

  const kpis = useMemo(() => {
    const valid = orders.filter((o) => o.status !== "cancelled");
    const revenue = valid.reduce((acc, o) => acc + o.total, 0);
    const pendingVerify = orders.filter((o) => o.payment_status === "pending_verification").length;
    return { count: valid.length, revenue, pendingVerify };
  }, [orders]);

  async function moveOrder(orderId: number, status: OrderStatus) {
    const updated = await ordersApi.updateStatus(params.orgId, orderId, status);
    setOrders((prev) => prev.map((o) => (o.id === updated.id ? updated : o)));
  }

  async function verifyPayment(orderId: number, approve: boolean) {
    const updated = await ordersApi.updatePaymentStatus(
      params.orgId,
      orderId,
      approve ? "paid" : "rejected"
    );
    setOrders((prev) => prev.map((o) => (o.id === updated.id ? updated : o)));
  }

  return (
    <div className="max-w-7xl mx-auto space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-4">
        <div>
          <h1 className="text-2xl font-semibold tracking-tight">Pedidos en vivo</h1>
          <p className="text-sm text-[var(--muted-foreground)]">
            Tablero de cocina, despacho y verificación rápida de comprobantes.
          </p>
        </div>

        <button
          type="button"
          onClick={() => {
            void ordersApi.list(params.orgId).then(setOrders);
          }}
          className="inline-flex items-center gap-1.5 rounded-xl border border-[var(--border)] bg-white px-3.5 py-2 text-xs font-medium hover:bg-[var(--muted)] cursor-pointer"
        >
          <RefreshCw className="h-3.5 w-3.5" /> Actualizar
        </button>
      </div>

      {/* KPIs */}
      <div className="grid gap-4 sm:grid-cols-3">
        <div className="rounded-2xl border border-[var(--border)] bg-white p-4">
          <p className="text-xs text-[var(--muted-foreground)]">Pedidos activos / completados</p>
          <p className="mt-1 text-2xl font-bold">{kpis.count}</p>
        </div>
        <div className="rounded-2xl border border-[var(--border)] bg-white p-4">
          <p className="text-xs text-[var(--muted-foreground)]">Ventas acumuladas</p>
          <p className="mt-1 text-2xl font-bold text-[var(--primary)]">{formatCOP(kpis.revenue)}</p>
        </div>
        <div className="rounded-2xl border border-[var(--border)] bg-white p-4">
          <p className="text-xs text-[var(--muted-foreground)]">Comprobantes por verificar</p>
          <p className="mt-1 text-2xl font-bold text-amber-600">{kpis.pendingVerify}</p>
        </div>
      </div>

      {loading ? (
        <p className="text-sm text-[var(--muted-foreground)]">Cargando tablero...</p>
      ) : (
        <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4 items-start">
          {COLUMNS.map((col) => {
            const colOrders = orders.filter((o) => col.statuses.includes(o.status));
            return (
              <section
                key={col.title}
                className="rounded-2xl border border-[var(--border)] bg-[var(--muted)]/40 p-3.5 space-y-3"
              >
                <div className="flex items-center justify-between px-1">
                  <h2 className="text-xs font-semibold uppercase tracking-wide text-[var(--muted-foreground)]">
                    {col.title}
                  </h2>
                  <span className="rounded-full bg-white px-2 py-0.5 text-xs font-bold border border-[var(--border)]">
                    {colOrders.length}
                  </span>
                </div>

                {colOrders.length === 0 ? (
                  <p className="py-8 text-center text-xs text-[var(--muted-foreground)]">
                    Sin pedidos aquí
                  </p>
                ) : (
                  colOrders.map((o) => (
                    <article
                      key={o.id}
                      className="rounded-xl border border-[var(--border)] bg-white p-3.5 shadow-2xs space-y-2.5"
                    >
                      <div className="flex items-center justify-between">
                        <span className="font-mono text-xs font-bold text-[var(--primary)]">
                          {o.public_code}
                        </span>
                        <span className="text-xs font-bold">{formatCOP(o.total)}</span>
                      </div>

                      <div>
                        <p className="text-sm font-semibold">{o.customer_name}</p>
                        <p className="text-xs text-[var(--muted-foreground)]">
                          {o.customer_phone} · {o.fulfillment_type === "delivery" ? o.delivery_zone_name ?? "Domicilio" : o.fulfillment_type}
                        </p>
                        {o.delivery_address && (
                          <p className="text-xs text-[var(--muted-foreground)] mt-0.5">
                            {o.delivery_address}
                          </p>
                        )}
                        {o.scheduled_for && (
                          <p className="mt-1.5 inline-flex items-center gap-1 rounded-full bg-indigo-100 px-2 py-0.5 text-[11px] font-semibold text-indigo-800">
                            <Clock className="h-3 w-3" />
                            Programado: {formatScheduledDateTimeEs(o.scheduled_for, timezone)}
                          </p>
                        )}
                        {o.coupon_code && (
                          <p className="mt-1.5 inline-flex items-center gap-1 rounded-full bg-emerald-100 px-2 py-0.5 text-[11px] font-semibold text-emerald-800">
                            <Tag className="h-3 w-3" />
                            Cupón {o.coupon_code} (-{formatCOP(o.discount)})
                          </p>
                        )}
                      </div>

                      <ul className="border-t border-b border-[var(--border)] py-2 space-y-1 text-xs">
                        {o.items.map((it) => (
                          <li key={it.id}>
                            <span className="font-semibold">{it.quantity}×</span> {it.product_name}{" "}
                            <span className="opacity-65">({it.variant_label})</span>
                          </li>
                        ))}
                      </ul>

                      {/* Payment proof verification */}
                      <div className="flex items-center justify-between gap-2 text-[11px]">
                        <span className="uppercase font-medium opacity-75">
                          {o.payment_method} ·{" "}
                          <strong
                            className={
                              o.payment_status === "paid"
                                ? "text-emerald-700"
                                : o.payment_status === "pending_verification"
                                  ? "text-amber-700"
                                  : "text-neutral-600"
                            }
                          >
                            {o.payment_status}
                          </strong>
                        </span>

                        {o.payment_status === "pending_verification" && (
                          <div className="flex gap-1">
                            <button
                              type="button"
                              onClick={() => void verifyPayment(o.id, true)}
                              title="Aprobar pago"
                              className="rounded-md bg-emerald-600 p-1 text-white hover:opacity-90 cursor-pointer"
                            >
                              <Check className="h-3 w-3" />
                            </button>
                            <button
                              type="button"
                              onClick={() => void verifyPayment(o.id, false)}
                              title="Rechazar pago"
                              className="rounded-md bg-red-600 p-1 text-white hover:opacity-90 cursor-pointer"
                            >
                              <X className="h-3 w-3" />
                            </button>
                          </div>
                        )}
                      </div>

                      {o.payment_proof_url ? (
                        <button
                          type="button"
                          onClick={() => setViewingProofUrl(o.payment_proof_url!)}
                          className="flex items-center gap-2 rounded-lg bg-amber-50 px-2.5 py-1.5 text-[11px] text-amber-900 cursor-pointer hover:bg-amber-100"
                        >
                          {/* eslint-disable-next-line @next/next/no-img-element */}
                          <img
                            src={o.payment_proof_url}
                            alt="Comprobante de pago"
                            className="h-8 w-8 rounded object-cover shrink-0"
                          />
                          Ver comprobante
                        </button>
                      ) : (
                        o.payment_proof_key && (
                          <p className="rounded-lg bg-amber-50 px-2.5 py-1 text-[11px] font-mono text-amber-900 truncate">
                            Ref: {o.payment_proof_key}
                          </p>
                        )
                      )}

                      {col.nextStatus && (
                        <div className="flex gap-2 pt-1">
                          <button
                            type="button"
                            onClick={() => void moveOrder(o.id, col.nextStatus!)}
                            className="flex-1 rounded-lg bg-[var(--primary)] py-1.5 text-xs font-medium text-white hover:opacity-90 cursor-pointer"
                          >
                            {col.nextLabel}
                          </button>
                          <button
                            type="button"
                            onClick={() => void moveOrder(o.id, "cancelled")}
                            className="rounded-lg border border-[var(--border)] px-2.5 py-1.5 text-xs text-red-600 hover:bg-red-50 cursor-pointer"
                          >
                            Cancelar
                          </button>
                        </div>
                      )}
                    </article>
                  ))
                )}
              </section>
            );
          })}
        </div>
      )}

      {viewingProofUrl && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4 cursor-pointer"
          onClick={() => setViewingProofUrl(null)}
        >
          {/* eslint-disable-next-line @next/next/no-img-element */}
          <img
            src={viewingProofUrl}
            alt="Comprobante de pago"
            className="max-h-[90vh] max-w-full rounded-xl object-contain cursor-default"
            onClick={(e) => e.stopPropagation()}
          />
        </div>
      )}
    </div>
  );
}
