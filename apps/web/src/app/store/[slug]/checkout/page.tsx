"use client";

import Link from "next/link";
import { useParams, useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { ArrowLeft } from "lucide-react";
import { apiRequest } from "@/lib/api/client";
import { resolveStorefrontFonts } from "@/lib/fonts/storefrontFonts";
import { CartItemList } from "@/components/storefront/CartItemList";
import { CheckoutForm } from "@/components/storefront/CheckoutForm";
import { useCartStore } from "@/store/cartStore";
import type { DeliveryZone, PublicStorefront } from "@/types/zerebro";

// Full-page checkout. Kept for direct links (shared from WhatsApp, bookmarked, or
// opened with JavaScript disabled) and as a fallback when arriving without having
// browsed the catalog first. The primary path for a customer who is already shopping
// is the CartSheet, which reuses CheckoutForm without a page navigation.
export default function StoreCheckoutPage() {
  const params = useParams<{ slug: string }>();
  const router = useRouter();
  const slug = params.slug;

  const allItems = useCartStore((s) => s.items);
  const itemCount = allItems.filter((i) => i.storeSlug === slug).length;

  const [store, setStore] = useState<PublicStorefront | null>(null);
  const [zones, setZones] = useState<DeliveryZone[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    Promise.all([
      apiRequest<PublicStorefront>(`/public/stores/${encodeURIComponent(slug)}`),
      apiRequest<DeliveryZone[]>(`/public/stores/${encodeURIComponent(slug)}/delivery-zones`),
    ])
      .then(([s, z]) => {
        if (!active) return;
        setStore(s);
        setZones(z);
        setLoading(false);
      })
      .catch(() => {
        if (active) setLoading(false);
      });
    return () => {
      active = false;
    };
  }, [slug]);

  if (loading) {
    return (
      <main className="min-h-screen flex items-center justify-center text-sm opacity-70">
        Cargando pedido...
      </main>
    );
  }

  if (!store) {
    return <main className="min-h-screen flex items-center justify-center text-sm">Tienda no encontrada.</main>;
  }

  const { organization, config } = store;
  const { displayFontFamily, bodyFontFamily } = resolveStorefrontFonts(config.typography);

  return (
    <main
      className="min-h-screen pb-16"
      style={
        {
          "--store-primary": config.colors.primary,
          "--store-accent": config.colors.accent,
          "--store-bg": config.colors.bg,
          "--store-surface": config.colors.surface,
          "--store-ink": config.colors.ink,
          backgroundColor: "var(--store-bg)",
          color: "var(--store-ink)",
          fontFamily: bodyFontFamily,
        } as React.CSSProperties
      }
    >
      <header
        className="sticky top-0 z-20 px-5 py-4 flex items-center gap-3"
        style={{ backgroundColor: "var(--store-primary)" }}
      >
        <Link
          href={`/store/${slug}`}
          className="inline-flex items-center gap-1.5 text-sm font-semibold"
          style={{ color: "var(--store-accent)" }}
        >
          <ArrowLeft className="h-4 w-4" />
          Seguir comprando
        </Link>
        <span
          className="ml-auto text-sm font-bold uppercase tracking-wide"
          style={{ color: "var(--store-accent)", fontFamily: displayFontFamily }}
        >
          {organization.name}
        </span>
      </header>

      <div className="max-w-2xl mx-auto px-4 pt-6 space-y-6">
        <h1 className="text-2xl font-bold" style={{ fontFamily: displayFontFamily }}>
          Tu pedido
        </h1>

        {itemCount === 0 ? (
          <div
            className="rounded-2xl p-8 text-center space-y-3"
            style={{ backgroundColor: "var(--store-surface)" }}
          >
            <p className="text-sm opacity-80">Tu carrito está vacío.</p>
            <Link
              href={`/store/${slug}`}
              className="inline-block rounded-full px-5 py-2.5 text-sm font-semibold text-white"
              style={{ backgroundColor: "var(--store-accent)" }}
            >
              Explorar catálogo
            </Link>
          </div>
        ) : (
          <>
            <CartItemList slug={slug} />
            <CheckoutForm
              slug={slug}
              store={store}
              zones={zones}
              variant="page"
              onSuccess={(code) => router.push(`/store/${slug}/pedido/${code}`)}
            />
          </>
        )}
      </div>
    </main>
  );
}
