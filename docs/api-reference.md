# Referencia de APIs — Zerebro (`apps/api` y `apps/agent`)

Todas las respuestas de `apps/api` usan el sobre estándar:
```json
{ "success": true, "data": { ... } }
```
o en error:
```json
{ "success": false, "error": "mensaje de error de dominio" }
```

---

## 1. Salud y Autenticación (`/health`, `/auth/*`)

| Método | Ruta | Auth | Descripción |
| :--- | :--- | :--- | :--- |
| `GET` | `/health` | Pública | Healthcheck (`{"status":"ok","service":"zerebro-api"}`). |
| `POST` | `/auth/register` | Pública | Crea usuario (`Argon2id`) y emite cookies `HttpOnly` (`zerebro_access_token`, `zerebro_refresh_token`). |
| `POST` | `/auth/login` | Pública | Inicia sesión y crea registro en `auth_sessions`. |
| `POST` | `/auth/refresh` | Cookie Refresh | Rota el refresh token y renueva el access JWT. |
| `POST` | `/auth/logout` | Cookie Refresh | Revoca la sesión en Postgres y limpia cookies. |
| `GET` | `/auth/me` | JWT / Cookie | Devuelve el usuario autenticado actual. |

---

## 2. Organizaciones, Diseño y Dominios (`/orgs/*`)

Todas las rutas bajo `/orgs/:org_id/*` validan pertenencia mediante `RequireOrgMember` (y `RequireOrgAdmin` en escrituras). `org_id` siempre se lee del contexto, nunca del body.

| Método | Ruta | Descripción |
| :--- | :--- | :--- |
| `POST` | `/orgs` | Crea organización + membresía `owner` + `storefront_config` inicial + marca onboarding completo (en transacción). |
| `GET` | `/orgs` | Lista organizaciones a las que pertenece el usuario. |
| `GET` | `/orgs/:org_id` | Obtiene detalle de una organización. |
| `PATCH` | `/orgs/:org_id` | Actualiza nombre, categoría, descripción, moneda o zona horaria. |
| `GET` | `/orgs/:org_id/storefront` | Obtiene `StorefrontConfig`. |
| `PUT` | `/orgs/:org_id/storefront` | Actualiza colores, hero, horarios, modos de entrega y métodos de pago. |
| `GET` | `/orgs/:org_id/domains` | Lista dominios personalizados de la tienda. |
| `POST` | `/orgs/:org_id/domains` | Registra un dominio propio y genera `verification_token`. |
| `POST` | `/orgs/:org_id/domains/:domain_id/verify` | Ejecuta verificación DNS real (`CNAME` a `shops.<ROOT_DOMAIN>` o `TXT` en `_zerebro.<domain>`). |
| `DELETE` | `/orgs/:org_id/domains/:domain_id` | Elimina un dominio personalizado. |

---

## 3. Catálogo, Zonas de Domicilio y Pedidos Admin (`/orgs/:org_id/*`)

| Método | Ruta | Descripción |
| :--- | :--- | :--- |
| `GET / POST` | `/orgs/:org_id/categories` | Lista o crea categorías de productos. |
| `PUT / DELETE` | `/orgs/:org_id/categories/:category_id` | Edita o elimina (soft-delete) una categoría. |
| `GET / POST` | `/orgs/:org_id/products` | Lista (`?q=`, `?category_id=`) o crea producto con variantes, stock y grupos de adiciones. |
| `GET / PUT / DELETE` | `/orgs/:org_id/products/:product_id` | Detalle, actualización transaccional o soft-delete de producto. |
| `GET / POST` | `/orgs/:org_id/delivery-zones` | Lista o crea zonas/barrios de domicilio con sus alias. |
| `PUT / DELETE` | `/orgs/:org_id/delivery-zones/:zone_id` | Actualiza o elimina una zona de domicilio. |
| `GET` | `/orgs/:org_id/orders` | Lista últimos 100 pedidos (`?status=` opcional). |
| `PATCH` | `/orgs/:org_id/orders/:order_id/status` | Cambia estado operativo (`pending` → `preparing` → `ready` → `completed` / `cancelled`). |
| `PATCH` | `/orgs/:org_id/orders/:order_id/payment-status` | Aprueba o rechaza pagos/comprobantes (`paid`, `rejected`, etc.). |

