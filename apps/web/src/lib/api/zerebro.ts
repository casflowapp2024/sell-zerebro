import { apiRequest } from "./client";
import type {
  BusinessCategory,
  CatalogSheetLink,
  Coupon,
  DeliveryZone,
  Order,
  OrderStatus,
  Organization,
  PaymentStatus,
  Product,
  ProductCategory,
  StorefrontConfig,
  ThemePreset,
  User,
} from "@/types/zerebro";

export const authApi = {
  register: (body: {
    email: string;
    password: string;
    full_name: string;
    phone?: string;
  }) =>
    apiRequest<{ user: User }>("/auth/register", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  login: (body: { email: string; password: string }) =>
    apiRequest<{ user: User }>("/auth/login", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  logout: () =>
    apiRequest<{ logged_out: boolean }>("/auth/logout", {
      method: "POST",
    }),

  me: () => apiRequest<{ user: User }>("/auth/me"),
};

export const orgApi = {
  list: () => apiRequest<Organization[]>("/orgs"),

  get: (orgId: number | string) => apiRequest<Organization>(`/orgs/${orgId}`),

  create: (body: {
    name: string;
    slug: string;
    business_category: BusinessCategory;
    description?: string;
    currency?: string;
    timezone?: string;
    theme_preset?: ThemePreset;
    primary_color?: string;
    accent_color?: string;
  }) =>
    apiRequest<Organization>("/orgs", {
      method: "POST",
      body: JSON.stringify(body),
    }),

  update: (
    orgId: number | string,
    body: {
      name?: string;
      business_category?: BusinessCategory;
      description?: string;
      logo_key?: string;
      currency?: string;
      timezone?: string;
    }
  ) =>
    apiRequest<Organization>(`/orgs/${orgId}`, {
      method: "PATCH",
      body: JSON.stringify(body),
    }),

  uploadLogo: (orgId: number | string, file: File) => {
    const formData = new FormData();
    formData.append("file", file);
    return apiRequest<{ image_key: string; image_url: string }>(
      `/orgs/${orgId}/logo`,
      { method: "POST", body: formData }
    );
  },

  getStorefront: (orgId: number | string) =>
    apiRequest<StorefrontConfig>(`/orgs/${orgId}/storefront`),

  updateStorefront: (orgId: number | string, config: StorefrontConfig) =>
    apiRequest<StorefrontConfig>(`/orgs/${orgId}/storefront`, {
      method: "PUT",
      body: JSON.stringify(config),
    }),

  uploadBanner: (orgId: number | string, file: File) => {
    const formData = new FormData();
    formData.append("file", file);
    return apiRequest<{ image_key: string; image_url: string }>(
      `/orgs/${orgId}/storefront/banner`,
      { method: "POST", body: formData }
    );
  },
};

export const catalogApi = {
  listCategories: (orgId: number | string) =>
    apiRequest<ProductCategory[]>(`/orgs/${orgId}/categories`),
  createCategory: (orgId: number | string, body: ProductCategory) =>
    apiRequest<ProductCategory>(`/orgs/${orgId}/categories`, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  updateCategory: (orgId: number | string, categoryId: number, body: ProductCategory) =>
    apiRequest<ProductCategory>(`/orgs/${orgId}/categories/${categoryId}`, {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  deleteCategory: (orgId: number | string, categoryId: number) =>
    apiRequest<{ deleted: boolean }>(`/orgs/${orgId}/categories/${categoryId}`, {
      method: "DELETE",
    }),

  listProducts: (orgId: number | string, q?: string) =>
    apiRequest<Product[]>(
      `/orgs/${orgId}/products${q ? `?q=${encodeURIComponent(q)}` : ""}`
    ),
  createProduct: (orgId: number | string, body: Product) =>
    apiRequest<Product>(`/orgs/${orgId}/products`, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  updateProduct: (orgId: number | string, productId: number, body: Product) =>
    apiRequest<Product>(`/orgs/${orgId}/products/${productId}`, {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  deleteProduct: (orgId: number | string, productId: number) =>
    apiRequest<{ deleted: boolean }>(`/orgs/${orgId}/products/${productId}`, {
      method: "DELETE",
    }),
  uploadProductImage: (orgId: number | string, file: File) => {
    const formData = new FormData();
    formData.append("file", file);
    return apiRequest<{ image_key: string; image_url: string }>(
      `/orgs/${orgId}/products/image`,
      {
        method: "POST",
        body: formData,
      }
    );
  },

  previewSheet: (orgId: number | string, sheetUrl: string) =>
    apiRequest<{ rows: string[][]; row_count: number }>(`/orgs/${orgId}/catalog/sheet-preview`, {
      method: "POST",
      body: JSON.stringify({ sheet_url: sheetUrl }),
    }),
  saveSheetLink: (orgId: number | string, entity: CatalogSheetLink["entity"], sheetUrl: string) =>
    apiRequest<CatalogSheetLink>(`/orgs/${orgId}/catalog/sheet-link`, {
      method: "PUT",
      body: JSON.stringify({ entity, sheet_url: sheetUrl }),
    }),
  listSheetLinks: (orgId: number | string) =>
    apiRequest<CatalogSheetLink[]>(`/orgs/${orgId}/catalog/sheet-links`),
  deleteSheetLink: (orgId: number | string, entity: CatalogSheetLink["entity"]) =>
    apiRequest<{ deleted: boolean }>(`/orgs/${orgId}/catalog/sheet-link/${entity}`, {
      method: "DELETE",
    }),
};

export const deliveryApi = {
  listZones: (orgId: number | string) =>
    apiRequest<DeliveryZone[]>(`/orgs/${orgId}/delivery-zones`),
  createZone: (orgId: number | string, body: DeliveryZone) =>
    apiRequest<DeliveryZone>(`/orgs/${orgId}/delivery-zones`, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  updateZone: (orgId: number | string, zoneId: number, body: DeliveryZone) =>
    apiRequest<DeliveryZone>(`/orgs/${orgId}/delivery-zones/${zoneId}`, {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  deleteZone: (orgId: number | string, zoneId: number) =>
    apiRequest<{ deleted: boolean }>(`/orgs/${orgId}/delivery-zones/${zoneId}`, {
      method: "DELETE",
    }),
};

export const couponApi = {
  list: (orgId: number | string) => apiRequest<Coupon[]>(`/orgs/${orgId}/coupons`),
  create: (orgId: number | string, body: Coupon) =>
    apiRequest<Coupon>(`/orgs/${orgId}/coupons`, {
      method: "POST",
      body: JSON.stringify(body),
    }),
  update: (orgId: number | string, couponId: number, body: Coupon) =>
    apiRequest<Coupon>(`/orgs/${orgId}/coupons/${couponId}`, {
      method: "PUT",
      body: JSON.stringify(body),
    }),
  delete: (orgId: number | string, couponId: number) =>
    apiRequest<{ deleted: boolean }>(`/orgs/${orgId}/coupons/${couponId}`, {
      method: "DELETE",
    }),
};

export const ordersApi = {
  list: (orgId: number | string, status?: string) =>
    apiRequest<Order[]>(
      `/orgs/${orgId}/orders${status ? `?status=${encodeURIComponent(status)}` : ""}`
    ),
  updateStatus: (orgId: number | string, orderId: number, status: OrderStatus) =>
    apiRequest<Order>(`/orgs/${orgId}/orders/${orderId}/status`, {
      method: "PATCH",
      body: JSON.stringify({ status }),
    }),
  updatePaymentStatus: (
    orgId: number | string,
    orderId: number,
    payment_status: PaymentStatus
  ) =>
    apiRequest<Order>(`/orgs/${orgId}/orders/${orderId}/payment-status`, {
      method: "PATCH",
      body: JSON.stringify({ payment_status }),
    }),
};
