import type { Metadata } from "next";
import StorefrontCatalogClient from "@/components/storefront/StorefrontCatalogClient";
import { StorefrontMaintenancePage } from "@/components/storefront/StorefrontMaintenancePage";
import type {
  DeliveryZone,
  Product,
  ProductCategory,
  PublicStorefront,
  StorefrontMaintenanceInfo,
} from "@/types/zerebro";

type StorePageProps = {
  params: Promise<{ slug: string }>;
};

const API_URL = process.env.API_URL ?? "http://localhost:8080";

type StoreData =
  | { kind: "not_found" }
  | { kind: "maintenance"; info: StorefrontMaintenanceInfo }
  | {
      kind: "published";
      store: PublicStorefront;
      categories: ProductCategory[];
      products: Product[];
      zones: DeliveryZone[];
    };

async function fetchStoreHead(
  slug: string
): Promise<
  | { kind: "not_found" }
  | { kind: "maintenance"; info: StorefrontMaintenanceInfo }
  | { kind: "published"; store: PublicStorefront }
> {
  try {
    const storeRes = await fetch(
      `${API_URL}/public/stores/${encodeURIComponent(slug)}`,
      { cache: "no-store" }
    );
    if (!storeRes.ok) return { kind: "not_found" };

    const storeBody = (await storeRes.json()) as {
      success: boolean;
      data?: (PublicStorefront & { is_published: true }) | StorefrontMaintenanceInfo;
    };
    if (!storeBody.success || !storeBody.data) return { kind: "not_found" };
    if (storeBody.data.is_published === false) {
      return { kind: "maintenance", info: storeBody.data };
    }
    return { kind: "published", store: storeBody.data };
  } catch {
    return { kind: "not_found" };
  }
}

export async function generateMetadata({
  params,
}: StorePageProps): Promise<Metadata> {
  const { slug } = await params;
  const head = await fetchStoreHead(slug);

  if (head.kind === "not_found") {
    return {
      title: "Tienda no encontrada",
      description: "No encontramos una tienda publicada en esta dirección.",
    };
  }

  if (head.kind === "maintenance") {
    const title = head.info.organization_name;
    const description = "Esta tienda se encuentra temporalmente en mantenimiento.";
    const ogImage = head.info.logo_url ?? undefined;
    return {
      title,
      description,
      icons: ogImage ? { icon: ogImage } : undefined,
      openGraph: {
        title,
        description,
        siteName: title,
        type: "website",
        images: ogImage ? [{ url: ogImage, alt: title }] : undefined,
      },
    };
  }

  const { organization: org, config } = head.store;
  const title = org.name;
  const description =
    org.description?.trim() ||
    config.hero.subheadline?.trim() ||
    config.hero.headline?.trim() ||
    `Explora el catálogo de ${org.name} y haz tu pedido en línea.`;
  const ogImage = config.hero.banner_url || org.logo_url || undefined;
  const iconUrl = org.logo_url || undefined;

  return {
    title,
    description,
    icons: iconUrl ? { icon: iconUrl } : undefined,
    openGraph: {
      title,
      description,
      siteName: org.name,
      type: "website",
      images: ogImage ? [{ url: ogImage, alt: org.name }] : undefined,
    },
    twitter: {
      card: ogImage ? "summary_large_image" : "summary",
      title,
      description,
      images: ogImage ? [ogImage] : undefined,
    },
  };
}

async function fetchStoreData(slug: string): Promise<StoreData> {
  try {
    const storeRes = await fetch(`${API_URL}/public/stores/${encodeURIComponent(slug)}`, {
      cache: "no-store",
    });
    if (!storeRes.ok) return { kind: "not_found" };

    const storeBody = (await storeRes.json()) as {
      success: boolean;
      data?: (PublicStorefront & { is_published: true }) | StorefrontMaintenanceInfo;
    };
    if (!storeBody.success || !storeBody.data) return { kind: "not_found" };

    if (storeBody.data.is_published === false) {
      return { kind: "maintenance", info: storeBody.data };
    }

    // Only fetch catalog/zones once we know the store is actually published — an
    // unpublished store's catalog endpoint now rejects these the same way.
    const [catRes, zonesRes] = await Promise.all([
      fetch(`${API_URL}/public/stores/${encodeURIComponent(slug)}/catalog`, { cache: "no-store" }),
      fetch(`${API_URL}/public/stores/${encodeURIComponent(slug)}/delivery-zones`, {
        cache: "no-store",
      }),
    ]);
    const catBody = (await catRes.json().catch(() => ({}))) as {
      success?: boolean;
      data?: { categories: ProductCategory[]; products: Product[] };
    };
    // Zones power the cart sheet's delivery picker; a failure here shouldn't take
    // down the whole storefront, so it degrades to an empty list instead of a 404.
    const zonesBody = (await zonesRes.json().catch(() => ({}))) as {
      success?: boolean;
      data?: DeliveryZone[];
    };

    return {
      kind: "published",
      store: storeBody.data,
      categories: catBody.data?.categories ?? [],
      products: catBody.data?.products ?? [],
      zones: zonesBody.data ?? [],
    };
  } catch {
    return { kind: "not_found" };
  }
}

export default async function StorefrontPage({ params }: StorePageProps) {
  const { slug } = await params;
  const data = await fetchStoreData(slug);

  if (data.kind === "not_found") {
    return (
      <main className="min-h-screen flex flex-col items-center justify-center px-6 py-20 text-center">
        <p className="text-xs font-semibold uppercase tracking-widest opacity-60">Zerebro</p>
        <h1 className="mt-2 text-2xl font-bold">Tienda no encontrada</h1>
        <p className="mt-2 max-w-md text-sm opacity-75">
          No encontramos una tienda publicada con la dirección <span className="font-mono">{slug}</span>.
        </p>
      </main>
    );
  }

  if (data.kind === "maintenance") {
    return <StorefrontMaintenancePage info={data.info} />;
  }

  return (
    <StorefrontCatalogClient
      store={data.store}
      categories={data.categories}
      products={data.products}
      zones={data.zones}
    />
  );
}