---

## 4. WhatsApp Business Nativo y Webhooks

| Método | Ruta | Auth | Descripción |
| :--- | :--- | :--- | :--- |
| `GET / PUT` | `/orgs/:org_id/whatsapp/channel` | Admin | Consulta o guarda credenciales Meta Cloud API y modo (`off`, `rules_only`, `hybrid`, `full_ai`). |
| `GET / POST` | `/orgs/:org_id/whatsapp/rules` | Admin | Lista o crea reglas determinísticas (costo IA 0). |
| `DELETE` | `/orgs/:org_id/whatsapp/rules/:rule_id` | Admin | Elimina una regla automática. |
| `GET` | `/orgs/:org_id/whatsapp/conversations` | Miembro | Lista conversaciones de la bandeja de chat. |
| `GET / POST` | `/orgs/:org_id/whatsapp/conversations/:conv_id/messages` | Miembro | Lista mensajes o envía respuesta manual (activa control humano automáticamente). |
| `PATCH` | `/orgs/:org_id/whatsapp/conversations/:conv_id/takeover` | Miembro | Activa o desactiva `is_human_takeover` (pausa o reactiva el bot). |
| `GET` | `/webhooks/whatsapp` | Verify Token | Verificación inicial del webhook de Meta (`hub.challenge`). |
| `POST` | `/webhooks/whatsapp` | Meta Webhook | Recibe mensajes entrantes, guarda en Postgres, evalúa reglas y despacha al agente IA si corresponde. |

---

## 5. Storefront Público (`/public/*`)

Endpoints sin autenticación consumidos por `apps/web/src/app/store/[slug]/*` y por las herramientas de `apps/agent`:

| Método | Ruta | Descripción |
| :--- | :--- | :--- |
| `GET` | `/public/stores/:slug` | Devuelve organización, `StorefrontConfig` y `is_open_now`. |
| `GET` | `/public/stores/:slug/catalog` | Categorías y productos activos (`?q=` para búsqueda). |
| `GET` | `/public/stores/:slug/products/:product_slug` | Ficha detallada de un producto. |
| `GET` | `/public/stores/:slug/delivery-zones` | Barrios activos y tarifas de domicilio. |
| `POST` | `/public/stores/:slug/orders/quote` | Cotización autoritativa en servidor (promos, adiciones, envío y recargo Wompi). |
| `POST` | `/public/stores/:slug/orders` | Crea pedido validando mínimos y reglas, devuelve `public_code`. |
| `GET` | `/public/orders/:code` | Consulta estado en vivo del pedido por código (`ZRB-...`). |

---

## 6. Rutas Internas y Servicio de Agente IA (`apps/agent`)

| Servicio | Método | Ruta | Auth | Descripción |
| :--- | :--- | :--- | :--- | :--- |
| `apps/api` | `GET` | `/internal/domains/resolve?host=` | `X-Internal-Secret` | Resuelve un dominio propio activo a su `slug` para `apps/web/src/proxy.ts`. |
| `apps/api` | `GET` | `/internal/tls/allow?domain=` | Red interna | Valida si un dominio propio tiene permiso para emitir SSL (Caddy On-Demand TLS). |
| `apps/agent` | `GET` | `/health` | Interna | Healthcheck del servicio LangGraph. |
| `apps/agent` | `POST` | `/v1/chat` | `X-Internal-Secret` | Ejecuta un turno del agente comercial con memoria en PostgreSQL y devuelve `{ reply, handoff_to_human }`. |
