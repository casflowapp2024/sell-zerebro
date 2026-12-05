# AGENTS.md — Zerebro (`sell-zerebro`)

Guía de arquitectura y reglas estrictas para el monorepo de **Zerebro** (`zerebro.com`), plataforma SaaS de tiendas configurables (storefront/marketplace) + automatización de WhatsApp Business (reglas + agente IA) para restaurantes, panaderías, retail y productos digitales.

## Estructura del Monorepo

- `apps/api/` — Go 1.25+ REST + WebSockets API (Gin + `pgx/v5` + `Masterminds/squirrel` + `river` + S3/R2) con arquitectura hexagonal estricta.
- `apps/web/` — Next.js 16 + React 19 + Tailwind v4 + Zustand (`output: 'standalone'`), multi-tenant por `Host` (`zerebro.com`, `app.zerebro.com`, `[slug].zerebro.com` y dominios personalizados).
- `apps/agent/` — Python 3.12+ FastAPI + LangGraph 1.x (exclusivo para ventas/info/estado de pedidos, persistencia en PostgreSQL sin Redis).
- `deploy/local/` — `docker-compose.yml` para desarrollo local (PostgreSQL 16 + MinIO/S3 local).
- `deploy/coolify/` — `docker-compose.yml` de producción y `Caddyfile` opcional para TLS On-Demand.
- `docs/` — Documentación viva de arquitectura, esquema de base de datos y despliegue en Coolify.

## Comandos comunes

Desde la raíz (`Makefile`):
- `make local-up` / `make local-down` — Levanta/detiene Postgres 16 + MinIO local.
- `make dev-api` — Ejecuta el backend Go en `:8080`.
- `make dev-web` — Ejecuta Next.js en `:3000`.
- `make dev-agent` — Ejecuta el servicio LangGraph en `:8000`.
- `make build` — Compila `apps/api` y `apps/web`.

## Reglas no negociables — Backend Go (`apps/api`)

1. **Variables de entorno:** Todas las llamadas a `os.Getenv()` viven **exclusivamente** en `apps/api/internal/adapter/config/config.go`. Nunca leas `os.Getenv()` desde otro paquete.
2. **Constantes:** Todas las constantes nombradas viven en `apps/api/internal/enums/`. No declares `const` sueltos en `domain/`, `service/`, `handler/` o `adapter/`.
3. **Domain es dueño de TODA la lógica (`internal/core/domain/`):**
   - Validaciones de invariantes de negocio, cálculos de precios/promociones/mitad-y-mitad/modificadores, matching de barrios, transiciones de estado y transformaciones viven en métodos sobre tipos de `domain/`.
   - `domain/` nunca importa `adapter/`, `port/` ni paquetes de I/O. Solo `enums`, `utils` y stdlib.
   - Los errores de negocio son sentinel errors en `internal/core/domain/errors.go`, mapeados a HTTP exclusivamente en `internal/mappers/error_status.go`.
4. **Services son orquestadores puros (`internal/core/service/`):**
   - Un servicio por agregado. Solo llaman repositorios (`port.*`), otros servicios (`port.*`), `txManager.WithTransaction` y métodos de dominio. Sin lógica condicional de negocio.
   - Llamadas externas (Meta WhatsApp Cloud API, Wompi, Cloudflare R2, correo) ocurren **fuera** de transacciones SQL.
5. **Handlers reciben exactamente un servicio (`internal/adapter/handler/http/`):**
   - Un handler por agregado; constructor recibe como máximo un `port.XService`.
   - Validación de forma/presencia con tags `binding:"..."` de Gin.
   - `org_id` siempre proviene del contexto resuelto por middleware, nunca del body.
6. **Composition root único:** Todo el cableado ocurre en `apps/api/internal/adapter/server/injector.go`.
7. **Module path:** `zerebro`.

## Reglas — Frontend (`apps/web`)

- Enrutamiento multi-tenant centralizado en `src/proxy.ts` (`zerebro.com` → marketing, `app.zerebro.com` → dashboard/auth, `[slug].zerebro.com` y custom domains → `/store/[slug]/*`).
- Storefront público tematizable vía variables CSS (`--store-primary`, `--store-accent`, `--store-bg`, `--store-surface`, `--store-ink`) derivadas de `StorefrontConfig`.
- Consultar `node_modules/next/dist/docs/` ante dudas de Next.js 16 (especialmente `proxy.ts`, caching y App Router).

## Reglas — Agente IA (`apps/agent`)

- Sin Redis: los checkpoints de LangGraph viven en PostgreSQL (`AsyncPostgresSaver`) y el debounce/encolamiento vive en Go con `River`.
- Toda comunicación `apps/api` ↔ `apps/agent` ocurre por red interna autenticada con `X-Internal-Secret`.
