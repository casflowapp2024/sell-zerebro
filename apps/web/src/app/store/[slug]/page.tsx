import StorefrontCatalogClient from "@/components/storefront/StorefrontCatalogClient";
import type { Product, ProductCategory, PublicStorefront } from "@/types/zerebro";

type StorePageProps = {
  params: Promise<{ slug: string }>;
};

const API_URL = process.env.API_URL ?? "http://localhost:8080";

async function fetchStoreData(slug: string): Promise<{
  store: PublicStorefront | null;
  categories: ProductCategory[];
  products: Product[];
}> {
  try {
    const [storeRes, catRes] = await Promise.all([
      fetch(`${API_URL}/public/stores/${encodeURIComponent(slug)}`, { cache: "no-store" }),
      fetch(`${API_URL}/public/stores/${encodeURIComponent(slug)}/catalog`, { cache: "no-store" }),
    ]);

    if (!storeRes.ok) {
      return { store: null, categories: [], products: [] };
    }
    const storeBody = (await storeRes.json()) as { success: boolean; data?: PublicStorefront };
    const catBody = (await catRes.json().catch(() => ({}))) as {
      success?: boolean;
      data?: { categories: ProductCategory[]; products: Product[] };
    };

    return {
      store: storeBody.success && storeBody.data ? storeBody.data : null,
      categories: catBody.data?.categories ?? [],
      products: catBody.data?.products ?? [],
    };
  } catch {
    return { store: null, categories: [], products: [] };
  }
}

export default async function StorefrontPage({ params }: StorePageProps) {
  const { slug } = await params;
  const { store, categories, products } = await fetchStoreData(slug);

  if (!store) {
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

  return (
    <StorefrontCatalogClient
      store={store}
      categories={categories}
      products={products}
    />
  );
}
