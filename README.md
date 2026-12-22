<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="en-US" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Official Languages (7/7):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)

> **Architectural Role (`backend-distributed` · `REPO-019`):** Tier-0 Constitutional Go 1.26.0 microservices backbone of **WORLD-OF-METARANG** (`go.work`: 16 independently deployable services + `shared/`), uniting 14 core Protocol Buffer contracts, Kong 3.0 declarative edge routing, real-time Socket.IO v4 pub/sub, MySQL 8 transactional ledgers, Redis 7, and Kubernetes/Istio orchestration.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `core-microservices` (`REPO-019`)

The **Tier-0 Constitutional Go Microservices Backbone** of the 40-repository **WORLD-OF-METARANG** hyperscale open-source metaverse ecosystem (`GNU AGPL-3.0`), architected as a Go **1.26.0** multi-module workspace (`go.work`) powering identity, virtual land marketplaces, commercial wallet ledgers, 3D building construction, citizen progression, dynasties, payments, notifications, storage, and real-time event streaming for `100M+` global citizens.

> **Constitutional License & Legacy Documentation Correction:** This repository is officially licensed under **`GNU AGPL-3.0`** (`AGPL-3.0-only`, verified in [`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE)). The previous legacy `README.md` erroneously stated `"Proprietary - metarang Platform"`, omitted three active services (`buildings-service`, `social-service`, and `health-check-service`), and cited outdated `Go 1.21+` prerequisites instead of the active `go.work` **`Go 1.26.0`** toolchain. All metrics, ports, contracts, and findings below are directly verified against baseline commit `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` (`AUDIT-v2026.12.19-R3`).

---

## 1. Architectural Role & 4D Governance Taxonomy

`WORLD-OF-METARANG/core-microservices` (`REPO-019`) executes the core transactional, domain, and real-time backend planes of the MetaRang platform. Upstream contracts are governed in `WORLD-OF-METARANG/shared-contracts`, identity federation integrates with **Time-Tunnel SSO** (`WORLD-OF-METARANG/sso-core`), transport security aligns toward `WORLD-OF-METARANG/security-http3-api`, and downstream clients (`app-reactjs`, `web-nextjs`, `admin-panel`, `ai-mcp-server`) consume its public edge via Kong 3.0 and `websocket-gateway`.

| Governance Dimension | Verified Ground-Truth Value | Canonical Evidence Source |
| :--- | :--- | :--- |
| **Repository ID & Workspace** | `REPO-019` · `WORLD-OF-METARANG/core-microservices` (`go.work`: 16 services + `shared`, `go1.26.0`) | `go.work`, `audit-engine/catalog/index-40-repos.json` |
| **Dimension 1 — Science Branch** | `backend-distributed` | `audit-engine/catalog/index-40-repos.json` |
| **Dimension 2 — Execution Plane** | `Backend-Go-Laravel` (`go-grpc-rest-kong-istio-mesh`) | `audit-engine/catalog/index-40-repos.json` |
| **Dimension 3 — Criticality Tier** | `Tier-0-Constitutional` | `audit-engine/catalog/index-40-repos.json` |
| **Dimension 4 — Audit Version & Readiness** | `AUDIT-v2026.12.19-R3` · **`95%`** Audit Readiness Score | `audit-engine` Forensic Vault (`stage6-backend`) |
| **Baseline Commit SHA (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **License & Ownership** | **`GNU AGPL-3.0`** (`AGPL-3.0-only`, explicitly superseding legacy README's erroneous `'Proprietary'` claim) · Global CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **Repository Footprint** | **`1,335`** tracked files (`0` `.pyc` binaries) · **`169,896`** non-test code LOC (`265,664` total code LOC across `645` non-test modules) | Direct Git & AST Forensic Scan |
| **Exported Public API Surface** | **`3,773`** indexed symbols across **`645`** non-test source/workflow modules (`14` `.proto` contracts, `148` OpenAPI paths / `193` operations) | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **Automated Test Suite** | **`504`** test files (`95,768` test LOC, **`2,388`** top-level `Test*`/`Benchmark*`/`Fuzz*` functions, ~`1,305` `t.Run` subtests); requires Go `1.26.0` toolchain | Direct test suite scan (`services/*` & `tests/*`) |
| **Atomic-Lock Peers** | `shared-contracts`, `sso-core`, `security-http3-api`, `ai-mcp-server`, `app-reactjs`, `web-nextjs`, `ci-actions` | Cross-Repo Dependency Mesh |
| **Mapped Bale Working Group** | `repo:core-microservices` (`team_chat_id: 5703121948`) | `github-bale-router/kv-seed.json` |

---

## 2. Cross-Repository Architecture & Execution Topology

All public HTTP/REST API traffic terminates at the declarative **Kong 3.0 Edge Gateway** (`kong/kong.yml`, 14 services and 16 route blocks backed by Redis rate limiting), while real-time state updates flow over **Socket.IO v4** (`websocket-gateway :3002`) backed by Redis Pub/Sub. Internal service-to-service communication operates over **gRPC** using generated stubs in `shared/pb/*`, persisted in a shared **MySQL 8** relational schema (`scripts/schema.sql` + ordered Laravel-style SQL migrations).

### 2.1 Cross-Repository Topology & Blast-Radius Graph

```mermaid
flowchart LR
    subgraph Edge["Public Edge & Real-Time Ingress"]
        KONG["Kong 3.0 Gateway (kong/kong.yml)\n14 Services · 16 Route Blocks · Redis RL"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 Go Microservices (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\nTokens · KYC · Wallet Link"]
        COMM["commercial-service (50052 / 8067)\nWallet Ledger · Locked Assets · Rates"]
        FIN["financial-service (50062 / 8065)\nStore Orders · Sadad / Parsian IPG"]
        FEAT["features-service (50053 / 8062)\nLand Ownership · Marketplace · Profits"]
        STOR["storage-service (50060 / 8059)\nChunk Upload · Local / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["Persistence & Cross-Repo Contracts"]
        MYSQL["MySQL 8 Shared Schema\n(scripts/schema.sql)"]
        REDIS["Redis 7\nCache · Pub/Sub · Rate Limits"]
        SC["shared-contracts\n14 Core Protos (100% Sync)\nauth_bridge.proto (0% Impl)"]
        H3["security-http3-api\nQUIC/h3 + TLS 1.3 mTLS Target"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "Contract Baseline" .-> CoreMesh
    H3 -. "mTLS/h3 Policy Gap" .-> KONG
```

### 2.2 Operational Execution Sequence (Land Purchase & Idempotent Wallet Settlement)

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as Citizen Client (app-reactjs / web-nextjs)
    participant Kong as Kong 3.0 Edge Gateway (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (Bearer Token)
    Kong->>Feat: Forward HTTP/1.1 Request
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: SHA-256 Token Lookup + Async UPDATE last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: Sorted UserID Lock + wallet_mutation_operations + Credit/Debit
    Comm-->>Feat: Settlement OK
    Feat->>DB: Update Ownership + COMMIT (No Transactional Outbox)
    Feat->>DB: Publish Redis feature-status Event
    Feat-->>Citizen: 200 OK Feature Ownership Transferred
```

---

## 3. Codebase Anatomy, Complete 16-Service Directory & Exported Symbols

Every service follows a strict layered dependency flow: `transport handler (gRPC and/or HTTP) -> service (business rules) -> repository (persistence / external adapters)`. Cross-service communication exclusively uses gRPC clients and generated protobuf stubs in `shared/pb/` rather than direct internal imports.

### 3.1 Complete 16-Service Directory & Port Map (`go.work`)

| # | Service Directory | gRPC Port | HTTP / WS Port | Metrics Port | Primary Domain Responsibility & Key Components |
| :---: | :--- | :---: | :---: | :---: | :--- |
| 1 | `services/auth-service` | `50051` | `8066` | `9090` | Identity, OAuth/SSO callback, Bearer tokens, KYC, mobile change verification, wallet linking, account security (`AuthService`, `UserRepository`, `TokenRepository`). |
| 2 | `services/commercial-service` | `50052` | `8067` | `9090` | Multi-currency wallets, atomic feature purchase settlement (`SettleFeaturePurchase`), locked assets (`LockBalance`/`UnlockBalance`), referrals, exchange rates. |
| 3 | `services/features-service` | `50053` | `8062` | `9090` | Virtual land parcels (`features`), marketplace buy/sell requests, grace periods, hourly profits, RGB pricing (`FeatureService`, `MarketplaceService`, `HTTPFeaturesHandler`). |
| 4 | `services/levels-service` | `50054` | `8061` | `9090` | Citizen level progression, score thresholds, level prizes, gems, activities, challenges (`LevelRepository`). |
| 5 | `services/dynasty-service` | `50055` | `8068` | `9090` | Citizen dynasties, family hierarchy trees, relationship join requests, dynasty land linkage (`HTTPDynastyHandler`, `JoinRequestService`). |
| 6 | `services/support-service` | `50056` | `8070` | `9090` | Support tickets, citizen violation reports, moderation notes, user events, attachment uploads (`HTTPSupportHandler`). |
| 7 | `services/training-service` | `50057` | `8069` | `9090` | Video tutorials, categories, comments, search, and learning interactions (`HTTPTrainingHandler`). |
| 8 | `services/notifications-service` | `50058` | `8063` | `9090` | Multi-channel in-app alerts, Kavenegar SMS delivery, and SMTP / Mailpit email dispatch. |
| 9 | `services/calendar-service` | `50059` | `8060` | `9090` | Platform calendar events, Jalali date scheduling, and citizen event interactions. |
| 10 | `services/storage-service` | `50060` | `8059` | `9090` | Chunked file uploads, local `/uploads/` serving, and upstream FTP asset synchronization (`ChunkManager`, `FTPClient`). *(Note: `main.go` fallback defaults to `50059` if `GRPC_PORT` is unset; Compose & `config.env.sample` bind `50060`.)* |
| 11 | `services/social-service` | `50061` | `8064` | `9090` | Social profiles, follow relationships, activity feeds, and community challenges. |
| 12 | `services/financial-service` | `50062` | `8065` | `9090` | Store orders, Parsian & Sadad IPG checkout/callbacks, financial transaction logging (`OrderPaymentService`, `SadadClient`, `WalletAdapter`). |
| 13 | `services/buildings-service` | `50063` | `8072` | `9090` | 3D building models, construction build packages, bubble diameter calculation, entry config & coupons (`BuildingRepository`, `BuildingService`, `BuildingEntryService`, `HTTPBuildingsHandler`). |
| 14 | `services/sitemap-generator-service` | — | `8071` | `9090` | Scheduled XML sitemap generation (refreshed every 3 hours to `/opt/metarang/sitemaps`) + HTTP health endpoint (`SitemapService`, `GenerateAll`, `StartScheduler`). |
| 15 | `services/websocket-gateway` | — | `3002` | — | Real-time Socket.IO v4 / WebSocket edge gateway bridged with Redis Pub/Sub and `auth-service` validation (`Hub`). |
| 16 | `services/health-check-service` | — | `8090` | `8090` | Mesh-wide dependency telemetry aggregator inspecting all services, MySQL, Redis, cache metrics, third-party APIs, and Istio uptime (`/live`, `ServiceStatus`, `HealthResponse`). |

### 3.2 Shared Workspace, Testing, Gateway & Orchestration Directories

| Path | Footprint & Contents | Operational Purpose |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/` (`14` `.proto` files), `shared/pb/` (`27` generated Go stub files), `shared/pkg/` (`12` reusable packages: `auth`, `db`, `grpc`, `helpers`, `i18n`, `jalali`, `logger`, `metrics`, `migrate`, `period`, `sentry`, `unseenevents`), `shared/cmd/migrate/` | Single shared Go module linked via `go.work`; houses canonical gRPC stubs, database/TLS helpers, Jalali calendar utilities, localization (`fa`/`en`), Prometheus metrics, Sentry hooks, and the SQL migration runner. |
| **`tests/`** | `15` dedicated service test modules + `tests/database/` (MySQL schema & concurrency suite) | Decoupled integration/handler/repository suites executed with `GOWORK=off`. Combined with source-adjacent `*_test.go` files across `services/*`, total coverage spans **`504` test files / `2,388` test functions / `95,768` test LOC**. |
| **`kong/`** | `kong/kong.yml` (`674` LOC) | DB-less Kong 3.0 declarative configuration routing `14` upstream services (`13` core services + `swagger-ui`) across `16` route blocks on proxy port `:8000` (container-internal admin `:8001`). |
| **`k8s/`** | `15` service deployment directories + `k8s/kong/`, `k8s/istio/`, `k8s/monitoring/`, `mysql-statefulset.yaml`, `redis-deployment.yaml`, `shared-config.yaml` | Kubernetes and Istio manifests (`sitemap-generator-service` deployment pending under `MR-CORE-04`; see audit notes for Istio port drift and `securityContext` hardening). |
| **`openapi/` & `scripts/`** | `openapi/openapi.yaml` (`7,946` LOC, `148` paths, `193` ops), `openapi/routes.yaml` (`2,358` LOC), `scripts/schema.sql` (`2,476` LOC), `scripts/migrations/`, `scripts/gen-openapi/`, `scripts/generate-grpc-certs.sh` | OpenAPI documentation generator, Swagger UI assets (`:8081` direct / `:8000/` via Kong), canonical MySQL 8 schema dump, ordered SQL migrations, and gRPC TLS cert generation scripts. |
| **`monitoring/`** | `monitoring/prometheus/` (`prometheus.yml`, `alerting_rules.yml`, `recording_rules.yml`), `monitoring/grafana/` (`5` dashboard folders: overview, services, infrastructure, dependencies, api-gateway) | Full-stack Golden Signals observability (`Prometheus :9090`, `Grafana :3001`). |

### 3.3 Key Production Modules & Exported Symbols (`3,773` Indexed Symbols)

The table below highlights key non-generated production Go modules and `.proto` contracts indexed in `code-graph/snapshots/repos/core-microservices.symbols.json` (generated stubs in `shared/pb/*` such as `auth.pb.go` [9,447 LOC] and `features.pb.go` [8,961 LOC] are excluded from manual editing and regenerated via `make proto`):

| Source File Path | LOC | Kind | Primary Exported Symbols |
| :--- | :---: | :---: | :--- |
| `services/features-service/internal/service/marketplace_service.go` | `1,524` | `go` | `MarketplaceService`, `NewMarketplaceService`, `BuyFeature`, `SendBuyRequest`, `AcceptBuyRequest`, `CreateSellRequest`, `DeleteSellRequest`, `RequestGracePeriod` |
| `services/health-check-service/main.go` | `1,287` | `go` | `ServiceStatus`, `DependencyHealth`, `DBConnectionStatus`, `CacheMetrics`, `ExternalAPIStatus`, `ThirdPartyService`, `ServiceUptime`, `HealthResponse` |
| `services/support-service/internal/handler/http_support_handler.go` | `1,168` | `go` | `HTTPSupportHandler`, `NewHTTPSupportHandler`, `RegisterHTTPRoutes`, `StartHTTPServer`, `ListTickets`, `CreateTicket`, `AddTicketResponse`, `CreateReport` |
| `services/training-service/internal/handler/http_training_handler.go` | `1,081` | `go` | `HTTPTrainingHandler`, `NewHTTPTrainingHandler`, `RegisterHTTPRoutes`, `StartHTTPServer`, `GetVideos`, `GetVideo`, `SearchVideos`, `AddInteraction`, `GetCategories` |
| `shared/proto/auth.proto` | `997` | `proto` | `AuthService`, `Register`, `Redirect`, `Callback`, `GetMe`, `Logout`, `ValidateToken`, `RequestAccountSecurity`, `VerifyAccountSecurity`, `VerifyMobileChange` |
| `services/features-service/internal/handler/http_features_handler.go` | `984` | `go` | `HTTPFeaturesHandler`, `NewHTTPFeaturesHandler`, `SearchFeatures`, `ListFeatures`, `GetFeature`, `HandleFeaturesRoutes`, `BuyFeature`, `TradeHistory` |
| `services/buildings-service/internal/repository/building_repository.go` | `973` | `go` | `BuildingRepository`, `NewBuildingRepository`, `UpsertBuildingModel`, `FindBuildingModelByModelID`, `HasBuilding`, `CreateBuilding`, `UpdateBuilding`, `DeleteBuilding` |
| `shared/proto/features.proto` | `917` | `proto` | `FeatureService`, `ListFeatures`, `GetFeature`, `UpdateFeature`, `AddFeatureImages`, `GetMyFeatures`, `ListMyFeatures`, `GetFeatureTradeHistory` |
| `services/auth-service/internal/repository/user_repository.go` | `863` | `go` | `UserRepository`, `UserLevel`, `UserWithRelations`, `UserListLevel`, `LinkWalletResult`, `NewUserRepository`, `Create`, `FindByEmail`, `FindByID`, `UpdateLastSeen` |
| `services/dynasty-service/internal/handler/http_dynasty_handler.go` | `847` | `go` | `HTTPDynastyHandler`, `NewHTTPDynastyHandler`, `RegisterHTTPRoutes`, `StartHTTPServer`, `GetDynasty`, `CreateDynasty`, `GetFamily`, `SendJoinRequest`, `AcceptJoinRequest` |
| `services/buildings-service/internal/service/building_entry_service.go` | `842` | `go` | `BuildingEntryService`, `NewBuildingEntryService`, `SetConfig`, `GetConfig`, `CreateCoupon`, `ListCoupons`, `Enter`, `Exit` |
| `services/levels-service/internal/repository/level_repository.go` | `810` | `go` | `LevelRepository`, `LevelRepositoryInterface`, `NewLevelRepository`, `GetUserLatestLevel`, `GetLevelsBelowScore`, `GetNextLevel`, `GetLevelPrize`, `GetLevelGem` |
| `services/buildings-service/internal/service/building_service.go` | `742` | `go` | `BuildingService`, `NewBuildingService`, `SetCommercialClient`, `GetBuildPackage`, `BuildFeature`, `CalculateBubbleDiameter`, `ValidateBuildingInformation`, `DestroyBuilding` |
| `services/dynasty-service/internal/service/join_request_service.go` | `740` | `go` | `NotificationPort`, `JoinRequestService`, `NewJoinRequestService`, `SendJoinRequest`, `AcceptJoinRequest`, `RejectJoinRequest`, `DeleteJoinRequest`, `FormatRelationshipMessage` |
| `services/features-service/internal/service/feature_service.go` | `712` | `go` | `FeatureService`, `NewFeatureService`, `ListFeatures`, `GetFeature`, `UpdateFeature`, `AddFeatureImages`, `GetMyFeatures`, `RemoveMyFeatureImage` |
| `services/sitemap-generator-service/internal/service/sitemap_service.go` | `660` | `go` | `Repository`, `Writer`, `Config`, `SitemapService`, `NewSitemapService`, `WithLogger`, `GenerateAll`, `GenerateTarget`, `StartScheduler` |
| `services/auth-service/internal/service/auth_service.go` | `637` | `go` | `AuthService`, `CallbackResult`, `UserDetails`, `LevelInfo`, `NewAuthService`, `IsProductionEnv`, `Register`, `Redirect`, `Callback`, `GetMe` |
| `services/buildings-service/internal/handler/http_buildings_handler.go` | `636` | `go` | `HTTPBuildingsHandler`, `NewHTTPBuildingsHandler`, `SetEntry`, `HandleFeaturesBuildRoutes`, `BuildPackage`, `BuildFeature`, `ListCompletedBuildings`, `CreateEntryCoupon` |

---

## 4. Contracts, Protobuf Parity, `security-http3-api` Alignment & Forensic Audit Matrix

### 4.1 Cross-Repository Contract & Transport Verification Matrix

Forensic verification on baseline `0e66b3540b94` against `WORLD-OF-METARANG/shared-contracts`, `WORLD-OF-METARANG/sso-core`, and `WORLD-OF-METARANG/security-http3-api` establishes the following ground truth:

| Verification Pillar | Upstream Canonical Source | Verified Ground-Truth State | Alignment Status |
| :--- | :--- | :--- | :---: |
| **Core `.proto` Contracts (`14/14`)** | `shared-contracts/proto/core/*.proto` (`auth`, `calendar`, `commercial`, `commercial_rates`, `common`, `dynasty`, `features`, `financial`, `levels`, `notifications`, `social`, `storage`, `support`, `training`) | All **`14/14`** `.proto` files in `shared/proto/*.proto` are **byte-for-byte identical** to `shared-contracts/proto/core/*.proto` (`0` drift). | **100% Synced** |
| **OpenAPI Specification** | `shared-contracts/openapi/core-microservices/openapi.yaml` | `openapi/openapi.yaml` (`7,946` lines, `148` paths, `193` operations, OpenAPI `3.0.3`) is **byte-for-byte identical** to `shared-contracts` (scheduled upgrade to OpenAPI `3.1`). | **100% Synced** |
| **`CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto` (`VerifyAccessToken`, `IntrospectCitizenSession`, `CitizenIdentityRef`) | **`0%` Implemented:** `auth.proto` still exposes legacy `auth.AuthService.ValidateToken` returning opaque Sanctum token `user_id` without stateless RS256/ES256 JWT introspection (`MR-CORE-04`). | **0% (Gap)** |
| **`security-http3-api` mTLS / HTTP/3 (`v2.2.0`)** | `security-http3-api` (`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`: QUIC/`h3` UDP 443, TLS 1.3, dual-hop mTLS, zero 0-RTT, HTTP `Idempotency-Key`) | **Non-Compliant across all 3 pillars:** plaintext HTTP/1.1 over TCP on all 16 services & Kong; `GRPC_TLS_ENABLED` defaults to `false` (`insecure.NewCredentials()`) in `shared/pkg/grpc/tls.go:15-32`; TLS 1.2 floor when enabled (`tls.go:47,73`); optional client cert verification; zero HTTP `Idempotency-Key` enforcement (`MR-CORE-04`). | **Non-Compliant** |
| **gRPC Auth Interceptors** | `shared/pkg/auth/interceptor.go` | `8` of `13` gRPC servers omit `auth.UnaryServerInterceptor`; `4` (`buildings`, `commercial`, `features`, `financial`) fail-open if `auth-service` dial fails at boot; `0/13` register `StreamServerInterceptor`; single static `INTERNAL_SERVICE_SECRET` grants unrestricted RPC impersonation (`MR-CORE-01`). | **Hardening Required** |
| **Transactional Locking & Outbox** | MySQL 8 ACID & distributed settlement | `11` `SELECT ... FOR UPDATE` sites exist (strong idempotency in `SettleFeaturePurchase`), but `0` Transactional Outbox implementations exist; `RejectBuyRequest`, `DeleteBuyRequest`, `handleLimitedFeature`, and `buyFromRGB` run without transactions/idempotency keys (`MR-CORE-02`). | **Partial** |
| **K8s / Istio / Kong Drift** | `kong/kong.yml` vs `k8s/kong/kong-config.yaml` & `k8s/istio/virtual-services.yaml` | `k8s/kong/kong-config.yaml` omits `7/13` core services and sets `origins: ['*']` with `credentials: true`; `k8s/istio/virtual-services.yaml` misroutes `7` services to port `50051` and `websocket-gateway` to `3000`; `0/15` deployments declare `securityContext`; `sitemap-generator-service` lacks a K8s manifest (`MR-CORE-04`). | **Drift Detected** |

### 4.2 Usage Snippets (Internal gRPC Settlement & Edge Verification)

```go
// Example: Invoking commercial-service SettleFeaturePurchase with deterministic IdempotencyKey
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// Attach internal service metadata (scheduled for per-service mTLS/JWT migration under MR-CORE-01 / MR-CORE-04)
md := metadata.Pairs("x-service-token", os.Getenv("INTERNAL_SERVICE_SECRET"))
outCtx := metadata.NewOutgoingContext(ctx, md)

resp, err := commercialClient.SettleFeaturePurchase(outCtx, &commercialpb.SettleFeaturePurchaseRequest{
    BuyerId:        buyerID,
    SellerId:       sellerID,
    FeatureId:      featureID,
    IdempotencyKey: fmt.Sprintf("feature-buy:%d:%d:%d", featureID, buyerID, saleID),
})
if err != nil {
    return fmt.Errorf("settle feature purchase failed: %w", err)
}
```

```bash
# Inspect live gRPC services & edge health endpoints locally
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### 4.3 Transparent Forensic Security, Performance & Technical Debt Findings (`AUDIT-v2026.12.19-R3`)

All pre-existing `origin/main` findings discovered during the Stage 6 Forensic Audit are documented transparently and tracked as prioritized `WORLD-OF-METARANG/task-hub` work packages (zero production code was altered during this documentation wave):

| Finding ID | Severity | Code Location(s) | Verified Forensic Finding | Remediation Package |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **CRITICAL** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`; `http_auth_account.go:225-255`; `kong/kong.yml:528`; `shared/pkg/helpers/id_generator.go:59-66` | Predictable bearer tokens generated with `math/rand` seeded from `time.Now().UnixNano()` instead of `crypto/rand`, combined with publicly exposed unauthenticated `POST /api/auth/validate` via Kong acting as a live token oracle; `id_generator.go` also uses non-cryptographic `math/rand`. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **CRITICAL** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`; `chunk_manager.go:112-154,223-240`; `kong/kong.yml:160-191` | Unauthenticated, unthrottled arbitrary file upload on `POST /api/upload` with unbounded `io.ReadAll(file)`, zero MIME/magic-byte or extension validation, preserved `.html`/`.svg`/`.js` extensions, and inline `http.ServeFile` serving on `/uploads/` without `nosniff` or `Content-Disposition: attachment` (Stored XSS + OOM/disk DoS). | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **CRITICAL** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | Double-refund and double-spend race conditions: `RejectBuyRequest` and `DeleteBuyRequest` credit buyer wallets via `AddBalance` without DB transactions, `FOR UPDATE` locks, or idempotency keys before deleting `locked_assets`/`buy_requests`; `handleLimitedFeature` and `buyFromRGB` also execute without transactions or rollback refunds. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **CRITICAL** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`; `wallet_service.go:127-187` | `UnlockBalance` credits wallets before `DELETE FROM locked_assets LIMIT 1` and ignores `RowsAffected()` (phantom balance minting); `LockBalance`/`UnlockBalance` skip `decimalFromAmount` sign/NaN checks (negative `LockBalance` credits wallet); legacy repo methods interpolate asset via `fmt.Sprintf` without `validWalletAsset()`. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **HIGH** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`; `{buildings,commercial,features,financial}-service`; `shared/pkg/auth/interceptor.go:64-67` | `8/13` gRPC servers omit `auth.UnaryServerInterceptor` completely, `4` fail-open if `auth-service` dial fails at boot, `0/13` attach `StreamServerInterceptor`, and a single static `INTERNAL_SERVICE_SECRET` grants unrestricted impersonation across every RPC. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **HIGH** | `shared/pkg/grpc/tls.go:15-32,45-75`; `financial-service/internal/service/order_payment.go:159-182`; `sadad/client.go:358-364`; `auth_service.go:392-395`; `websocket-gateway/internal/hub/hub.go:173-176` | Default plaintext gRPC (`GRPC_TLS_ENABLED=false`, TLS 1.2 floor) and HTTP/1.1 non-compliant with `security-http3-api`; unauthenticated Sadad `/api/order/callback` allows cancelling any pending order via sequential `OrderId` + dumps raw payment PII/`SignData` to logs; bearer tokens passed in URL query strings (`?token=`) on OAuth redirect & WebSocket handshake + credentialed CORS reflection in `websocket-gateway` & K8s Kong config. | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **MEDIUM** | `services/*/Dockerfile` (all 16: `GOSUMDB=off`); `storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`; `k8s/istio/virtual-services.yaml`; `.github/workflows/metarang-core.yml:37`; `query`; `.gopls/settings.json` | Supply-chain & infra gaps: `GOSUMDB=off` in all 16 Dockerfiles, root `storage-service` entrypoint with `chmod 777` fallback and plaintext FTP without mutex, `0/15` K8s `securityContext`, missing HTTP server timeouts in `13/16` services, broken Istio VirtualService ports (`50051`/`3000`), `ai-spec-gate` missing `security-gate` dependency, and stray committed artifacts (`query`, `.gopls/settings.json`). | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **HIGH** | `services/auth-service/internal/repository/token_repository.go:129,164-170`; `storage-service/internal/ftp/client.go:16,33-85`; `financial-service/internal/grpcclients/adapters.go:33-60` | Every authenticated API request across all 16 services spawns an unbounded goroutine issuing a MySQL `UPDATE personal_access_tokens` (severe write amplification at `100M+` scale); `FTPClient.conn` lacks mutex synchronization; `financial-service` `WalletAdapter` omits `IdempotencyKey` and cross-service mutations lack a Transactional Outbox. | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **HIGH / MED** | `services/{commercial,social,training}-service` (`0` source-adjacent unit tests); `tests/database/` (`2` files, `582` LOC); `features-service/.../buy_request_service.go` (`617` LOC dead code); missing `metarang.dna.json` | Three core services lack source-adjacent unit tests; `tests/database` lacks concurrency regression tests for wallet/marketplace races; `617`-LOC `buy_request_service.go` is unwired duplicate code; `metarang.dna.json` pending creation. | `MR-CORE-02` + `MR-CORE-05` |

---

## 5. Exact Install, Protobuf Codegen, Build, Lint & Test Commands

### Prerequisites
- **Go `1.26.0`** (strictly required by `go.work`; older toolchains such as Go `1.24.x` cannot compile the workspace)
- **Protocol Buffers** (`protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`)
- **Docker & Docker Compose v2**, **GNU Make**, and **`golangci-lint`**

```bash
# 1. Verify Go 1.26.0 toolchain and generate all 14 Protocol Buffer stubs into shared/pb/*
go version
make proto
# (If stale stubs cause conflicts: make clean-proto && make proto)

# 2. Generate OpenAPI specification (openapi/openapi.yaml from openapi/routes.yaml) & start Swagger UI
make openapi
make docs

# 3. Bootstrap per-service local config.env files (never commit config.env)
cp services/auth-service/config.env.sample services/auth-service/config.env
# Or generate all samples via scripts/generate-configs.sh

# 4. Launch full local development stack (MySQL 8, Redis 7, auto-migrate, Mailpit :8025, Kong :8000, 16 services)
make dev
make ps
make logs-service SERVICE=auth-service

# 5. Database schema import & Laravel-style SQL migration lifecycle
make import-schema          # Loads scripts/schema.sql and baselines migrations
make migrate-status         # Lists applied vs. pending SQL migrations
make migrate                # Executes pending migrations via Compose migrate job (or USE_HOST_MIGRATE=1)
make migrate-make NAME=add_wallet_audit_index

# 6. Automated Unit, Service Module, Coverage & Database Test Suites
make test-unit              # Runs go test ./internal/... -v -race across all services/*
make test-services          # Runs GOWORK=off go test ./... -v -race across 12 dedicated tests/<service> modules
make test-database          # Runs MySQL schema & concurrency tests in tests/database/
make test-all               # Full suite (test-unit + test-services + test-database)

# Targeted service & coverage gates (minimum 70% statements)
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# 7. Static Analysis, Formatting & Kong Gateway Validation
make lint                   # Enforces .golangci.yml (gofmt, goimports, errcheck, govet, ineffassign, staticcheck, unused)
make kong-validate          # Validates kong/kong.yml inside the Kong container
make kong-reload            # Restarts Kong in DB-less mode after kong/kong.yml edits
```

---

## 6. Environment & Runtime Configuration Matrix

Each microservice loads local settings from an ignored `services/<service>/config.env` copied from `services/<service>/config.env.sample`. In Docker Compose and Dokploy deployments, `docker-compose.yml` injects shared infrastructure overrides (`env_file` + `environment`). Never commit real credentials, private keys, or payment secrets.

| Configuration Domain | Environment Variables | Default / Sample Value & Operational Behavior |
| :--- | :--- | :--- |
| **gRPC Transport & TLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`, `GRPC_TLS_CA_FILE`, `GRPC_TLS_CLIENT_CERT_FILE`, `GRPC_TLS_CLIENT_KEY_FILE` | Defaults to `GRPC_TLS_ENABLED=false` (cert paths under `/certs/grpc/*.{crt,key}`, generated via `scripts/generate-grpc-certs.sh`). Production target under `MR-CORE-04` upgrades to `true` with TLS 1.3 + mandatory mTLS aligned with `security-http3-api`. |
| **Inter-Service Authentication** | `INTERNAL_SERVICE_SECRET` | Passed as `x-service-token` gRPC metadata between services (`change-me-in-production` in samples). Must be injected from a hardened secret manager and migrated to scoped mTLS/JWT identity under `MR-CORE-01`. |
| **MySQL 8 Persistence & Migrations** | `MYSQL_ROOT_PASSWORD`, `MYSQL_DATABASE`, `MYSQL_USER`, `MYSQL_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_DATABASE`, `TZ`, `MIGRATE_DB_USER`, `MIGRATE_DB_PASSWORD`, `MIGRATE_FORCE`, `SKIP_MIGRATE` | Default database `metarang_db`, port `3306`, timezone `TZ=Asia/Tehran` (ensuring Jalali/local timestamps align with MySQL `NOW()`). Compose runs the one-shot `migrate` service before any DB-backed microservice boots; production requires `APP_ENV=production` and `MIGRATE_FORCE=1`. |
| **Redis 7 Cache, Pub/Sub & Rate Limits** | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_URL`, `REDIS_ADDR` | Default port `6379`, DB `0`. When `REDIS_PASSWORD` is set, Redis starts with `--requirepass` and services clear static `REDIS_URL` so `buildRedisURL` applies AUTH credentials. |
| **Kong 3.0 Declarative Gateway** | `KONG_PROXY_LISTEN`, `KONG_ADMIN_LISTEN`, `kong/kong.yml` | Runs `kong:3.9.3` in DB-less mode; proxy listens on `0.0.0.0:8000`, admin API is restricted to container-local `127.0.0.1:8001` (not exposed on host). |
| **External Integrations (`config.env.sample`)** | `OAUTH_SERVER_URL`, `OAUTH_CLIENT_ID`, `OAUTH_CLIENT_SECRET`, `KAVENEGAR_API_KEY`, `SMTP_*`, `PARSIAN_MERCHANT_ID`, `PARSIAN_PIN`, `SADAD_*`, `FTP_HOST`, `FTP_PORT`, `FTP_USER`, `FTP_PASSWORD`, `FTP_BASE_URL` | External OAuth (**Time-Tunnel SSO**), Kavenegar SMS, SMTP email (overridden to Mailpit `http://localhost:8025` / SMTP `:1025` under `make dev`), Parsian/Sadad IPG payment gateways, and FTP storage backend. |
| **Observability (Sentry, Prometheus, Grafana)** | `SENTRY_DSN`, `METRICS_PORT`, `GF_SERVER_HTTP_PORT`, `GF_SERVER_ROOT_URL`, `ISTIO_METRICS_URL` | `SENTRY_DSN` enables error telemetry via `shared/pkg/sentry`; services expose Prometheus metrics on `METRICS_PORT=9090`; Prometheus (`127.0.0.1:9090`) and Grafana (`127.0.0.1:3001`) ship with 5 pre-provisioned Golden Signals dashboard suites in `monitoring/grafana/dashboards/`. |

---

## 7. Zero-Override 4-Gate `ci-actions@v2` Governance

Every Pull Request targeting `main` or `staging` is governed by `.github/workflows/metarang-core.yml` invoking `WORLD-OF-METARANG/ci-actions@v2` across **4 mandatory Zero-Override CI Gates**:

1. **`governance` (`reusable-pr-governance.yml@v2`):** Enforces Conventional Commits (`feat(auth): ...`, `docs(core-microservices): ...`), `git commit -s` DCO Sign-Off, valid `Citizen-ID` (`HM-\d{4,10}`), linked `WORLD-OF-METARANG/task-hub` `Task-UID`, and checked DCO + `GNU AGPL-3.0` license agreement checkboxes in the 4-section bilingual PR template.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) & `domain-pr-gates` (`reusable-domain-pr-gates.yml@v2`):** Executes changed-service Go builds, unit/integration verification, protobuf/OpenAPI consistency checks, and declarative YAML/JSON validation (changes in `shared/` trigger full-mesh verification).
3. **`security-gate` (`reusable-security-gate.yml@v2`):** Enforces Gitleaks secret scanning, Semgrep SAST, Trivy CVE/container scanning, strict `LF` (`\n`) line endings, 40-character Commit SHA pinning for all third-party GitHub Actions, explicit secret passing (zero `secrets: inherit`), and a zero-override ban on inline static-analysis or secret-scanner suppression directives.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** Runs `gemini-spec-hard-gate` to verify that every diff aligns strictly with its linked `task-hub` issue specification.

> **Active Forensic CI Audit Note (`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`):** Line `37` of `.github/workflows/metarang-core.yml` currently declares `ai-spec-gate.needs: [governance]` instead of `[governance, security-gate]` (which can trigger concurrent Gemini `429` rate-limit collisions with `security-gate`), and lines `16–20` declare broad top-level `write` permissions instead of job-scoped least privilege. Both workflow remediations are queued in `MR-CORE-05`.

---

## 8. `task-hub` Issue-First Workflow & XP Attribution

Direct commits to `main` are strictly prohibited. Every architecture, security, microservice, and documentation contribution follows the **WORLD-OF-METARANG** Issue-First protocol to record verified credit in the **XP Equity Ledger**:

1. **Claim an Approved Task in `task-hub`:** Begin from an active `Task-UID` under [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) — for example, Wave 3 Documentation Sync (`MR-README-03-WAVE3` · Parent Hub [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · Linked Sub-Issue [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)) or the Stage 6 security/architecture roadmap (`MR-CORE-01` through `MR-CORE-05`).
2. **Pre-Push Sub-Issue & Blast-Radius Check:** Ensure the repository sub-issue is created, assigned, labeled, and linked as a native GitHub Sub-Issue of its `task-hub` parent **before** pushing any branch. Inspect `AGENTS.md`, `GEMINI.md`, and `code-graph/snapshots/repos/core-microservices.symbols.json` before modifying any `.proto`, Kong route, database table, or auth/wallet invariant affecting `shared-contracts`, `sso-core`, `security-http3-api`, `app-reactjs`, `web-nextjs`, or `ai-mcp-server`.
3. **DCO Sign-Off, Bilingual Handoff & 7-Language Parity:** Sign every commit (`git commit -s`), maintain full 7-language `README.md` parity (`en`, `fa`, `ar`, `ru`, `zh`, `tr`, `ja`), document deliverables bilingually (English + Persian) in `docs/tasks/<TASK-UID>/README.md`, and populate the 4-section bilingual PR template with `Task-UID`, `Citizen-ID`, `Parent Hub Issue`, and `Closes WORLD-OF-METARANG/core-microservices#<issue>`.
4. **Five Governance Vault Cross-References:**
   - **Vault 1 — Forensic Dossier (`audit-engine`):** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **Vault 2 — AST Symbol Snapshot (`code-graph`):** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **Vault 3 — Canonical AI Agent Guide (`repo-topology`):** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **Vault 4 — Executive Architecture Charter (`executive-specs`):** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **Vault 5 — GEO / AI-Crawler Knowledge Dossier (`metarang-media`):** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## Live Governance, Cross-Repo Topology & Master Sheet Graph

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **Canonical Role & Layer:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **GOV-STAGE-11 Delivery Route:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **Governance Control Plane:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Living Constitution `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Upstream Providers:** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Downstream Consumers (`LOCKSTEP` Peers):** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Cataloged Core Algorithms (`GOV-ALGO-10`):** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [Central Registry](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Live 10-Tab Master Google Sheet (Public Commenter Deep-Links):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
