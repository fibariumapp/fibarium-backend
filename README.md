<h1 align="center">Fibarium</h1>

<p align="center">
  <b>A Web3 engine for cross-project synergy, community monetization, and guild management</b>
</p>

<p align="center">
  <a href="#architecture">Architecture</a> &bull;
  <a href="#services">Services</a> &bull;
  <a href="#tech-stack">Tech Stack</a> &bull;
  <a href="#getting-started">Getting Started</a> &bull;
  <a href="#api">API</a> &bull;
  <a href="#deployment">Deployment</a>
</p>

---

## What is Fibarium?

Fibarium is a **Web3 infrastructure engine** that enables seamless interoperability between decentralized projects, communities, and blockchains. Think of it as a universal bridge layer for the Web3 ecosystem — built to unite, not isolate.

At its core, Fibarium allows you to:

- **Bridge Web3 projects together** — create cross-project events where participation in one ecosystem is recognized and rewarded in another. For example, users who engage with a third-party DeFi protocol can earn stackable rewards that combine into unique incentives across multiple projects.
- **Monetize Telegram communities** — turn your Telegram groups and channels into revenue-generating hubs with token-gated access, premium content, and on-chain reward distribution.
- **Build guild passes** — gate community access based on NFT ownership, token holdings, or DAO participation. Users prove their on-chain identity to unlock exclusive guilds and experiences.
- **Stack rewards across ecosystems** — users accumulate rewards from multiple Web3 projects that compound together, creating powerful incentive loops that drive engagement across the entire ecosystem.
- **Create unique cross-project events** — design custom quests, challenges, and collaborative events that span multiple protocols, chains, and communities.

Fibarium is **blockchain-agnostic and messenger-agnostic** by design. While the current implementation focuses on Telegram and TON, the architecture was built to extend to Discord, Farcaster, and any EVM/non-EVM chain. It's conceptually similar to Blast, but more extensive — operating as an independent interoperability layer rather than being tied to a single chain or ecosystem.

---

## Architecture

The project follows a **microservice architecture** built entirely in Go, with clean separation of concerns using domain-driven design principles.

```
┌──────────────────────────────────────────────────────────────┐
│                    Telegram Platform                          │
│            Bot API  ·  Mini Apps  ·  Webhooks                │
└────────────────────────────┬─────────────────────────────────┘
                             │
              ┌──────────────┴──────────────┐
              │                             │
    ┌─────────▼──────────┐       ┌──────────▼─────────┐
    │    tma-backend      │       │  fibarium-static   │
    │                     │       │                    │
    │  TG Mini App API    │       │  Asset Server      │
    │  TG Bot Service     │       │  Friend System     │
    │  Admin Chat Mgmt    │       │  Badge/Banner CDN  │
    │  Reward Engine      │       │  Guild Assets      │
    │  Referral System    │       │                    │
    │  User Matching      │       │  PostgreSQL        │
    │  Booster Service    │       └────────────────────┘
    │  TON Indexer         │
    │  Analytics Pipeline │
    │                     │
    │  3× PostgreSQL DBs  │
    │  Redis Cache Layer  │
    │  NATS Event Bus     │
    │  Prometheus Metrics │
    │  OpenTelemetry      │
    └─────────────────────┘
```

### Data Layer

Fibarium uses a **multi-database architecture** to isolate concerns:

| Database | Purpose |
|----------|---------|
| `fibarium` | Core application data — users, guilds, rewards, boosters |
| `chats` | Telegram chat management, polls, moderation |
| `indexer` | Blockchain data indexing and analytics |

