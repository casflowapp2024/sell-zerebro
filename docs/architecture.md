# Arquitectura del Sistema — Zerebro (`sell-zerebro`)

Este documento describe cómo interactúan todos los servicios del monorepo, por qué se tomaron las decisiones técnicas clave y dónde vive cada responsabilidad para que cualquier humano o agente de IA pueda navegar y extender el sistema sin romper invariantes.

---

## 1. Diagrama de Arquitectura End-to-End

```mermaid
flowchart LR
    subgraph Clients["Usuarios"]
        CustomerWeb["Cliente Web (Storefront)"]
        CustomerWA["Cliente WhatsApp"]
        Merchant["Comercio (Dashboard)"]
    end

    subgraph Edge["Proxy / SSL (Coolify Traefik)"]
        Traefik["Traefik / Cloudflare"]
    end

    subgraph Network["Red interna Docker (coolify)"]
        Web["sell-zerebro-web (Next.js 16 :3000)"]
        API["api-sell-zerebro (Go 1.26 :8080)"]
        Agent["agent-sell-zerebro (Python LangGraph :8000)"]
        DB[("zerebro-db (PostgreSQL 16 :5432)")]
    end

    subgraph External["Servicios Externos"]
        R2[("Cloudflare R2 / S3")]
        Meta["Meta WhatsApp Cloud API"]
        OpenAI["OpenAI API"]
    end

    CustomerWeb --> Traefik
    Merchant --> Traefik
    Traefik --> Web
    Traefik --> API

    Web -->|"Rewrite /api/* + SSR"| API
    API --> DB
    API --> R2

    CustomerWA <--> Meta
    Meta -->|"POST /webhooks/whatsapp"| API
    API -->|"POST /v1/chat (X-Internal-Secret)"| Agent
    Agent -->|"Tools HTTP"| API
    Agent -->|"AsyncPostgresSaver"| DB
    Agent --> OpenAI
```

---

## 2. Decisiones Arquitectónicas Clave (y qué eliminamos)

| Decisión | Enfoque en Zerebro | Por qué |
| :--- | :--- | :--- |
| **Sin AWS Cognito** | Auth nativo en Go (`Argon2id` + `JWT HS256` en cookies `HttpOnly` + `auth_sessions`). | Costo cero por usuario, sin latencia ni lock-in de AWS. |
| **Sin Chatwoot** | Conexión directa a **Meta WhatsApp Cloud API** + tablas `conversations`/`messages` propias. | Elimina 4 contenedores pesados (Rails, Sidekiq, Postgres y Redis extra) y bugs de sincronización. |
| **Sin Redis Stack** | PostgreSQL 16 único para datos de negocio y checkpoints de LangGraph (`AsyncPostgresSaver`). | Reduce complejidad operativa y RAM en Coolify; un solo backup cubre todo. |
| **Reglas primero, IA después** | Motor determinístico en `domain/whatsapp.go` antes de invocar LLM. | Mantiene costo de IA en `0 USD` para horarios, saludos, menús y palabras clave; solo gasta tokens cuando el modo es `hybrid` o `full_ai`. |
| **Same-origin Proxy** | Next.js `next.config.ts` reescribe `/api/*` → `API_URL/*`. | Las cookies `HttpOnly` funcionan sin problemas de CORS ni cookies de terceros. |

---

## 3. Backend Go (`apps/api`) — Arquitectura Hexagonal Estricta

El backend sigue estrictamente **Ports & Adapters** (ver reglas en [AGENTS.md](../AGENTS.md)):

- **`internal/core/domain/`**: **Toda la lógica de negocio.** Pure Go, cero imports de I/O, repositorios o HTTP.
  - `auth.go`: normalización de usuarios, validación de email/contraseña y vigencia de sesiones.
  - `organization.go`: normalización y validación de `slug` (bloqueando subdominios reservados como `app`, `api`, `www`, `shops`).
  - `storefront.go`: colores hex, evaluación de horarios `IsOpenAt(now, tz)`, validación de recargos de pago y dominios personalizados.
  - `catalog.go`: slugs sin tildes, promociones permanentes o programadas por días/meses, cálculo de stock disponible y validación de grupos de adiciones.
  - `delivery_zone.go`: matching difuso de barrios (`MatchByName`) ignorando tildes y stopwords en español (`barrio`, `sector`, `el`, `la`, etc.) y regla de envío gratis por monto mínimo.
  - `order.go`: cotización autoritativa en servidor (`BuildOrderQuote`), validación de checkout (`ValidateOrderForCreation`), código público `ZRB-XXXXXXXX` y estados.
  - `whatsapp.go`: motor de reglas determinísticas (`EvaluateInbound`).
