# StageDrop — High-Concurrency Go Flash-Sale Ticketing Engine

[![Live Demo](https://img.shields.io/badge/Live%20Demo-Heroku-430098?style=flat&logo=heroku&logoColor=white)](https://stagedrop-af5bdff6ba41.herokuapp.com/)
[![Repository](https://img.shields.io/badge/GitHub-Dhaval--pathak%2Fstagedrop-181717?style=flat&logo=github)](https://github.com/Dhaval-pathak/stagedrop)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go&logoColor=white)](https://go.dev/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-Row%20Locks-4169E1?style=flat&logo=postgresql&logoColor=white)](https://www.postgresql.org/)
[![Redis](https://img.shields.io/badge/Redis-Rate%20Limiter-DC382D?style=flat&logo=redis&logoColor=white)](https://redis.io/)

> **Live Demo:** **https://stagedrop-af5bdff6ba41.herokuapp.com/** *(Heroku Eco dyno — initial wake from 30m idle sleep takes ~5–10s)*

**StageDrop** (`github.com/Dhaval-pathak/stagedrop`) is a high-concurrency flash-sale ticketing platform engineered in **Go (Golang)**, **PostgreSQL**, **Redis / Kafka (Redpanda)**, and **React (Vite + Tailwind + TanStack Query)** to guarantee **zero overselling**, **interactive multi-showtime seat maps**, **dynamic surge pricing**, **idempotent checkout**, and **atomic Transactional Outbox delivery** under burst traffic.

---

## Visual System Architecture (Backend + Redis + Worker)

```mermaid
flowchart LR
    classDef ui fill:#f59e0b,stroke:#b45309,color:#0f172a,font-weight:bold
    classDef api fill:#0284c7,stroke:#0369a1,color:#ffffff,font-weight:bold
    classDef redis fill:#e11d48,stroke:#9f1239,color:#ffffff,font-weight:bold
    classDef pg fill:#4f46e5,stroke:#3730a3,color:#ffffff,font-weight:bold
    classDef worker fill:#059669,stroke:#065f46,color:#ffffff,font-weight:bold

    BUYER["👤 Buyer / Load Test (100+ Goroutines)"] --> FE["⚡ React 18 + Vite UI (:8501)"]:::ui
    FE -->|"REST + Idempotency-Key"| API["🐹 Go API (:3000) · Chi Router"]:::api

    API -->|"1. Lua Sliding-Window Check (429 Guard)"| RL["🟥 Redis (:6379) Rate Limiter"]:::redis
    API -->|"2. ACID TX: SELECT FOR UPDATE + version"| PG[("🐘 PostgreSQL (:5432 / :5433)")]:::pg
    PG -->|"3. Same TX Write"| OUTBOX[("📬 outbox_events (PENDING)")]:::pg

    WORKER["⚙️ Go Worker Pool (8 Goroutines · SKIP LOCKED)"]:::worker -->|"4. Claim Batch + Exponential Backoff"| OUTBOX
    WORKER -->|"5. Expire 5m Holds & Restore Stock"| PG
    WORKER -->|"6. XADD Stream (or LPUSH+PUBLISH fallback)"| STREAM["🟥 Redis Streams: flashsale:events"]:::redis
```

---

## 1. Backend Design (Go Services)

The backend is structured as a single Go module (`go.mod`) powering two stateless binaries (`cmd/api` and `cmd/worker`) sharing domain models, SQL repositories, and concurrency primitives under `internal/`:

| Layer | Package | Responsibility |
| :--- | :--- | :--- |
| **HTTP Server & Observability** | `cmd/api`, `internal/httpapi`, `internal/ops` | Chi v5 router with CORS, `RequestID`, `Recoverer`, SSE telemetry stream, `ADMIN_PASSWORD` HMAC auth middleware, atomic `/metrics`, and graceful shutdown. |
| **Configuration & Logging** | `internal/config`, `internal/logger` | `.env` & environment loader (`ADMIN_PASSWORD`, rate limits, worker intervals) + structured colorful console/JSON `slog` logger. |
| **Distributed Rate Limiter** | `internal/ratelimit` | Atomic Redis Lua script (`ZREMRANGEBYSCORE` + `ZCARD` + `ZADD` + `PEXPIRE`) capping `POST /api/reserve` (`HTTP 429` + `Retry-After`), with a `sync.Mutex` in-memory fallback if Redis is down. |
| **ACID Transactional Store** | `internal/store` | `pgxpool` (max 40 conns). Serializes DDL & 50-event dual-layout (`THEATER` / `STADIUM_CENTER`) seeding via `pg_advisory_xact_lock(74829103)`, prevents overselling with `SELECT ... FOR UPDATE` + optimistic `version`, and computes dynamic demand surge pricing in integer cents. |
| **Outbox & Expiration Worker** | `cmd/worker`, `internal/worker` | Polls `outbox_events` every 1s via `SELECT ... FOR UPDATE SKIP LOCKED`, dispatches across a **bounded 8-goroutine channel pool** (`sync.WaitGroup`, `context.Context`), retries with exponential backoff up to `DEAD_LETTER`, and sweeps expired 5-minute holds every 10s. |

### Reserve → Outbox → Checkout → Expiration Lifecycle

```mermaid
sequenceDiagram
    autonumber
    participant C as Buyer / UI (:8501)
    participant A as Go API (:3000)
    participant R as Redis (:6379)
    participant P as PostgreSQL (ACID)
    participant W as Go Worker Pool

    C->>A: POST /api/reserve {userId, eventId, ticketType, quantity, idempotencyKey}
    A->>R: Lua Sliding-Window Check
    alt Rate Limit Exceeded
        R-->>A: Reject (0 remaining)
        A-->>C: HTTP 429 Too Many Requests
    else Allowed
        A->>P: BEGIN TX + SELECT ... FOR UPDATE (ticket_inventory)
        alt remaining_capacity < quantity
            P-->>A: Insufficient stock
            A-->>C: HTTP 409 Conflict (0 oversells)
        else Stock Available
            A->>P: UPDATE stock & version + INSERT reservation (PENDING) + INSERT outbox_events
            P-->>A: COMMIT TX
            A-->>C: HTTP 201 Created (5-minute hold)
        end
    end

    par Async Outbox Relay (every 1s)
        W->>P: Claim batch (FOR UPDATE SKIP LOCKED)
        W->>R: XADD flashsale:events (or LPUSH+PUBLISH)
        W->>P: Mark PUBLISHED (or backoff -> DEAD_LETTER)
    and Checkout or Expiration
        C->>A: POST /api/checkout/{reservationId}
        A-->>C: HTTP 201 PAID (or 200 Replay / 410 Gone if expired)
    end
```

---

## 2. Database Design (PostgreSQL Schema & Locking)

```mermaid
erDiagram
    USERS ||--o{ RESERVATIONS : places
    USERS ||--o{ ORDERS : owns
    EVENTS ||--|{ TICKET_INVENTORY : offers
    EVENTS ||--o{ RESERVATIONS : receives
    EVENTS ||--o{ ORDERS : confirms
    RESERVATIONS ||--o| ORDERS : converts_to

    USERS {
        varchar id PK "usr_alice, usr_bob, usr_charlie"
        varchar email UK
        varchar name
        boolean is_blocked
    }
    EVENTS {
        varchar id PK "evt_diljit_blr"
        varchar slug UK
        varchar title
        timestamptz sale_starts_at
        timestamptz sale_ends_at
        varchar status
    }
    TICKET_INVENTORY {
        varchar id PK
        varchar event_id FK
        varchar ticket_type "VIP ($99.99), GENERAL ($29.99)"
        int total_capacity
        int remaining_capacity
        numeric price
        int version "Optimistic concurrency counter"
    }
    RESERVATIONS {
        varchar id PK "res_*"
        varchar user_id FK
        varchar event_id FK
        varchar ticket_type
        int quantity
        varchar status "PENDING | PAID | EXPIRED"
        timestamptz expires_at "Indexed with status"
        varchar idempotency_key UK
    }
    ORDERS {
        varchar id PK "ord_*"
        varchar reservation_id UK,FK
        varchar user_id FK
        varchar event_id FK
        numeric amount
        varchar status "PAID"
    }
    OUTBOX_EVENTS {
        varchar id PK "evt_*"
        varchar aggregate_type "reservation | order"
        varchar aggregate_id
        varchar event_type
        jsonb payload
        varchar status "PENDING | PUBLISHED | DEAD_LETTER"
        int attempts
        int max_attempts
        timestamptz next_retry_at "Indexed with status"
    }
```

### Key Schema & UI Architecture Highlights
- **50 Curated Events & Dual Seat Layouts:** Seeds 50 live events (`ui/public/assets/events/*.jpg`) across 3 showtimes per event supporting both **`THEATER`** row grids and **`STADIUM_CENTER`** circular arena bowls (`STAGE PIT`, `FAN ZONE L/R`, `VIP WEST/EAST`, `VIP CENTER BOWL`, radial `LEVEL 1 A1–A16`, and `LEVEL 2 B1–B24`).
- **Row-Level Isolation (`FOR UPDATE`) + Optimistic Guard:** Locking `event_seats` and `ticket_inventory` per `(event_id, showtime_id, ticket_type)` serializes contention without blocking other tiers or showtimes, while `WHERE version = $version AND remaining_capacity >= $qty` guarantees stock never goes negative.
- **Deterministic UI Ordering (`event_inventory_view`):** SQL view joins `events`, `event_showtimes`, and `ticket_inventory` ordered deterministically (`starts_at ASC, event_id ASC, price DESC`).
- **Non-Blocking Workers (`SKIP LOCKED`):** Both `idx_reservations_status_expires` and `idx_outbox_relay` support `FOR UPDATE SKIP LOCKED`, allowing multiple `worker` replicas to scale horizontally without double-processing.
- **Password-Authenticated Admin Role:** The profile switcher offers instant switching across the 3 buyer accounts and a password-protected 4th **Admin** account verified against `ADMIN_PASSWORD` (`POST /api/admin/login`), issuing a 24h HMAC-SHA256 Bearer token persisted in `localStorage` with an explicit `Logout Admin` control. All `/api/admin/*` and `/api/worker/*-now` routes enforce `requireAdmin` Bearer verification.

---

## 3. Docker & Multi-Stage Build Design

```mermaid
flowchart TB
    classDef host fill:#1e293b,stroke:#64748b,color:#f8fafc
    classDef fe fill:#f59e0b,stroke:#b45309,color:#0f172a,font-weight:bold
    classDef go fill:#0284c7,stroke:#0369a1,color:#ffffff,font-weight:bold
    classDef wrk fill:#059669,stroke:#065f46,color:#ffffff,font-weight:bold
    classDef db fill:#4f46e5,stroke:#3730a3,color:#ffffff,font-weight:bold
    classDef cache fill:#e11d48,stroke:#9f1239,color:#ffffff,font-weight:bold

    subgraph HOST["💻 Host Machine Ports"]
        H1["localhost:8501"]:::host
        H2["localhost:3000"]:::host
        H3["localhost:5433"]:::host
        H4["localhost:6379"]:::host
    end

    subgraph NET["🐳 Docker Compose Bridge Network"]
        UI["ui (node:20-alpine) :8501"]:::fe
        API["api (golang:1.26 → alpine:3.20) :3000"]:::go
        WRK["worker (golang:1.26 → alpine:3.20)"]:::wrk
        PG[("postgres (postgres:15-alpine) :5432\nvolume: pgdata + db/init.sql")]:::db
        RD[("redis (redis:6-alpine) :6379\nvolume: redisdata")]:::cache

        UI --> API
        API -->|"depends_on: service_healthy"| PG
        API -->|"depends_on: service_healthy"| RD
        WRK -->|"depends_on: service_healthy"| PG
        WRK -->|"depends_on: service_healthy"| RD
    end

    H1 --> UI
    H2 --> API
    H3 --> PG
    H4 --> RD
```

- **Multi-stage Go Dockerfiles ([deploy/api.Dockerfile](deploy/api.Dockerfile), [deploy/worker.Dockerfile](deploy/worker.Dockerfile)):** Compile static binaries (`CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w"`) in `golang:1.26-alpine` and copy only the compiled binary + `ca-certificates` + `tzdata` into `alpine:3.20` (~15 MB final runtime image).
- **Health-gated startup:** `api` and `worker` wait for `pg_isready` (`postgres`) and `redis-cli ping` (`redis`) before booting.

---

## Repository Layout

```text
├── cmd/
│   ├── api/main.go                       # Go HTTP server + graceful SIGTERM shutdown
│   └── worker/main.go                    # Go expiration sweeper + outbox relay worker
├── internal/
│   ├── config/                           # .env & env loader (ADMIN_PASSWORD, DB/Redis/Kafka)
│   ├── domain/                           # Domain models, seat layouts, DTOs, sentinel errors
│   ├── httpapi/                          # Chi router, HMAC admin auth, telemetry middleware & tests
│   ├── logger/                           # Structured colorful CLI & JSON logger
│   ├── ops/                              # Lock-free atomic SSE telemetry tracker & ring buffer
│   ├── ratelimit/                        # Redis Lua sliding-window limiter + mutex fallback + tests
│   ├── store/                            # pgxpool, 50-event seed_catalog.go, ACID TXs & outbox
│   └── worker/                           # Bounded goroutine pool, exponential backoff, DLQ + tests
├── deploy/
│   ├── api.Dockerfile                    # Multi-stage Go 1.26 build for API
│   ├── heroku.Dockerfile                 # Unified React SPA + Go API + embedded worker image
│   └── worker.Dockerfile                 # Multi-stage Go 1.26 build for Worker
├── heroku.yml                            # Heroku Container stack manifest
├── scripts/loadtest.go                   # Concurrent Go load generator verifying zero oversell
├── db/init.sql                           # PostgreSQL schema, showtimes, event_seats, outbox indexes & view
├── ui/
│   ├── public/assets/events/*.jpg        # 50 unique local event poster assets
│   └── src/
│       ├── main.jsx                      # React + TanStack Query entrypoint
│       ├── App.jsx                       # Discover catalog pagination (10 mobile / 9 desktop), passes & tabs
│       ├── index.css                     # Adaptive Dark/Light theme tokens & GPU-composited animations
│       ├── lib/api.js                    # API base URL, fetchJSON & INR currency formatting
│       └── components/
│           ├── common/CustomSelect.jsx   # Accessible themed dropdown (no native <select>)
│           ├── layout/
│           │   ├── Navbar.jsx            # Header brand, desktop nav, profile hanger & mobile theme menu
│           │   └── MobileBottomNav.jsx   # Smoked frosted-glass bottom capsule (Discover/Passes/Search/Metrics)
│           ├── events/
│           │   ├── SpotlightCarousel.jsx # Auto + 3D touch-swipe / arrow-navigated hero slider
│           │   └── EventCard.jsx         # Poster card with demand surge badge & Book trigger
│           ├── booking/
│           │   ├── SeatMapModal.jsx      # Multi-showtime seat selector & 5m hold / Pay & Go
│           │   └── StadiumBowlMap.jsx    # Macro/micro zoomable circular stadium vector blueprint
│           ├── passes/
│           │   ├── HoldCard.jsx          # 5-minute countdown reservation card
│           │   └── PassDetailModal.jsx   # QR boarding-pass confirmation modal
│           └── ops/
│               ├── AdminLoginModal.jsx   # ENV password modal unlocking Admin + reloading session
│               ├── FloatingTelemetry.jsx # Desktop Telemetry FAB & ArchitectureOverview drawer
│               ├── TelemetryView.jsx     # Live SSE KPIs, sparkline, mobile cockpit & request feed
│               └── AdminView.jsx         # Password-protected pricing, burst simulator & reset controls
├── .dockerignore                         # Keeps build context minimal (excludes node_modules, .git, .env)
└── docker-compose.yml                    # Postgres, Redis, Go API, Go Worker, React UI
```

---

## API Endpoints

| Method | Endpoint | Purpose |
| :--- | :--- | :--- |
| `GET` | `/health` | Database healthcheck |
| `GET` | `/metrics` | Prometheus-format counters |
| `GET` | `/api/users` | List buyer accounts (`usr_alice`, `usr_bob`, `usr_charlie`) |
| `GET` | `/api/catalog` | List 50 grouped events with showtime counts, layout type, and lowest live price |
| `GET` | `/api/events` | List active event showtime tiers ordered deterministically (`VIP` first) |
| `GET` | `/api/events/{eventId}/seats` | Showtime slots, live dynamic tier prices, and `THEATER` / `STADIUM_CENTER` seat grid |
| `POST` | `/api/reserve` | Atomically lock & reserve seats/tickets (`201`, `200` replay, `409` sold out, `429` rate limit) |
| `GET` | `/api/reservations` | List reservations (`?userId=...`) |
| `GET` | `/api/reservations/{id}` | Fetch single reservation status |
| `POST` | `/api/checkout/{reservationId}` | Idempotently pay and confirm digital pass (`201`, `200` replay, `410` expired) |
| `GET` | `/api/orders` | List confirmed digital passes (`?userId=...`) |
| `GET` | `/api/ops/telemetry`, `/api/ops/stream` | JSON telemetry snapshot & real-time SSE metric stream |
| `GET` | `/api/outbox`, `/api/ops/outbox` | Inspect transactional outbox queue (`PENDING`, `PUBLISHED`, `DEAD_LETTER`) |
| `POST` | `/api/admin/login`, `/api/admin/logout`, `GET /api/admin/session` | Validate `ADMIN_PASSWORD` and issue/verify 24h Bearer token |
| `POST` | `/api/worker/expire-now`, `/api/worker/relay-now` | Immediate expired-hold sweep or outbox relay *(requires Admin Bearer token)* |
| `POST` | `/api/admin/reset`, `/api/admin/pricing`, `/api/admin/burst-test` | Clear state, tune surge rules, or run burst simulator *(requires Admin Bearer token)* |

---

## How to Start Locally

### Option 1: Start Full Stack with Docker Compose

```powershell
cp .env.example .env
# Start all 5 containers (Postgres :5433, Redis :6379, Go API :3000, Go Worker, React UI :8501)
docker compose up -d --build

# Useful Docker commands
docker compose ps
docker compose logs -f api worker
docker compose down        # stop containers (keep volumes)
docker compose down -v     # stop and wipe DB/Redis volumes for a clean schema reset
```

- **React UI:** `http://localhost:8501`
- **Go API Health:** `http://localhost:3000/health`
- **Metrics:** `http://localhost:3000/metrics`
- **Outbox Queue:** `http://localhost:3000/api/outbox`

---

### Option 2: Start in Separate Terminals (Local PostgreSQL `5432` + Local Redis `6379`)

1. Ensure your local PostgreSQL (`5432`, database `ticketing`) and Redis (`6379`) are running, and copy `.env.example` to `.env` with your local `POSTGRES_PASSWORD`.
   *(If `go` is not recognized in an already-open PowerShell tab, reload your `PATH` once:)*
   ```powershell
   $env:Path = [Environment]::GetEnvironmentVariable('Path','Machine') + ';' + [Environment]::GetEnvironmentVariable('Path','User')
   ```

2. Open **3 separate terminals** inside the repo root:

```powershell
# Terminal 1 — Go HTTP API (http://localhost:3000)
go run ./cmd/api
```

```powershell
# Terminal 2 — Go Outbox Relay & Hold Expiration Worker
go run ./cmd/worker
```

```powershell
# Terminal 3 — React UI (http://localhost:8501)
cd ui; npm run dev
```

---

### Run Tests & Concurrent Load Benchmark

```powershell
# Run Go unit & concurrency tests + React UI build
powershell -ExecutionPolicy Bypass -File .\test_all.ps1

# Fire 100 concurrent goroutines against the running API
go run ./scripts/loadtest.go -url http://127.0.0.1:3000 -c 100 -tier VIP
```

#### Observed Benchmark Results (Local PostgreSQL 16 + Redis)

```text
Flash-Sale Concurrency Benchmark (VIP tier, 100 goroutines)
  Total Time : 279ms (357.8 req/s)
  201 Created: 10
  409 SoldOut: 90
  429 Limited: 0
  Errors     : 0
  p95 / p99  : 257ms / 277ms
```

---

## Deploying to Heroku ($13/mo GitHub Student Pack) via GitHub Actions

Run the full production app (React SPA + Go API + embedded Outbox/Expiration Worker) in **1 unified container** inside your **$13/month** Heroku Student Pack credit (`$5` Eco dyno + `$5` Postgres `essential-0` + `$3` Redis `mini` = **$13/mo**).

1. **Provision Heroku App & Add-ons (one-time):**
   ```powershell
   heroku create <your-stagedrop-app>
   heroku stack:set container -a <your-stagedrop-app>
   heroku addons:create heroku-postgresql:essential-0 -a <your-stagedrop-app>
   heroku addons:create heroku-redis:mini -a <your-stagedrop-app>
   heroku config:set ADMIN_PASSWORD="<strong-admin-password>" EMBED_WORKER=true DB_MAX_CONNS=12 DB_MIN_CONNS=2 -a <your-stagedrop-app>
   heroku ps:scale web=1:eco -a <your-stagedrop-app>
   ```
2. **Add GitHub Repository Secrets (`Settings → Secrets and variables → Actions`):**
   - `HEROKU_API_KEY` — Heroku Account API key
   - `HEROKU_APP_NAME` — `<your-stagedrop-app>`
3. **Automatic CI/CD:** Every push/merge to `main` triggers [deploy-heroku.yml](.github/workflows/deploy-heroku.yml) (`go test -race`, `vite build`, builds `deploy/heroku.Dockerfile`, pushes to `registry.heroku.com`, releases `web` via Heroku CLI, and smoke-checks `/health` + `/api/events`).
4. **Live Production URL:** https://stagedrop-af5bdff6ba41.herokuapp.com/
