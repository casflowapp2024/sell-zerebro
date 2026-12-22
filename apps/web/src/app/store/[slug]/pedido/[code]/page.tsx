"use client";

import Link from "next/link";
import { useParams } from "next/navigation";
import { useEffect, useState } from "react";
import { CheckCircle2, Clock } from "lucide-react";
import { apiRequest } from "@/lib/api/client";

interface PublicOrder {
  public_code: string;
  customer_name: string;
  status: string;
  payment_method: string;
  payment_status: string;
  payment_proof_key?: string | null;
  fulfillment_type: string;
  delivery_zone_name?: string | null;
  delivery_address?: string | null;
  subtotal: number;
  delivery_cost: number;
  payment_fee: number;
  total: number;
  items: {
    id: number;
    product_name: string;
    variant_label: string;
    quantity: number;
    subtotal: number;
  }[];
}

const STATUS_LABELS: Record<string, string> = {
  pending: "Pedido recibido",
  confirmed: "Confirmado",
  preparing: "En preparación",
  ready: "Listo para entrega",
  out_for_delivery: "En camino",
  completed: "Entregado",
  cancelled: "Cancelado",
};

export default function OrderTrackingPage() {
  const params = useParams<{ slug: string; code: string }>();
  const [order, setOrder] = useState<PublicOrder | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    const fetchOrder = () => {
      apiRequest<PublicOrder>(`/public/orders/${encodeURIComponent(params.code)}`)
        .then((o) => {
          if (active) {
            setOrder(o);
            setLoading(false);
          }
        })
        .catch(() => {
          if (active) setLoading(false);
        });
    };
    fetchOrder();
    const timer = setInterval(fetchOrder, 15000);
    return () => {
      active = false;
      clearInterval(timer);
    };
  }, [params.code]);

  if (loading) {
    return (
      <main className="min-h-screen flex items-center justify-center text-sm opacity-70">
        Consultando estado de tu pedido...
      </main>
    );
  }

  if (!order) {
    return (
      <main className="min-h-screen flex flex-col items-center justify-center px-6 text-center">
        <h1 className="text-xl font-bold">Pedido no encontrado</h1>
        <Link href={`/store/${params.slug}`} className="mt-4 text-sm underline">
          Volver a la tienda
        </Link>
      </main>
    );
  }

  return (
    <main className="min-h-screen bg-[var(--background)] px-4 py-12">
      <div className="max-w-lg mx-auto rounded-3xl border border-[var(--border)] bg-white p-7 shadow-sm space-y-6">
        <div className="text-center space-y-2">
          <CheckCircle2 className="h-12 w-12 mx-auto text-emerald-600" />
          <p className="text-xs font-semibold uppercase tracking-widest text-[var(--muted-foreground)]">
            Pedido {order.public_code}
          </p>
          <h1 className="text-2xl font-bold">¡Gracias, {order.customer_name}!</h1>
          <div className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-4 py-1.5 text-xs font-semibold text-emerald-800">
            <Clock className="h-3.5 w-3.5" />
            Estado actual: {STATUS_LABELS[order.status] ?? order.status}
          </div>
          {order.payment_method === "transfer" && order.payment_proof_key && (
            <div className="inline-flex items-center gap-1.5 rounded-full bg-emerald-50 px-4 py-1.5 text-xs font-semibold text-emerald-800">
              <CheckCircle2 className="h-3.5 w-3.5" />
              Comprobante de pago recibido
            </div>
          )}
        </div>

        <div className="border-t border-b border-[var(--border)] py-4 space-y-2 text-sm">
          {order.items.map((it) => (
            <div key={it.id} className="flex justify-between">
              <span>
                {it.quantity} × {it.product_name} ({it.variant_label})
              </span>
              <span className="font-medium">
                $ {Math.round(it.subtotal).toLocaleString("es-CO")}
              </span>
            </div>
          ))}
        </div>

        <div className="space-y-1.5 text-sm">
          <div className="flex justify-between opacity-75">
            <span>Subtotal</span>
            <span>$ {Math.round(order.subtotal).toLocaleString("es-CO")}</span>
          </div>
          {order.delivery_cost > 0 && (
            <div className="flex justify-between opacity-75">
              <span>Domicilio ({order.delivery_zone_name})</span>
              <span>$ {Math.round(order.delivery_cost).toLocaleString("es-CO")}</span>
            </div>
          )}
          {order.payment_fee > 0 && (
            <div className="flex justify-between opacity-75">
              <span>Costo de transacción</span>
              <span>$ {Math.round(order.payment_fee).toLocaleString("es-CO")}</span>
            </div>
          )}
          <div className="flex justify-between pt-2 text-base font-bold">
            <span>Total</span>
            <span>$ {Math.round(order.total).toLocaleString("es-CO")}</span>
          </div>
        </div>

        <div className="text-center pt-2">
          <Link
            href={`/store/${params.slug}`}
            className="inline-block rounded-full border border-[var(--border)] px-5 py-2 text-xs font-semibold hover:bg-[var(--muted)]"
          >
            Volver a la tienda
          </Link>
        </div>
      </div>
    </main>
  );
}
