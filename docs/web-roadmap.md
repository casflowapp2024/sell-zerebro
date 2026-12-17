# Plan y Roadmap de Mejoras Web — Zerebro (`sell-zerebro`)

Este documento recopila las mejoras realizadas en la rama `feat/web-product-price-input` y un plan priorizado de próximos pasos basado en capacidades ya existentes en el backend Go (`apps/api`) y oportunidades de UX en `apps/web`.

---

## 1. Completado en esta iteración

- **Inputs numéricos sin cero a la izquierda (`NumericInput`)**:
  - `apps/web/src/components/ui/NumericInput.tsx` y `apps/web/src/app/(dashboard)/org/[orgId]/catalog/page.tsx` para precio y stock de variantes.
- **Carga y visualización de imágenes de productos**:
  - Endpoint `POST /orgs/:org_id/products/image` en `apps/api` (`CatalogHandler.UploadProductImage`, `CatalogService.UploadProductImage`, `s3.Client.PutObject`, `domain.PrepareProductImageUpload`).
  - Selector con vista previa, carga y eliminación en el editor de productos, miniaturas en la tabla de catálogo y renderizado de `image_url` en `apps/web/src/components/storefront/StorefrontCatalogClient.tsx`.
- **Importación, exportación y plantillas Excel (`.xlsx`) / CSV**:
  - `apps/web/src/lib/import-export/spreadsheet.ts` y `apps/web/src/components/catalog/CatalogImportExportModal.tsx` para **Productos**, **Categorías** y **Domicilios** (con guía paso a paso, referencia de columnas, plantillas descargables, exportación de registros guardados y validación por fila).
- **Personalización de tipografía por tienda**:
  - `apps/web/src/lib/fonts/storefrontFonts.ts` con fuentes optimizadas vía `next/font/google`, combinaciones sugeridas y selectores independientes en `apps/web/src/app/(dashboard)/org/[orgId]/storefront/page.tsx`, aplicados en la vista previa, el catálogo público y el checkout.

---

## 2. Próximas funcionalidades recomendadas (Backend ya preparado)

### Fase 1 — Completar capacidades de Catálogo y Tienda ya soportadas en `apps/api`

1. **Editor de grupos de adiciones (`modifier_groups`) en el modal de producto**
   - **Estado actual:** `CatalogHandler`, `CatalogService` y `StorefrontCatalogClient.tsx` ya soportan `modifier_groups` (`min_select`, `max_select`, `is_required`, `modifiers[].price_delta`), pero `apps/web/src/app/(dashboard)/org/[orgId]/catalog/page.tsx` inicializa `modifier_groups: []` sin UI de edición.
   - **Objetivo:** Permitir crear, ordenar y editar grupos de adiciones y sus opciones desde el modal de producto.

2. **Editor de promociones por producto (`promotion`)**
   - **Estado actual:** `domain.ProductPromotion` en `apps/api/internal/core/domain/catalog.go` ya calcula descuentos porcentuales o fijos, permanentes o programados por días/meses, mientras `catalog/page.tsx` fija `enabled: false`.
   - **Objetivo:** Agregar controles de promoción en el modal de producto y mostrar badges/precios tachados en `StorefrontCatalogClient.tsx`.

3. **Horarios, redes sociales y estado de publicación en el diseñador de tienda**
   - **Estado actual:** `StorefrontConfig` en `apps/api/internal/core/domain/storefront.go` ya incluye `business_hours` (usado para calcular `is_open_now`), `social_links` y `is_published`, pero `apps/web/src/app/(dashboard)/org/[orgId]/storefront/page.tsx` aún no expone estos campos.
   - **Objetivo:** Añadir secciones para horarios por día de la semana, enlaces de WhatsApp/Instagram/Facebook/TikTok y toggle de tienda publicada/en mantenimiento.

4. **Carga de logo de organización y banner de portada**
   - **Estado actual:** `Organization.logo_key` y `StorefrontHero.banner_key` existen en `apps/web/src/types/zerebro.ts` y el almacenamiento S3 ya está conectado en `apps/api/internal/adapter/storage/s3/s3.go`.
   - **Objetivo:** Reutilizar el flujo de carga de imágenes S3 para subir logo y banner desde el diseñador de tienda y mostrarlos en el storefront público.

---

### Fase 2 — Mejoras de UX para comercios y compradores

5. **Edición en línea de Categorías y Zonas de domicilio**
   - **Estado actual:** `catalogApi.updateCategory` y `deliveryApi.updateZone` ya están disponibles en `apps/web/src/lib/api/zerebro.ts`, pero la tabla/lista en `catalog/page.tsx` solo ofrece crear y eliminar.
   - **Objetivo:** Añadir botón **Editar** en categorías y domicilios (incluyendo `min_order_amount`, `free_shipping_threshold` y `estimated_minutes`).

6. **Subida de imagen de comprobante de transferencia en checkout**
   - **Estado actual:** `domain.Order` y `order.go` soportan `PaymentProofKey` (`payment_proof_key`), mientras `apps/web/src/app/store/[slug]/checkout/page.tsx` actualmente pide una referencia de texto.
   - **Objetivo:** Permitir subir captura del comprobante (Nequi/Bancolombia) al confirmar el pedido y mostrarlo en `apps/web/src/app/(dashboard)/org/[orgId]/orders/page.tsx`.

7. **Mejoras de exploración en el storefront público**
   - **Objetivo:** Permitir abrir la ficha de detalle al tocar cualquier tarjeta de producto (no solo el botón `+`), mostrar etiquetas de promoción activa y ofrecer un botón para limpiar filtros/búsqueda rápidamente.

---

### Fase 3 — Calidad y pruebas automatizadas (`apps/web`)

8. **Suite de pruebas unitarias y E2E en `apps/web`**
   - **Estado actual:** `apps/web/package.json` cuenta con `dev`, `build`, `start` y `lint`, sin runner de pruebas configurado.
   - **Objetivo:** Configurar Vitest para utilidades puras (`spreadsheet.ts`, `NumericInput.tsx`, `storefrontFonts.ts`) y Playwright para flujos críticos (creación de producto con imagen, importación CSV/Excel, diseño de tienda y checkout).
