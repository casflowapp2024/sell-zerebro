# Guía de Despliegue en Coolify — Zerebro (`sell-zerebro`)

Esta guía explica cómo desplegar el monorepo completo de **Zerebro** en un VPS con **Coolify** (solo 4 contenedores: `postgres`, `api`, `web`, `agent` — sin Chatwoot ni Redis).

## 1. Requisitos recomendados del servidor
- **VPS:** 2 vCPU / 4 GB RAM (ej. Hetzner CPX21 o similar, ~\$8–\$12 USD/mes).
- **DNS de `zerebro.com` en Cloudflare:**
  - `A` `zerebro.com` → IP de tu servidor Coolify
  - `A` `www.zerebro.com` → IP de tu servidor Coolify
  - `A` `app.zerebro.com` → IP de tu servidor Coolify
  - `A` `api.zerebro.com` → IP de tu servidor Coolify
  - `A` `shops.zerebro.com` → IP de tu servidor Coolify (target para CNAME de dominios propios)
  - `A` `*.zerebro.com` → IP de tu servidor Coolify (subdominios de tiendas `[slug].zerebro.com`)
- **Almacenamiento S3:** Bucket en **Cloudflare R2** con dominio público `cdn.zerebro.com` (\$0 de egress).

## 2. Crear el recurso en Coolify
1. En Coolify, crea un recurso nuevo tipo **Docker Compose** conectado a tu repositorio Git de `sell-zerebro`.
2. Configura **Docker Compose Location** en: `deploy/coolify/docker-compose.yml`.
3. Asigna los dominios en los servicios del Compose dentro de Coolify:
   - **`web` (puerto `3000`):** `https://zerebro.com,https://www.zerebro.com,https://app.zerebro.com,https://*.zerebro.com`
   - **`api` (puerto `8080`):** `https://api.zerebro.com`
   - **`agent` y `postgres`:** Sin dominio público (red interna de Docker únicamente).

## 3. Variables de entorno requeridas en Coolify
```env
DB_USER=zerebro
DB_PASSWORD=<genera-una-clave-segura>
DB_NAME=zerebro

JWT_SECRET=<genera-un-secreto-minimo-32-caracteres>
INTERNAL_AGENT_SECRET=<genera-un-secreto-interno-compartido>

ROOT_DOMAIN=zerebro.com
NEXT_PUBLIC_API_URL=https://api.zerebro.com
CORS_ALLOWED_ORIGINS=https://zerebro.com,https://www.zerebro.com,https://app.zerebro.com

# Cloudflare R2 (compatible con S3)
BUCKET_NAME=zerebro-media
BUCKET_REGION=auto
BUCKET_ENDPOINT=https://<account_id>.r2.cloudflarestorage.com
BUCKET_ACCESS_KEY_ID=<tu-access-key>
BUCKET_SECRET_ACCESS_KEY=<tu-secret-key>
BUCKET_PUBLIC_URL=https://cdn.zerebro.com

# Agente IA (opcional, solo si usas modo hybrid o full_ai)
OPENAI_API_KEY=<tu-api-key>
OPENAI_MODEL=gpt-4o-mini
```

## 4. Conectar Meta WhatsApp Cloud API (Directo sin Chatwoot)
1. En **Meta for Developers** → WhatsApp → Configuration → Webhook:
   - **Callback URL:** `https://api.zerebro.com/webhooks/whatsapp`
   - **Verify Token:** El mismo `webhook_verify_token` que configures en `/org/[id]/whatsapp`.
   - Suscríbete al campo `messages`.

## 5. Activar Dominios Personalizados (`www.lahornilleria.com`, etc.)
El código de Zerebro ya incluye verificación DNS (`POST /orgs/:org_id/domains/:id/verify`), resolución automática en `apps/web/src/proxy.ts` y endpoint `/internal/tls/allow`:
- **Opción recomendada (Cloudflare for SaaS):** Activa *Custom Hostnames* en Cloudflare (100 dominios gratis) con *Fallback Origin* apuntando a `shops.zerebro.com`. El cliente crea un `CNAME` hacia `shops.zerebro.com`, lo verifica desde el panel de Zerebro y Cloudflare emite el SSL automáticamente sin tocar Traefik en Coolify.
- **Opción 100% self-hosted (Caddy On-Demand TLS):** Usa `deploy/coolify/Caddyfile` apuntando a `http://api:8080/internal/tls/allow`.