- **`internal/core/port/`**: Interfaces de repositorios, servicios y gateways externos (`ObjectStorage`, `WhatsAppGateway`, `AIAgentClient`, `TransactionManager`).
- **`internal/core/service/`**: Orquestadores puros (un servicio por agregado). Coordinan transacciones SQL con `txManager.WithTransaction` y llaman métodos de dominio.
- **`internal/adapter/`**:
  - `config/config.go`: **único** archivo autorizado a llamar `os.Getenv()`.
  - `handler/http/`: handlers Gin delgados (máximo un servicio por handler), middlewares (`RequireAuth`, `RequireOrgMember`, `RequireOrgAdmin`, `RequireInternalSecret`) y registro central de rutas en `routes.go`.
  - `storage/postgres/`: pool `pgx/v5`, migraciones embebidas con `golang-migrate` (corren automáticamente al arrancar `cmd/api/main.go`) y repositorios con `Masterminds/squirrel`.
  - `storage/s3/`: cliente compatible con Cloudflare R2 y MinIO con resolución directa de URLs públicas CDN.
  - `messaging/whatsapp/`: cliente HTTP directo a `graph.facebook.com/v21.0`.
  - `agent/`: cliente HTTP interno hacia `apps/agent` con `X-Internal-Secret`.
  - `server/injector.go`: **único composition root** donde se ensambla toda la aplicación.

---

## 4. Frontend Multi-Tenant (`apps/web`) — Next.js 16

Un único despliegue de Next.js (`output: 'standalone'`) sirve **marketing, panel administrativo y todas las tiendas públicas**.

### Enrutamiento por `Host` en `src/proxy.ts`
1. `zerebro.app` / `www.zerebro.app` / `app.zerebro.app` → pasan directo a `/(marketing)`, `/(auth)`, `/(onboarding)` y `/(dashboard)`.
2. `{slug}.zerebro.app` → reescribe de forma transparente a `/store/{slug}/*`.
3. Dominio personalizado (`www.lahornilleria.com`) → consulta `GET /internal/domains/resolve?host=...` (cacheado 60s en memoria) y reescribe a `/store/{resolvedSlug}/*`.

### Rutas principales
- **Públicas / Marketing:** `/`, `/login`, `/register`, `/onboarding`.
- **Dashboard del Comercio (`/org/[orgId]/*`):**
  - `/storefront`: diseñador visual en vivo + reglas de entrega y pagos.
  - `/catalog`: productos, variantes, stock, entrega digital, categorías y zonas de domicilio.
  - `/orders`: tablero Kanban en tiempo real + verificación de comprobantes + KPIs.
  - `/whatsapp`: bandeja de chat manual, reglas automáticas y conexión Meta Cloud API.
  - `/domains`: alta y verificación DNS de dominios propios.
- **Storefront Público (`/store/[slug]/*`):**
  - `/store/[slug]`: catálogo tematizado dinámicamente por variables CSS (`--store-*`), buscador instantáneo, favoritos, categorías sticky y modal de variantes/adiciones.
  - `/store/[slug]/checkout`: carrito persistente (Zustand `localStorage`) + checkout en 3 pasos con cotización en vivo contra Go.
  - `/store/[slug]/pedido/[code]`: seguimiento del pedido en vivo.

---

## 5. Agente IA Comercial (`apps/agent`) — Python + LangGraph

Servicio interno FastAPI expuesto solo dentro de la red Docker (`:8000`), autenticado con `X-Internal-Secret`:

1. Al iniciar (`lifespan` en `app/main.py`), abre un `AsyncConnectionPool` hacia PostgreSQL 16 e inicializa `AsyncPostgresSaver` (creando automáticamente sus tablas de checkpoints sin necesitar Redis).
2. Al recibir `POST /v1/chat` desde `apps/api`:
   - Construye el `thread_id` aislado por tenant y conversación (`{org_id}_{customer_phone}_{conversation_id}`).
   - En modo **`hybrid`**: expone herramientas de solo lectura (`list_catalog`, `list_delivery_zones`) para responder preguntas reales y dirigir al cliente al link del Storefront.
   - En modo **`full_ai`**: agrega `quote_order` y `create_order` para cerrar la venta completa dentro de WhatsApp.
   - Devuelve `{ "reply": "...", "handoff_to_human": bool }` a `apps/api`, que envía el mensaje por Meta Cloud API y lo persiste en `messages`.
