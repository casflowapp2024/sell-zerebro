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
