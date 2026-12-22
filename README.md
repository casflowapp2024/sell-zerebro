# Zerebro (`sell-zerebro`)

Plataforma SaaS multi-tenant de **tiendas online configurables (storefront)** + **automatización de ventas por WhatsApp Business (reglas determinísticas + agente de IA)** para restaurantes, panaderías, domicilios, retail y productos digitales.

Diseñada para operar con **infraestructura mínima y alto margen** sobre **Coolify**: solo 4 servicios (`PostgreSQL 16`, `Go API`, `Next.js 16` y `Python LangGraph Agent`), **sin AWS Cognito, sin Chatwoot y sin Redis**.

---

## Mapa rápido de documentación (Humanos y Agentes IA)

| Documento | Contenido |
| :--- | :--- |
| [AGENTS.md](AGENTS.md) | Reglas estrictas de arquitectura y convenciones de código para agentes de IA y desarrolladores. |
| [docs/architecture.md](docs/architecture.md) | Arquitectura end-to-end, enrutamiento multi-tenant, hexagonal en Go, motor de reglas WhatsApp y flujo IA. |
| [docs/database-schema.md](docs/database-schema.md) | Diagrama ER y referencia completa de todas las tablas (`000001`–`000007`). |
| [docs/api-reference.md](docs/api-reference.md) | Mapa de todos los endpoints HTTP, autenticación, webhooks de Meta e integración interna `api ↔ agent`. |
| [docs/coolify-deployment.md](docs/coolify-deployment.md) | Guía paso a paso para desplegar en producción sobre Coolify (4 recursos independientes + *Network aliases* + dominios propios). |
| [docs/plan-features-2026.md](docs/plan-features-2026.md) | **Plan maestro** de las nuevas funcionalidades: qué ya existe, orden de ejecución, dependencias y convenciones transversales. |

### Planes de funcionalidades en curso

| Plan | Funcionalidades que cubre |
| :--- | :--- |
| [Plan 01](docs/plan-01-disponibilidad-horarios-pedidos-programados.md) | Botón de disponible/agotado, horarios de atención configurables, tienda cerrada con pedidos programados. |
| [Plan 02](docs/plan-02-carrito-deslizable.md) | Carrito deslizable que se minimiza y maximiza sin cambiar de página. |
| [Plan 03](docs/plan-03-marca-y-layout.md) | Subida de logo y portada, y secciones de la tienda reordenables y redimensionables. |
| [Plan 04](docs/plan-04-motor-de-promociones.md) | Descuentos por producto, envío gratis, cupones y combos/2x1. |
| [Plan 05](docs/plan-05-google-sheets.md) | Enlace directo del catálogo con una hoja de Google. |
| [Plan 06](docs/plan-06-adiciones-ajustes-y-calidad.md) | Editor de grupos de adiciones, redes sociales, publicación, edición en línea de categorías y zonas, comprobante como imagen, navegación de la tienda, Vitest e integración continua. |

---

## Estructura del Monorepo

```text
sell-zerebro/
├── apps/
│   ├── api/            # Backend Go 1.26 (Gin + pgx/v5 + Squirrel + Argon2id/JWT + S3/R2 + Meta Cloud API)
│   ├── web/            # Frontend Next.js 16 + React 19 + Tailwind v4 + Zustand (Multi-tenant SSR/CSR)
│   └── agent/          # Agente IA Python 3.12 + FastAPI + LangGraph (Checkpointer en PostgreSQL, sin Redis)
├── deploy/
│   ├── local/          # docker-compose.yml local (PostgreSQL 16 + MinIO)
│   └── coolify/        # docker-compose.yml opcional y Caddyfile para TLS On-Demand
├── docs/               # Documentación técnica y operativa
├── AGENTS.md           # Reglas arquitectónicas no negociables
└── Makefile            # Comandos unificados de desarrollo y build
```

---

## Capacidades principales

1. **Multi-Tenancy y Marca Propia:**
   - Autenticación nativa (`Argon2id` + `JWT` en cookies `HttpOnly` + sesiones revocables en Postgres).
   - Cada negocio tiene su subdominio (`{slug}.zerebro.app`) y soporte para **dominios personalizados** (`www.tunegocio.com`) con verificación DNS (`CNAME` / `TXT`) y resolución automática en `apps/web/src/proxy.ts`.
   - Editor visual en vivo (`StorefrontConfig`): paleta de colores por variables CSS, portada con divisor en onda/recto, horarios de atención, modos de entrega (domicilio, recoger, digital, programado) y reglas de pago (transferencia con comprobante, efectivo, Wompi con `%` de recargo configurable).
2. **Motor de Catálogo y Pedidos:**
   - Categorías, productos físicos y **digitales**, variantes con precios e inventario opcional (`track_inventory`), productos **mitad-y-mitad**, promociones permanentes o programadas, grupos de modificadores/adiciones y zonas de domicilio con matching difuso de barrios (`delivery_zone_aliases`).
   - Storefront público de alta conversión (`/store/[slug]`, `/checkout`, `/pedido/[code]`) y tablero operativo **Kanban** de cocina/despacho en `/org/[orgId]/orders`.
3. **WhatsApp Business Directo (sin Chatwoot) + Agente IA Híbrido:**
   - Webhooks directos con **Meta WhatsApp Cloud API** y bandeja de chat propia con toma de control humano.
   - **Motor de reglas determinísticas** (fuera de horario, bienvenida con link a la tienda, palabras clave, escalamiento a humano) con **costo IA = 0 USD**.
   - **Agente IA LangGraph** (`apps/agent`) solo cuando el canal está en modo `hybrid` (responde dudas y envía link de tienda) o `full_ai` (cotiza y toma pedidos completos), persistiendo la memoria conversacional en PostgreSQL (`AsyncPostgresSaver`).

---

## Inicio rápido en local

### Requisitos
- Go `1.26+`
- Node.js `22+`
- Python `3.12+` + `uv` (solo si corres `apps/agent` localmente)
- Docker Desktop (para PostgreSQL 16 + MinIO local)

### Pasos
```bash
# 1. Levantar PostgreSQL 16 + MinIO local (auto-crea bucket zerebro-media)
make local-up

# 2. Configurar variables de entorno locales
cp apps/api/.env.example apps/api/.env
cp apps/web/.env.example apps/web/.env.local
cp apps/agent/.env.example apps/agent/.env

# 3. Correr backend Go (aplica migraciones 000001..000007 automáticamente en :8080)
make dev-api

# 4. En otra terminal, correr frontend Next.js en :3000
make dev-web

# 5. (Opcional) Correr agente IA en :8000
make dev-agent
```

### Verificación y tests
```bash
make test-api   # Ejecuta tests unitarios de dominio en Go
make lint-web   # Ejecuta ESLint 9 + reglas de React 19
make build      # Compila apps/api y apps/web
```