All databases run on **PostgreSQL** with migrations managed via [Goose](https://github.com/pressly/goose). Schema evolution is fully versioned and reproducible.

---

## Services

### `tma-backend`

The primary backend powering the Telegram Mini App, Bot, and all core business logic.

**Multi-service CLI architecture** — a single binary that can run as any of three services:

| Service | Command | Description |
|---------|---------|-------------|
| **TG Mini App** | `server tgapp` | REST API for the Telegram Mini App frontend |
| **TG Bot** | `server tgbot` | Telegram Bot with webhook/polling support |
| **TG Bot Admin** | `server tgbot-admin` | Chat administration and moderation service |

**Core modules:**

| Module | Responsibility |
|--------|---------------|
| `rewards` | Manages cross-project reward distribution and stacking mechanics |
| `booster` | Handles boost multipliers and promotional campaigns for guild events |
| `referral` | Multi-tier referral system with on-chain reward tracking |
| `matcher` | Algorithmic user matching for cross-project event pairing |
| `indexer` | TON blockchain indexer for NFT/token ownership verification |
| `toncenter` | Direct integration with TON Center API for real-time chain data |
| `analytics` | Event pipeline with PostHog integration for product analytics |
| `chats` | Telegram group/channel management with poll creation and moderation |
| `preload` | Bootstraps guild configurations, booster definitions, and task templates |
| `user` | Core user service with Telegram Mini App authentication |
| `auth` | Session management via Redis with cookie-based auth and fingerprinting |

### `fibarium-static`

A lightweight **static content and asset server** with a built-in friend (frens) system.

- Serves badges, banners, guild assets, and Telegram Mini App static files
- Manages the "frens" social graph with PostgreSQL persistence
- Thread-safe concurrent data structures via [xsync](https://github.com/puzpuzpuz/xsync)
- Minimal footprint — designed to be deployed close to users for low-latency asset delivery

---

## Tech Stack

### Language & Runtime

| | |
|-|-|
| **Go 1.24–1.25** | Primary language for all services. Chosen for its concurrency model, low memory footprint, and fast cold starts — critical for Telegram bot responsiveness. |

### Database & Caching

| Technology | Role |
|------------|------|
| **PostgreSQL** (pgx v5) | Primary data store. Three isolated databases for application, chat, and indexer data. Connection pooling and prepared statements via [pgx](https://github.com/jackc/pgx). |
| **Redis** (go-redis v9) | Session store, distributed caching, and rate limiting. Powers auth token management and hot data caching. |
| **Ristretto** | In-process cache with admission/eviction policies. Used for high-frequency read paths like NFT ownership checks. |
| **LRU Cache** | HashiCorp's LRU implementation for bounded local caching of guild and user data. |

### Messaging & Events

| Technology | Role |
|------------|------|
| **NATS** | Lightweight pub/sub messaging for inter-service event streaming. Powers real-time notifications and cross-service communication. |
| **Protocol Buffers** | Binary serialization for event payloads (booster events, indexer events). Ensures type-safe, versioned event contracts. |

### Blockchain Integration

| Technology | Role |
|------------|------|
| **TonAPI** ([tonapi-go](https://github.com/tonkeeper/tonapi-go)) | High-level TON blockchain API for wallet interactions, NFT metadata, and transaction queries. |
| **tonutils-go** | Low-level TON SDK for direct smart contract interaction, address validation, and cell serialization. |
| **TON Center** | Node RPC integration for real-time blockchain state queries and event indexing. |

### Telegram Integration

| Technology | Role |
|------------|------|
| **go-telegram/bot** | Full-featured Telegram Bot API client with webhook and long-polling support. |
| **telegram-mini-apps/init-data-golang** | Validates Telegram Mini App init data for secure user authentication. Ensures requests originate from genuine Telegram clients. |

### API & Transport

| Technology | Role |
|------------|------|
| **ogen** | OpenAPI code generator. Produces type-safe HTTP handlers, request/response models, and validation from Swagger specs. |
| **gorilla/mux** | HTTP router for the static service. Lightweight and battle-tested. |
| **Swagger/OpenAPI** | API-first design. Full API specification at `api/v1/swagger.yml`. |
| **CORS** | Configurable cross-origin support for Mini App frontends. |

### Observability

| Technology | Role |
|------------|------|
| **Prometheus** | Metrics collection and export. Custom business metrics alongside standard Go runtime metrics. |
| **OpenTelemetry** | Distributed tracing across services. Traces request lifecycle from Telegram webhook to database query. |
| **Sentry** | Real-time error tracking and crash reporting with full stack traces. |
| **Zap** | High-performance structured logging from Uber. JSON-formatted logs for production log aggregation. |

### Infrastructure

| Technology | Role |
|------------|------|
| **Docker** | Multi-stage builds with Alpine Linux. Non-root execution (UID 1001). Minimal final images. |
| **Cobra** | CLI framework for multi-service binary. Single build artifact runs any service via subcommands. |
| **envconfig** | Environment-based configuration. Twelve-factor app compliance. Zero config files in production. |
| **Squirrel** | SQL query builder for dynamic, safe query construction. Prevents SQL injection by design. |
| **Testcontainers** | Integration testing with real PostgreSQL/Redis instances in Docker. No mocks for data layer tests. |

### Rate Limiting & Security

| Technology | Role |
|------------|------|
| **ulule/limiter** | Distributed rate limiting backed by Redis. Protects API endpoints from abuse. |
| **Fingerprinting** | Browser fingerprint validation as additional auth factor for session security. |
| **Cookie-based auth** | Secure, httpOnly cookies with configurable domain and expiration. |

---

## Getting Started

### Prerequisites

- **Go** 1.24+ installed
- **PostgreSQL** 15+ (three databases: `fibarium`, `chats`, `indexer`)
- **Redis** 7+
- **NATS** server (for event streaming)
- **Docker** (for containerized deployment)

### Setup

1. **Clone the repository**

```bash
git clone https://github.com/your-org/fibarium.git
cd fibarium
```

2. **Configure environment variables**

```bash
# For the main backend
cp tma-backend/.env.example tma-backend/.env
# Edit tma-backend/.env with your values

# For the static server
cp fibarium-static/.env.example fibarium-static/.env
# Edit fibarium-static/.env with your values
```

3. **Run database migrations**

```bash
# Main database
cd tma-backend
go run main.go migrate --dir migrations/fibarium

# Chat database
go run main.go migrate --dir migrations/chats

# Indexer database
go run main.go migrate --dir migrations/indexer
```

4. **Start services**

```bash
# Telegram Mini App API
go run main.go tgapp

# Telegram Bot
go run main.go tgbot

# Static server
cd ../fibarium-static
go run cmd/server/main.go
```

### Docker

```bash
# Build tma-backend
docker build -t fibarium-backend ./tma-backend

# Build static server
docker build -t fibarium-static ./fibarium-static

# Run
docker run -d --env-file tma-backend/.env fibarium-backend
docker run -d --env-file fibarium-static/.env fibarium-static
```

---

## API

The tma-backend exposes a REST API documented via OpenAPI/Swagger:

- **Specification**: [`tma-backend/api/v1/swagger.yml`](tma-backend/api/v1/swagger.yml)
- **Code generation**: API handlers and models are generated from the spec using [ogen](https://github.com/ogen-go/ogen)

### Event Schemas

Inter-service events are defined as Protocol Buffers:

- [`proto_files/events/v1/booster.proto`](tma-backend/proto_files/events/v1/booster.proto) — Booster activation and reward events
- [`proto_files/events/v1/indexer.proto`](tma-backend/proto_files/events/v1/indexer.proto) — Blockchain indexer events

---

## Deployment

### Environment Variables

<details>
<summary><b>tma-backend</b></summary>

| Variable | Description |
|----------|-------------|
| `DATABASE_HOST` | PostgreSQL host for main database |
| `DATABASE_NAME` | Main database name |
| `DATABASE_PORT` | Main database port |
| `DATABASE_USER` | Main database user |
| `DATABASE_PASS` | Main database password |
| `DATABASE_INDEXER_*` | Indexer database connection (same pattern) |
| `DATABASE_CHATS_*` | Chats database connection (same pattern) |
| `REDIS_HOST` | Redis host |
| `REDIS_PORT` | Redis port |
| `REDIS_PASSWORD` | Redis password |
| `BOT_TOKEN` | Telegram Bot API token |
| `CHAT_BOT_TOKEN` | Telegram Chat Bot API token |
| `TON_API_URL` | TON API endpoint URL |
| `TON_API_TOKEN` | TON API authentication token |
| `CORS_ALLOWED_ORIGINS` | Comma-separated allowed origins |
| `AUTH_COOKIE_DOMAIN` | Cookie domain for auth sessions |
| `SERVICE_ENVIRONMENT` | Environment: `local`, `dev`, `prod` |
| `MONITORING_PROM_ENABLED` | Enable Prometheus metrics export |

See [`tma-backend/.env.example`](tma-backend/.env.example) for the full list.

</details>

<details>
<summary><b>fibarium-static</b></summary>

| Variable | Description |
|----------|-------------|
| `REST_ADDR` | HTTP server listen address |
| `DATABASE_URL` | PostgreSQL connection string |
| `MONITORING_ADDR` | Monitoring endpoint address |
| `MONITORING_PROM_ENABLED` | Enable Prometheus metrics |
| `SERVICE_ENVIRONMENT` | Environment: `local`, `dev`, `prod` |

See [`fibarium-static/.env.example`](fibarium-static/.env.example) for the full list.

</details>

### Docker Images

Both services produce minimal Alpine-based images:

- **Non-root execution** — runs as `appuser` (UID 1001)
- **Multi-stage builds** — build dependencies are not included in the final image
- **Static linking** — `CGO_ENABLED=0` for maximum portability
- **Minimal base** — Alpine Linux 3.20–3.21

---

## Project Structure

```
fibarium/
├── tma-backend/                    # Main backend service
│   ├── cmd/                        # CLI entrypoint (Cobra)
│   ├── main.go                     # Application entry
│   ├── internal/
│   │   ├── app/                    # Service bootstrapping
│   │   │   ├── tgapp/              # Telegram Mini App service
│   │   │   ├── tgbot/              # Telegram Bot service
│   │   │   └── tgbot_chats/        # Bot chat admin service
│   │   ├── domain/                 # Business entities & errors
│   │   ├── provider/               # Data access (PostgreSQL, Redis)
│   │   ├── services/               # Business logic modules
│   │   │   ├── analytics/          # PostHog event tracking
│   │   │   ├── booster/            # Boost multiplier engine
│   │   │   ├── chats/              # Chat management
│   │   │   ├── indexer/            # Blockchain indexer
│   │   │   ├── matcher/            # User matching algorithm
│   │   │   ├── preload/            # Config bootstrapping
│   │   │   ├── referral/           # Referral system
│   │   │   ├── rewards/            # Reward distribution
│   │   │   ├── toncenter/          # TON RPC integration
│   │   │   └── user/               # User management
│   │   ├── transport/              # HTTP/gRPC handlers
│   │   ├── usecase/                # Application use cases
│   │   └── pkg/                    # Internal shared packages
│   │       ├── middleware/          # HTTP middleware
│   │       ├── cache/              # Caching utilities
│   │       ├── auth/               # Authentication
│   │       └── worker/             # Background workers
│   ├── api/v1/                     # OpenAPI specification
│   ├── migrations/                 # Database migrations
│   │   ├── fibarium/               # Main DB schema
│   │   ├── chats/                  # Chat DB schema
│   │   └── indexer/                # Indexer DB schema
│   ├── proto_files/                # Protobuf event definitions
│   ├── Dockerfile
│   └── .env.example
│
├── fibarium-static/                # Static asset server
│   ├── cmd/server/                 # HTTP server entrypoint
│   ├── internal/
│   │   ├── app/                    # Application init
│   │   ├── config/                 # Configuration
│   │   ├── domain/                 # Domain models
│   │   ├── provider/postgres/      # Data access + migrations
│   │   └── transport/              # HTTP handlers
│   ├── static/                     # Served assets
│   │   ├── badges/                 # Achievement badges
│   │   ├── banners/                # Promotional banners
│   │   ├── guilds/                 # Guild artwork
│   │   ├── logo/                   # Brand assets
│   │   └── tgapp/                  # Mini App static files
│   ├── Dockerfile
│   └── .env.example
│
├── .gitignore
└── README.md
```

---

## License

This project is provided as-is for educational and reference purposes.

---

<p align="center">
  Built with Go, powered by TON
</p>
