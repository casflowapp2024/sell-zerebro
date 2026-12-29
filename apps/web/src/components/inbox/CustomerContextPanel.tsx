"use client";

import Link from "next/link";
import { Bot, Phone, ShoppingBag, User } from "lucide-react";
import type {
  ConversationContext,
  ConversationStatus,
  InboxConversation,
} from "@/types/inbox";

interface Props {
  orgId: string;
  conversation: InboxConversation;
  context: ConversationContext | null;
  onToggleTakeover: (next: boolean) => void;
  onChangeStatus: (status: ConversationStatus) => void;
}

const ORDER_STATUS_LABELS: Record<string, string> = {
  pending: "Pendiente",
  confirmed: "Confirmado",
  preparing: "Preparando",
  ready: "Listo",
  out_for_delivery: "En camino",
  completed: "Completado",
  cancelled: "Cancelado",
};

const PAYMENT_STATUS_LABELS: Record<string, string> = {
  unpaid: "Sin pagar",
  pending_verification: "Por verificar",
  paid: "Pagado",
  rejected: "Rechazado",
  refunded: "Reembolsado",
};

function formatCOP(amount: number): string {
  return new Intl.NumberFormat("es-CO", {
    style: "currency",
    currency: "COP",
    maximumFractionDigits: 0,
  }).format(amount);
}

export function CustomerContextPanel({
  orgId,
  conversation,
  context,
  onToggleTakeover,
  onChangeStatus,
}: Props) {
  const orders = context?.recent_orders ?? [];

  return (
    <aside className="hidden xl:flex flex-col border-l border-[var(--border)] bg-white p-4 space-y-5 overflow-y-auto">
      <div>
        <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--muted-foreground)]">
          Contacto
        </p>
        <p className="mt-1 text-sm font-semibold">
          {context?.customer?.full_name ||
            conversation.customer_name ||
            conversation.customer_phone}
        </p>
        <p className="mt-0.5 flex items-center gap-1.5 text-xs text-[var(--muted-foreground)]">
          <Phone className="h-3.5 w-3.5" />
          {conversation.customer_phone}
        </p>
        {context?.customer?.email && (
          <p className="mt-0.5 text-xs text-[var(--muted-foreground)] truncate">
            {context.customer.email}
          </p>
        )}
      </div>

      <div className="space-y-2 border-t border-[var(--border)] pt-4">
        <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--muted-foreground)]">
          Estado del chat
        </p>
        <div className="grid grid-cols-3 gap-1">
          {(
            [
              ["open", "Abierta"],
              ["pending", "Pendiente"],
              ["resolved", "Resuelta"],
            ] as const
          ).map(([st, label]) => (
            <button
              key={st}
              type="button"
              onClick={() => onChangeStatus(st)}
              className={`rounded-lg py-1.5 text-[11px] font-medium border transition cursor-pointer ${
                conversation.status === st
                  ? "border-[var(--primary)] bg-emerald-50 text-[var(--primary)]"
                  : "border-[var(--border)] text-[var(--muted-foreground)] hover:bg-[var(--muted)]"
              }`}
            >
              {label}
            </button>
          ))}
        </div>

        <button
          type="button"
          onClick={() => onToggleTakeover(!conversation.is_human_takeover)}
          className={`w-full mt-2 flex items-center justify-center gap-1.5 rounded-xl border px-3 py-2 text-xs font-medium transition cursor-pointer ${
            conversation.is_human_takeover
              ? "border-amber-300 bg-amber-50 text-amber-900 hover:bg-amber-100"
              : "border-emerald-300 bg-emerald-50 text-emerald-900 hover:bg-emerald-100"
          }`}
        >
          {conversation.is_human_takeover ? (
            <>
              <Bot className="h-3.5 w-3.5" /> Reactivar Bot / IA
            </>
          ) : (
            <>
              <User className="h-3.5 w-3.5" /> Tomar control humano
            </>
          )}
        </button>
      </div>

      <div className="border-t border-[var(--border)] pt-4 flex-1 min-h-0">
        <div className="flex items-center justify-between mb-2">
          <p className="text-[11px] font-semibold uppercase tracking-wider text-[var(--muted-foreground)] flex items-center gap-1.5">
            <ShoppingBag className="h-3.5 w-3.5" />
            Pedidos recientes ({orders.length})
          </p>
          <Link
            href={`/org/${orgId}/orders`}
            className="text-[11px] text-[var(--primary)] hover:underline"
          >
            Ver todos
          </Link>
        </div>

        {orders.length === 0 ? (
          <p className="text-xs text-[var(--muted-foreground)]">
            Aún no hay pedidos registrados con este número.
          </p>
        ) : (
          <div className="space-y-2">
            {orders.map((o) => (
              <div
                key={o.id}
                className="rounded-xl border border-[var(--border)] p-2.5 text-xs space-y-1 bg-[var(--background)]/40"
              >
                <div className="flex items-center justify-between font-semibold">
                  <span>{o.public_code}</span>
                  <span>{formatCOP(o.total)}</span>
                </div>
                <div className="flex items-center justify-between text-[11px] text-[var(--muted-foreground)]">
                  <span>{ORDER_STATUS_LABELS[o.status] ?? o.status}</span>
                  <span>{PAYMENT_STATUS_LABELS[o.payment_status] ?? o.payment_status}</span>
                </div>
                {o.delivery_zone_name && (
                  <p className="text-[11px] text-[var(--muted-foreground)] truncate">
                    {o.delivery_zone_name}
                    {o.delivery_address ? ` · ${o.delivery_address}` : ""}
                  </p>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </aside>
  );
}
