# Guía de Despliegue en Coolify — Zerebro (`sell-zerebro`)

Esta guía documenta la arquitectura recomendada y probada en producción sobre **Coolify**: **4 recursos independientes** (1 base de datos PostgreSQL 16 + 3 aplicaciones conectadas al mismo monorepo con *Watch Paths* y *Network aliases*), sin Chatwoot ni Redis.

---

## 1. Requisitos de servidor y DNS
- **VPS recomendado:** 2 vCPU / 4 GB RAM (ej. Hetzner CPX21 o similar).
- **Registros DNS** (ej. para `zerebro.app` en Cloudflare):
  - `A` `zerebro.app` → IP de tu servidor Coolify
  - `A` `www.zerebro.app` → IP de tu servidor Coolify
  - `A` `app.zerebro.app` → IP de tu servidor Coolify
  - `A` `apisell.zerebro.app` (o `api.zerebro.app`) → IP de tu servidor Coolify
  - `A` `shops.zerebro.app` → IP de tu servidor Coolify (target `CNAME` para dominios propios)
  - `A` `*.zerebro.app` → IP de tu servidor Coolify (subdominios de tiendas `[slug].zerebro.app`)
- **Almacenamiento S3:** Bucket en **Cloudflare R2** con dominio público `cdn.zerebro.app` (0 USD de egress).

---

## 2. Topología de los 4 Recursos en Coolify

Crea los 4 recursos dentro del mismo servidor/proyecto en Coolify (todos quedan en la red Docker `coolify`):

| Recurso | Tipo en Coolify | Base Directory | Watch Paths | Puerto | Network Alias (`Edit Networking`) | Dominio(s) |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **`zerebro-db`** | Database (PostgreSQL 16) | — | — | `5432` | *(hostname interno de Coolify)* | *(sin dominio público)* |
| **`api-sell-zerebro`** | Application (`Dockerfile`) | `/apps/api` | `apps/api/**` | `8080` | `api-sell-zerebro` | `https://apisell.zerebro.app` |
| **`sell-zerebro-web`** | Application (`Dockerfile`) | `/apps/web` | `apps/web/**` | `3000` | `sell-zerebro-web` | `https://zerebro.app,https://www.zerebro.app,https://app.zerebro.app,https://*.zerebro.app` |
| **`agent-sell-zerebro`** | Application (`Dockerfile`) | `/apps/agent` | `apps/agent/**` | `8000` | `agent-sell-zerebro` | *(sin dominio público)* |

> **Importante sobre *Network aliases*:** Nunca uses el *Internal hostname* con timestamp (`xxxx-20261206T023103`) en tus variables de entorno, ya que cambia en cada redeploy. Configura siempre un **Network alias** fijo desde *Access → Edit Networking*.

---

## 3. Variables de Entorno por Servicio

### `api-sell-zerebro`
```env
APP_ENV=production
HTTP_PORT=8080
ROOT_DOMAIN=zerebro.app

# Datos internos de zerebro-db en Coolify
DB_HOST=<hostname-interno-de-zerebro-db>
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=<password-de-zerebro-db>
DB_NAME=postgres
DB_SSL_MODE=disable

# Seguridad (usa secretos aleatorios de 32+ caracteres)
JWT_SECRET=<secreto-jwt>
INTERNAL_AGENT_SECRET=<secreto-interno-compartido>

# Comunicación interna por Network alias
AGENT_SERVICE_URL=http://agent-sell-zerebro:8000
CORS_ALLOWED_ORIGINS=https://zerebro.app,https://www.zerebro.app,https://app.zerebro.app

# Opcional: Cloudflare R2 para fotos de productos y comprobantes
BUCKET_NAME=zerebro-media
BUCKET_REGION=auto
BUCKET_ENDPOINT=https://<account_id>.r2.cloudflarestorage.com
BUCKET_ACCESS_KEY_ID=<tu-access-key>
BUCKET_SECRET_ACCESS_KEY=<tu-secret-key>
BUCKET_PUBLIC_URL=https://cdn.zerebro.app
```

**Regla de ciclo de vida para comprobantes huérfanos.** El endpoint público de carga de
comprobantes de pago (`POST /public/stores/:slug/payment-proof`) sube la imagen antes de que
exista el pedido, para que el comprador pueda confirmar que su comprobante se recibió antes de
enviar el formulario. Si abandona el checkout después de subir la imagen, esa clave queda en el
bucket sin ningún pedido que la referencie, y el sistema no tiene un ejecutor de trabajos
programados que la limpie. En el panel de Cloudflare R2, configura una regla de ciclo de vida
sobre el prefijo `orgs/*/payment-proofs/` que elimine objetos con más de 30 días de antigüedad.
Un comprobante que sí quedó adjunto a un pedido ya fue leído por el comercio mucho antes de ese
plazo, así que la regla solo afecta a los huérfanos reales.

### `sell-zerebro-web`
> **Importante:** Marca `API_URL`, `NEXT_PUBLIC_ROOT_DOMAIN` y `NEXT_PUBLIC_API_URL` como **Available at Buildtime** en Coolify porque Next.js evalúa `next.config.ts` (`rewrites`) durante `next build`.

```env
API_URL=http://api-sell-zerebro:8080
NEXT_PUBLIC_ROOT_DOMAIN=zerebro.app
NEXT_PUBLIC_API_URL=https://apisell.zerebro.app
INTERNAL_API_SECRET=<mismo-valor-de-INTERNAL_AGENT_SECRET>
```

### `agent-sell-zerebro`
```env
APP_ENV=production
DATABASE_URL=postgres://postgres:<password>@<hostname-interno-de-zerebro-db>:5432/postgres
ZEREBRO_API_URL=http://api-sell-zerebro:8080
INTERNAL_AGENT_SECRET=<mismo-valor-de-INTERNAL_AGENT_SECRET>
OPENAI_API_KEY=<tu-api-key-openai>
OPENAI_MODEL=gpt-4o-mini
```

---

## 4. Conectar Meta WhatsApp Cloud API (Directo)
1. En **Meta for Developers** → WhatsApp → Configuration → Webhook:
   - **Callback URL:** `https://apisell.zerebro.app/webhooks/whatsapp`
   - **Verify Token:** El mismo token configurado en `/org/[orgId]/whatsapp`.
   - Suscríbete al campo `messages`.

---

## 5. Dominios Personalizados (`www.tunegocio.com`)
Zerebro ya incluye alta/verificación DNS en `/org/[orgId]/domains`, resolución automática en `apps/web/src/proxy.ts` y endpoint `/internal/tls/allow`:
- **Opción recomendada (Cloudflare for SaaS):** Activa *Custom Hostnames* en Cloudflare (100 dominios gratis) con *Fallback Origin* apuntando a `shops.zerebro.app`. El cliente crea un `CNAME` hacia `shops.zerebro.app`, verifica desde el panel de Zerebro y Cloudflare emite el SSL automáticamente.
- **Opción self-hosted:** Usa [deploy/coolify/Caddyfile](../deploy/coolify/Caddyfile) apuntando a `http://api-sell-zerebro:8080/internal/tls/allow`.
