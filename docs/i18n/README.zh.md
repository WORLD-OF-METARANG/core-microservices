<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div dir="ltr" lang="zh-CN" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="zh-CN" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**官方语言 (7/7):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)
> **架构定位 (`backend-distributed` · `REPO-019`):** **Metarang 国际开源元宇宙**的 Tier-0 宪法级 Go 1.26.0 微服务主干（`go.work`：16 个可独立部署服务 + `shared/` 模块），统一整合 14 个核心 Protocol Buffers 契约、Kong 3.0 声明式边缘路由、Socket.IO v4 实时发布订阅、MySQL 8 事务账本、Redis 7 与 Kubernetes/Istio 编排体系。
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `core-microservices` (`REPO-019`)

面向 40 仓库超大规模开源元宇宙生态 **Metarang 国际开源元宇宙**（`GNU AGPL-3.0`）的 **Tier-0 宪法级 Go 微服务主干**，基于 Go **1.26.0** 多模块工作区（`go.work`）构建，为超过 `100M+` 全球公民提供身份认证、虚拟土地市场、商业钱包账本、3D 建筑建造、公民等级晋升、家族王朝、支付结算、多渠道通知、文件存储与实时事件流等核心后端能力。

> **宪法级许可证与历史文档勘误声明：** 本仓库正式采用 **`GNU AGPL-3.0`** 开源协议（`AGPL-3.0-only`，以 [`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE) 为准）。旧版 `README.md` 曾错误声明 `"Proprietary - metarang Platform"`，遗漏了 3 个活跃服务（`buildings-service`、`social-service`、`health-check-service`），并将依赖版本错标为 `Go 1.21+` 而非当前 `go.work` 强制要求的 **`Go 1.26.0`** 工具链。本文所有指标、端口、契约状态与审计结论均基于基准提交 `0e66b3540b94a59cdce52fe5ea94067404e1f8f3`（`AUDIT-v2026.12.19-R3`）直接验证。

---

## 1. 架构定位与四维治理分类表 (4D Taxonomy)

`WORLD-OF-METARANG/core-microservices`（`REPO-019`）承载 Metarang 平台的核心事务、业务领域与实时后端平面。上游契约由 `WORLD-OF-METARANG/shared-contracts` 统一治理，身份联邦对接**时间隧道统一身份认证 (Time-Tunnel SSO)**（`WORLD-OF-METARANG/sso-core`），传输安全向 `WORLD-OF-METARANG/security-http3-api` 对齐，下游门户与边缘代理（`app-reactjs`、`web-nextjs`、`admin-panel`、`ai-mcp-server`）通过 Kong 3.0 与 `websocket-gateway` 消费公开接口。

| 治理维度 | 源码核验基准值 (Ground-Truth) | 权威证据来源 |
| :--- | :--- | :--- |
| **仓库 ID 与工作区** | `REPO-019` · `WORLD-OF-METARANG/core-microservices`（`go.work`：16 个服务 + `shared`，`go1.26.0`） | `go.work`、`audit-engine/catalog/index-40-repos.json` |
| **维度 1 — 学科分支** | `backend-distributed`（后端与分布式系统） | `audit-engine/catalog/index-40-repos.json` |
| **维度 2 — 执行平面** | `Backend-Go-Laravel`（`go-grpc-rest-kong-istio-mesh`） | `audit-engine/catalog/index-40-repos.json` |
| **维度 3 — 关键性等级** | `Tier-0-Constitutional`（零级宪法核心） | `audit-engine/catalog/index-40-repos.json` |
| **维度 4 — 审计版本与就绪度** | `AUDIT-v2026.12.19-R3` · 审计就绪度 **`95%`** | `audit-engine` 深度取证档案库（`stage6-backend`） |
| **基准提交 SHA (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **许可证与代码归属** | **`GNU AGPL-3.0`**（`AGPL-3.0-only`，正式纠正旧 README 错误的 `'Proprietary'` 表述）· 全局 CODEOWNER `@hosseinqadiri` | `LICENSE`、`.github/CODEOWNERS` |
| **代码库规模** | **`1,335`** 个受控文件（`0` 个 `.pyc` 二进制）· **`169,896`** 行非测试代码（总代码 **`265,664`** 行，涵盖 `645` 个非测试模块） | Git 与 AST 直接扫描 |
| **公开 API 导出面** | 跨 **`645`** 个非测试源码/工作流模块索引 **`3,773`** 个符号（`14` 个 `.proto` 契约、`148` 条 OpenAPI 路径 / `193` 个操作） | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **自动化测试套件** | **`504`** 个测试文件（`95,768` 行测试代码、**`2,388`** 个顶层 `Test*`/`Benchmark*`/`Fuzz*` 函数、约 `1,305` 个 `t.Run` 子测试）；需 Go `1.26.0` 工具链 | 直接测试扫描（`services/*` 与 `tests/*`） |
| **原子锁对等仓库 (`Atomic-Lock Peers`)** | `shared-contracts`、`sso-core`、`security-http3-api`、`ai-mcp-server`、`app-reactjs`、`web-nextjs`、`ci-actions` | 跨仓库依赖网格 |
| **映射 Bale 协作群组** | `repo:core-microservices`（`team_chat_id: 5703121948`） | `github-bale-router/kv-seed.json` |

---

## 2. 跨仓库架构与执行拓扑

所有公网 HTTP/REST API 流量均终结于声明式 **Kong 3.0 边缘网关**（`kong/kong.yml`：14 个上游服务、16 个路由块并结合 Redis 限流），实时状态推送经由基于 Redis Pub/Sub 的 **Socket.IO v4**（`websocket-gateway :3002`）分发。服务间内部通信统一通过 `shared/pb/*` 生成的 **gRPC** 存根执行，数据持久化于共享 **MySQL 8** 关系模式（`scripts/schema.sql` 与 Laravel 风格有序 SQL 迁移）。

### 2.1 跨仓库拓扑与爆炸半径图

```mermaid
flowchart LR
    subgraph Edge["公网边缘与实时入口"]
        KONG["Kong 3.0 网关 (kong/kong.yml)\n14 服务 · 16 路由块 · Redis 限流"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 个 Go 微服务 (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\n令牌 · KYC · 钱包绑定"]
        COMM["commercial-service (50052 / 8067)\n钱包账本 · 锁定资产 · 汇率"]
        FIN["financial-service (50062 / 8065)\n商城订单 · Sadad / Parsian 支付"]
        FEAT["features-service (50053 / 8062)\n土地所有权 · 交易市场 · 收益"]
        STOR["storage-service (50060 / 8059)\n分片上传 · 本地 / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["持久化与跨仓库契约"]
        MYSQL["MySQL 8 共享模式\n(scripts/schema.sql)"]
        REDIS["Redis 7\n缓存 · Pub/Sub · 限流"]
        SC["shared-contracts\n14 核心 Proto (100% 同步)\nauth_bridge.proto (0% 实现)"]
        H3["security-http3-api\n目标 QUIC/h3 + TLS 1.3 mTLS"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "契约基准" .-> CoreMesh
    H3 -. "mTLS/h3 策略缺口" .-> KONG
```

### 2.2 业务执行时序图（虚拟土地购买与幂等钱包结算）

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as 公民客户端 (app-reactjs / web-nextjs)
    participant Kong as Kong 3.0 边缘网关 (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (Bearer Token)
    Kong->>Feat: 转发 HTTP/1.1 请求
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: SHA-256 令牌查询 + 异步 UPDATE last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: 排序 UserID 锁 + wallet_mutation_operations + 借记/贷记
    Comm-->>Feat: 结算成功 (Settlement OK)
    Feat->>DB: 更新所有权 + COMMIT (无 Transactional Outbox)
    Feat->>DB: 发布 Redis feature-status 事件
    Feat-->>Citizen: 200 OK 土地所有权转移完成
```

---

## 3. 代码库解剖、完整 16 服务目录与核心导出符号

每个微服务严格遵循分层依赖方向：`transport handler (gRPC 和/或 HTTP) -> service (业务规则) -> repository (数据持久化/外部适配器)`。跨服务交互仅通过 gRPC 客户端与 `shared/pb/` 生成存根完成，严禁直接导入其他服务的 `internal` 包。

### 3.1 完整 16 微服务目录与端口映射表 (`go.work`)

| 序号 | 服务目录 | gRPC 端口 | HTTP / WS 端口 | 监控端口 | 核心领域职责与关键组件 |
| :---: | :--- | :---: | :---: | :---: | :--- |
| 1 | `services/auth-service` | `50051` | `8066` | `9090` | 身份认证、OAuth/SSO 回调、Bearer 令牌、KYC、手机号变更验证、钱包绑定与账户安全（`AuthService`、`UserRepository`、`TokenRepository`）。 |
| 2 | `services/commercial-service` | `50052` | `8067` | `9090` | 多币种钱包、土地购买原子结算（`SettleFeaturePurchase`）、锁定资产（`LockBalance`/`UnlockBalance`）、推荐返佣与汇率管理。 |
| 3 | `services/features-service` | `50053` | `8062` | `9090` | 虚拟土地地块（`features`）、市场买卖挂单、宽限期、按小时收益与 RGB 定价（`FeatureService`、`MarketplaceService`、`HTTPFeaturesHandler`）。 |
| 4 | `services/levels-service` | `50054` | `8061` | `9090` | 公民等级晋升、积分阈值、等级奖励与宝石、活动与挑战（`LevelRepository`）。 |
| 5 | `services/dynasty-service` | `50055` | `8068` | `9090` | 公民王朝体系、家族谱系树、成员加入申请与王朝土地关联（`HTTPDynastyHandler`、`JoinRequestService`）。 |
| 6 | `services/support-service` | `50056` | `8070` | `9090` | 工单系统、违规举报、审核备注、用户事件与附件上传（`HTTPSupportHandler`）。 |
| 7 | `services/training-service` | `50057` | `8069` | `9090` | 教学视频、分类目录、评论、检索与学习互动（`HTTPTrainingHandler`）。 |
| 8 | `services/notifications-service` | `50058` | `8063` | `9090` | 站内通知、Kavenegar 短信投递与 SMTP / Mailpit 邮件发送的多渠道通知引擎。 |
| 9 | `services/calendar-service` | `50059` | `8060` | `9090` | 平台日历事件、波斯历（Jalali）排期与公民事件互动。 |
| 10 | `services/storage-service` | `50060` | `8059` | `9090` | 分片文件上传、本地 `/uploads/` 分发与上游 FTP 存储同步（`ChunkManager`、`FTPClient`）。*（注：未设置 `GRPC_PORT` 时 `main.go` 兜底值为 `50059`，Compose 与 `config.env.sample` 绑定 `50060`。）* |
| 11 | `services/social-service` | `50061` | `8064` | `9090` | 社交资料、关注关系、动态流与社区挑战。 |
| 12 | `services/financial-service` | `50062` | `8065` | `9090` | 商城订单、Parsian 与 Sadad IPG 支付网关结账/回调及财务交易流水（`OrderPaymentService`、`SadadClient`、`WalletAdapter`）。 |
| 13 | `services/buildings-service` | `50063` | `8072` | `9090` | 3D 建筑模型、施工资源包、气泡直径计算、进入权限配置与优惠券（`BuildingRepository`、`BuildingService`、`BuildingEntryService`、`HTTPBuildingsHandler`）。 |
| 14 | `services/sitemap-generator-service` | — | `8071` | `9090` | 定时 XML 站点地图生成（每 3 小时刷新至 `/opt/metarang/sitemaps`）与 HTTP 健康端点（`SitemapService`、`GenerateAll`、`StartScheduler`）。 |
| 15 | `services/websocket-gateway` | — | `3002` | — | 对接 Redis Pub/Sub 与 `auth-service` 令牌校验的实时 Socket.IO v4 / WebSocket 边缘网关（`Hub`）。 |
| 16 | `services/health-check-service` | — | `8090` | `8090` | 全网依赖健康度遥测聚合器，监控所有微服务、MySQL、Redis、缓存指标、第三方 API 与 Istio 可用性（`/live`、`ServiceStatus`、`HealthResponse`）。 |

### 3.2 共享工作区、测试、网关与编排目录

| 路径 | 规模与内容 | 运维与工程职责 |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/`（`14` 个 `.proto`）、`shared/pb/`（`27` 个生成存根）、`shared/pkg/`（`12` 个复用包：`auth`、`db`、`grpc`、`helpers`、`i18n`、`jalali`、`logger`、`metrics`、`migrate`、`period`、`sentry`、`unseenevents`）、`shared/cmd/migrate/` | 通过 `go.work` 链接的共享 Go 模块，提供权威 gRPC 存根、数据库/TLS 工具、波斯历工具、`fa`/`en` 本地化、Prometheus 指标、Sentry 钩子与 SQL 迁移执行器。 |
| **`tests/`** | `15` 个独立服务测试模块 + `tests/database/`（MySQL 模式与并发测试套件） | 通过 `GOWORK=off` 运行的解耦集成、处理器与仓储测试。与 `services/*` 中的单元测试合计覆盖 **`504` 个测试文件 / `2,388` 个测试函数 / `95,768` 行测试代码**。 |
| **`kong/`** | `kong/kong.yml`（`674` 行） | 无数据库（DB-less）Kong 3.0 声明式配置，在代理端口 `:8000` 上将 `16` 个路由块分发至 `14` 个上游服务（`13` 个核心服务 + `swagger-ui`，容器内部管理端口 `:8001`）。 |
| **`k8s/`** | `15` 个服务部署目录 + `k8s/kong/`、`k8s/istio/`、`k8s/monitoring/`、`mysql-statefulset.yaml`、`redis-deployment.yaml`、`shared-config.yaml` | Kubernetes 与 Istio 编排清单（`sitemap-generator-service` 部署在 `MR-CORE-04` 补齐；Istio 端口漂移与 `securityContext` 加固见审计矩阵）。 |
| **`openapi/` 与 `scripts/`** | `openapi/openapi.yaml`（`7,946` 行、`148` 路径、`193` 操作）、`openapi/routes.yaml`（`2,358` 行）、`scripts/schema.sql`（`2,476` 行）、`scripts/migrations/`、`scripts/gen-openapi/`、`scripts/generate-grpc-certs.sh` | OpenAPI 文档生成器、Swagger UI（直连 `:8081` / 经 Kong `:8000/`）、权威 MySQL 8 架构转储、有序 SQL 迁移与 gRPC TLS 证书生成脚本。 |
| **`monitoring/`** | `monitoring/prometheus/`（`prometheus.yml`、`alerting_rules.yml`、`recording_rules.yml`）、`monitoring/grafana/`（`5` 类仪表盘目录：overview、services、infrastructure、dependencies、api-gateway） | 全栈黄金信号可观测性（`Prometheus :9090`、`Grafana :3001`）。 |

### 3.3 核心生产模块与导出符号表（共 `3,773` 个索引符号）

下表列出 `code-graph/snapshots/repos/core-microservices.symbols.json` 中索引的核心手写 Go 模块与 `.proto` 契约（`shared/pb/*` 中的自动生成代码如 `auth.pb.go` [9,447 行] 与 `features.pb.go` [8,961 行] 禁止手工修改，需通过 `make proto` 重新生成）：

| 源文件路径 | LOC | 类型 | 主要导出符号 |
| :--- | :---: | :---: | :--- |
| `services/features-service/internal/service/marketplace_service.go` | `1,524` | `go` | `MarketplaceService`、`NewMarketplaceService`、`BuyFeature`、`SendBuyRequest`、`AcceptBuyRequest`、`CreateSellRequest`、`DeleteSellRequest`、`RequestGracePeriod` |
| `services/health-check-service/main.go` | `1,287` | `go` | `ServiceStatus`、`DependencyHealth`、`DBConnectionStatus`、`CacheMetrics`、`ExternalAPIStatus`、`ThirdPartyService`、`ServiceUptime`、`HealthResponse` |
| `services/support-service/internal/handler/http_support_handler.go` | `1,168` | `go` | `HTTPSupportHandler`、`NewHTTPSupportHandler`、`RegisterHTTPRoutes`、`StartHTTPServer`、`ListTickets`、`CreateTicket`、`AddTicketResponse`、`CreateReport` |
| `services/training-service/internal/handler/http_training_handler.go` | `1,081` | `go` | `HTTPTrainingHandler`、`NewHTTPTrainingHandler`、`RegisterHTTPRoutes`、`StartHTTPServer`、`GetVideos`、`GetVideo`、`SearchVideos`、`AddInteraction`、`GetCategories` |
| `shared/proto/auth.proto` | `997` | `proto` | `AuthService`、`Register`、`Redirect`、`Callback`、`GetMe`、`Logout`、`ValidateToken`、`RequestAccountSecurity`、`VerifyAccountSecurity`、`VerifyMobileChange` |
| `services/features-service/internal/handler/http_features_handler.go` | `984` | `go` | `HTTPFeaturesHandler`、`NewHTTPFeaturesHandler`、`SearchFeatures`、`ListFeatures`、`GetFeature`、`HandleFeaturesRoutes`、`BuyFeature`、`TradeHistory` |
| `services/buildings-service/internal/repository/building_repository.go` | `973` | `go` | `BuildingRepository`、`NewBuildingRepository`、`UpsertBuildingModel`、`FindBuildingModelByModelID`、`HasBuilding`、`CreateBuilding`、`UpdateBuilding`、`DeleteBuilding` |
| `shared/proto/features.proto` | `917` | `proto` | `FeatureService`、`ListFeatures`、`GetFeature`、`UpdateFeature`、`AddFeatureImages`、`GetMyFeatures`、`ListMyFeatures`、`GetFeatureTradeHistory` |
| `services/auth-service/internal/repository/user_repository.go` | `863` | `go` | `UserRepository`、`UserLevel`、`UserWithRelations`、`UserListLevel`、`LinkWalletResult`、`NewUserRepository`、`Create`、`FindByEmail`、`FindByID`、`UpdateLastSeen` |
| `services/dynasty-service/internal/handler/http_dynasty_handler.go` | `847` | `go` | `HTTPDynastyHandler`、`NewHTTPDynastyHandler`、`RegisterHTTPRoutes`、`StartHTTPServer`、`GetDynasty`、`CreateDynasty`、`GetFamily`、`SendJoinRequest`、`AcceptJoinRequest` |
| `services/buildings-service/internal/service/building_entry_service.go` | `842` | `go` | `BuildingEntryService`、`NewBuildingEntryService`、`SetConfig`、`GetConfig`、`CreateCoupon`、`ListCoupons`、`Enter`、`Exit` |
| `services/levels-service/internal/repository/level_repository.go` | `810` | `go` | `LevelRepository`、`LevelRepositoryInterface`、`NewLevelRepository`、`GetUserLatestLevel`、`GetLevelsBelowScore`、`GetNextLevel`、`GetLevelPrize`、`GetLevelGem` |
| `services/buildings-service/internal/service/building_service.go` | `742` | `go` | `BuildingService`、`NewBuildingService`、`SetCommercialClient`、`GetBuildPackage`、`BuildFeature`、`CalculateBubbleDiameter`、`ValidateBuildingInformation`、`DestroyBuilding` |
| `services/dynasty-service/internal/service/join_request_service.go` | `740` | `go` | `NotificationPort`、`JoinRequestService`、`NewJoinRequestService`、`SendJoinRequest`、`AcceptJoinRequest`、`RejectJoinRequest`、`DeleteJoinRequest`、`FormatRelationshipMessage` |
| `services/features-service/internal/service/feature_service.go` | `712` | `go` | `FeatureService`、`NewFeatureService`、`ListFeatures`、`GetFeature`、`UpdateFeature`、`AddFeatureImages`、`GetMyFeatures`、`RemoveMyFeatureImage` |
| `services/sitemap-generator-service/internal/service/sitemap_service.go` | `660` | `go` | `Repository`、`Writer`、`Config`、`SitemapService`、`NewSitemapService`、`WithLogger`、`GenerateAll`、`GenerateTarget`、`StartScheduler` |
| `services/auth-service/internal/service/auth_service.go` | `637` | `go` | `AuthService`、`CallbackResult`、`UserDetails`、`LevelInfo`、`NewAuthService`、`IsProductionEnv`、`Register`、`Redirect`、`Callback`、`GetMe` |
| `services/buildings-service/internal/handler/http_buildings_handler.go` | `636` | `go` | `HTTPBuildingsHandler`、`NewHTTPBuildingsHandler`、`SetEntry`、`HandleFeaturesBuildRoutes`、`BuildPackage`、`BuildFeature`、`ListCompletedBuildings`、`CreateEntryCoupon` |

---

## 4. 契约、Protobuf 一致性、`security-http3-api` 对齐与深度取证审计矩阵

### 4.1 跨仓库契约与传输层核验矩阵

在基准提交 `0e66b3540b94` 上针对 `WORLD-OF-METARANG/shared-contracts`、`WORLD-OF-METARANG/sso-core` 及 `WORLD-OF-METARANG/security-http3-api` 的取证核验结果如下：

| 核验维度 | 上游权威来源 | 已核验的实际状态 | 对齐状态 |
| :--- | :--- | :--- | :---: |
| **核心 `.proto` 契约 (`14/14`)** | `shared-contracts/proto/core/*.proto`（`auth`、`calendar`、`commercial`、`commercial_rates`、`common`、`dynasty`、`features`、`financial`、`levels`、`notifications`、`social`、`storage`、`support`、`training`） | `shared/proto/*.proto` 全部 **`14/14`** 个文件与 `shared-contracts/proto/core/*.proto` **逐字节完全一致**（`0` 漂移）。 | **100% 同步** |
| **OpenAPI 规范** | `shared-contracts/openapi/core-microservices/openapi.yaml` | `openapi/openapi.yaml`（`7,946` 行、`148` 条路径、`193` 个操作、OpenAPI `3.0.3`）与 `shared-contracts` **逐字节一致**（目标升级至 OpenAPI `3.1`）。 | **100% 同步** |
| **`CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto`（`VerifyAccessToken`、`IntrospectCitizenSession`、`CitizenIdentityRef`） | **`0%` 实现：** `auth.proto` 仍暴露遗留的 `auth.AuthService.ValidateToken`（基于不透明 Sanctum 令牌返回 `user_id`），尚未实现无状态 RS256/ES256 JWT 自省（`MR-CORE-04`）。 | **0%（缺口）** |
| **`security-http3-api` mTLS / HTTP/3 (`v2.2.0`)** | `security-http3-api`（`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`：UDP 443 QUIC/`h3`、TLS 1.3、双跳 mTLS、禁用 0-RTT、HTTP `Idempotency-Key`） | **三大支柱均未达标：** 所有 16 个服务与 Kong 均使用明文 TCP HTTP/1.1；`shared/pkg/grpc/tls.go:15-32` 默认 `GRPC_TLS_ENABLED=false`（`insecure.NewCredentials()`）；启用后下限仅为 TLS 1.2（`tls.go:47,73`）；客户端证书校验可选且未强制 HTTP `Idempotency-Key`（`MR-CORE-04`）。 | **未合规** |
| **gRPC 认证拦截器覆盖** | `shared/pkg/auth/interceptor.go` | `8/13` 个 gRPC 服务完全省略 `auth.UnaryServerInterceptor`；`4` 个服务（`buildings`、`commercial`、`features`、`financial`）启动拨号 `auth-service` 失败时 Fail-Open；`0/13` 注册 `StreamServerInterceptor`；单一静态 `INTERNAL_SERVICE_SECRET` 可跨所有 RPC 任意冒充身份（`MR-CORE-01`）。 | **需加固** |
| **事务锁与 Outbox 模式** | MySQL 8 ACID 与分布式结算 | 存在 `11` 处 `SELECT ... FOR UPDATE`（`SettleFeaturePurchase` 具备强幂等性），但存在 `0` 处 Transactional Outbox 实现；`RejectBuyRequest`、`DeleteBuyRequest`、`handleLimitedFeature` 与 `buyFromRGB` 缺少事务与幂等键（`MR-CORE-02`）。 | **部分达标** |
| **K8s / Istio / Kong 配置漂移** | `kong/kong.yml` 对比 `k8s/kong/kong-config.yaml` 与 `k8s/istio/virtual-services.yaml` | `k8s/kong/kong-config.yaml` 遗漏 `7/13` 个核心服务且将 `origins: ['*']` 与 `credentials: true` 并用；`k8s/istio/virtual-services.yaml` 将 `7` 个服务错路由至 `50051` 且将 `websocket-gateway` 路由至 `3000`；`0/15` 部署配置 `securityContext`；`sitemap-generator-service` 缺少 K8s 清单（`MR-CORE-04`）。 | **存在漂移** |

### 4.2 使用示例（内部 gRPC 结算与边缘健康检查）

```go
// 示例：使用确定性 IdempotencyKey 调用 commercial-service 的 SettleFeaturePurchase
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// 附加内部服务元数据（计划在 MR-CORE-01 / MR-CORE-04 迁移至按服务隔离的 mTLS/JWT 身份）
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
# 本地验证运行中的 gRPC 服务与边缘健康端点
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### 4.3 安全、性能与技术债务透明审计结果 (`AUDIT-v2026.12.19-R3`)

第 6 阶段取证审计在 `origin/main` 上发现的所有既有问题均在此透明披露，并映射至 `WORLD-OF-METARANG/task-hub` 优先级整改工作包（本轮文档同步未修改任何生产代码）：

| 发现编号 | 严重级别 | 代码位置 | 核验取证结论 | 整改工作包 |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **严重 (CRITICAL)** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`；`http_auth_account.go:225-255`；`kong/kong.yml:528`；`shared/pkg/helpers/id_generator.go:59-66` | Bearer 访问令牌使用以 `time.Now().UnixNano()` 为种子的 `math/rand` 生成而非 `crypto/rand`，叠加 Kong 公网无鉴权暴露 `POST /api/auth/validate` 形成在线令牌预言机；`id_generator.go` 同样使用非密码学 `math/rand`。 | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **严重 (CRITICAL)** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`；`chunk_manager.go:112-154,223-240`；`kong/kong.yml:160-191` | `POST /api/upload` 无鉴权无限流且允许任意文件上传，使用无界 `io.ReadAll(file)`、无 MIME/魔数或后缀校验、保留 `.html`/`.svg`/`.js` 后缀，并在 `/uploads/` 上通过 `http.ServeFile` 内联返回且缺少 `nosniff` 与 `Content-Disposition: attachment`（存储型 XSS + OOM/磁盘耗尽 DoS）。 | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **严重 (CRITICAL)** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | 双重退款与双花竞态：`RejectBuyRequest` 与 `DeleteBuyRequest` 在删除 `locked_assets`/`buy_requests` 之前即调用 `AddBalance` 退款且缺少数据库事务、`FOR UPDATE` 锁或幂等键；`handleLimitedFeature` 与 `buyFromRGB` 同样缺少事务与失败回滚退款。 | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **严重 (CRITICAL)** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`；`wallet_service.go:127-187` | `UnlockBalance` 在执行 `DELETE FROM locked_assets LIMIT 1` 之前先增加余额并忽略 `RowsAffected()`（幽灵增发余额）；`LockBalance`/`UnlockBalance` 跳过 `decimalFromAmount` 符号/NaN 校验（负数 `LockBalance` 会增加钱包余额）；遗留仓储方法未使用 `validWalletAsset()` 直接 `fmt.Sprintf` 拼接资产列名。 | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **高危 (HIGH)** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`；`{buildings,commercial,features,financial}-service`；`shared/pkg/auth/interceptor.go:64-67` | `8/13` 个 gRPC 服务器完全未挂载 `auth.UnaryServerInterceptor`，`4` 个启动连接失败时 Fail-Open，`0/13` 挂载 `StreamServerInterceptor`，单一静态 `INTERNAL_SERVICE_SECRET` 可在全部 RPC 上无限制冒充用户。 | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **高危 (HIGH)** | `shared/pkg/grpc/tls.go:15-32,45-75`；`financial-service/internal/service/order_payment.go:159-182`；`sadad/client.go:358-364`；`auth_service.go:392-395`；`websocket-gateway/internal/hub/hub.go:173-176` | 默认明文 gRPC（`GRPC_TLS_ENABLED=false`、TLS 1.2 下限）与 HTTP/1.1 违反 `security-http3-api`；未鉴权 Sadad `/api/order/callback` 允许按顺序 `OrderId` 取消任意待付订单并将原始支付 PII/`SignData` 写入日志；OAuth 重定向与 WebSocket 握手在 URL 查询参数（`?token=`）中传递令牌，且 `websocket-gateway` 与 K8s Kong 存在带凭证 CORS 反射。 | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **中危 (MEDIUM)** | `services/*/Dockerfile`（全部 16 个：`GOSUMDB=off`）；`storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`；`k8s/istio/virtual-services.yaml`；`.github/workflows/metarang-core.yml:37`；`query`；`.gopls/settings.json` | 供应链与基础设施缺口：全部 16 个 Dockerfile 设置 `GOSUMDB=off`、`storage-service` 以 root 启动并回退 `chmod 777` 且明文 FTP 无互斥锁、`0/15` K8s 清单设置 `securityContext`、`13/16` 服务缺少 HTTP 服务器超时、Istio VirtualService 端口错配（`50051`/`3000`）、`ai-spec-gate` 缺少 `security-gate` 依赖以及遗留提交杂物（`query`、`.gopls/settings.json`）。 | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **高危 (HIGH)** | `services/auth-service/internal/repository/token_repository.go:129,164-170`；`storage-service/internal/ftp/client.go:16,33-85`；`financial-service/internal/grpcclients/adapters.go:33-60` | 全部 16 个服务的每次鉴权请求均派生无界 goroutine 执行 MySQL `UPDATE personal_access_tokens`（在 `100M+` 规模下造成严重写放大）；`FTPClient.conn` 缺乏互斥锁保护；`financial-service` 的 `WalletAdapter` 未传递 `IdempotencyKey` 且跨服务变更缺少 Transactional Outbox。 | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **高危 / 中危** | `services/{commercial,social,training}-service`（`0` 个源码旁单元测试）；`tests/database/`（`2` 个文件、`582` 行）；`features-service/.../buy_request_service.go`（`617` 行死代码）；缺失 `metarang.dna.json` | 三个核心服务缺少源码旁单元测试；`tests/database` 缺少钱包与市场竞态回归测试；617 行 `buy_request_service.go` 为未接入的重复死代码；待补齐 `metarang.dna.json`。 | `MR-CORE-02` + `MR-CORE-05` |

---

## 5. 精确安装、Protobuf 代码生成、构建、静态检查与测试命令

### 前置依赖
- **Go `1.26.0`**（`go.work` 强制要求；Go `1.24.x` 等旧版工具链无法编译工作区）
- **Protocol Buffers**（`protoc`、`protoc-gen-go`、`protoc-gen-go-grpc`）
- **Docker & Docker Compose v2**、**GNU Make** 与 **`golangci-lint`**

```bash
# 1. 验证 Go 1.26.0 工具链并生成全部 14 个 Protocol Buffer 存根至 shared/pb/*
go version
make proto
# （若旧存根冲突，先清理再生成：make clean-proto && make proto）

# 2. 生成 OpenAPI 规范（由 openapi/routes.yaml 生成 openapi/openapi.yaml）并启动 Swagger UI
make openapi
make docs

# 3. 初始化各服务本地 config.env 文件（严禁提交 config.env）
cp services/auth-service/config.env.sample services/auth-service/config.env
# 或运行 scripts/generate-configs.sh 批量生成

# 4. 启动完整本地开发栈（MySQL 8、Redis 7、自动迁移、Mailpit :8025、Kong :8000 与 16 个服务）
make dev
make ps
make logs-service SERVICE=auth-service

# 5. 导入数据库架构与 Laravel 风格 SQL 迁移生命周期
make import-schema          # 导入 scripts/schema.sql 并基线化历史迁移
make migrate-status         # 查看已执行与待执行 SQL 迁移
make migrate                # 通过 Compose migrate 任务执行待定迁移（或 USE_HOST_MIGRATE=1）
make migrate-make NAME=add_wallet_audit_index

# 6. 运行单元测试、服务独立测试模块、覆盖率门禁与数据库并发测试
make test-unit              # 遍历所有 services/* 执行 go test ./internal/... -v -race
make test-services          # 遍历 12 个独立 tests/<service> 模块执行 GOWORK=off go test ./... -v -race
make test-database          # 在 tests/database/ 中运行 MySQL 模式与并发测试
make test-all               # 完整测试套件（test-unit + test-services + test-database）

# 单服务定向测试与覆盖率门禁（最低 70% 语句覆盖率）
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# 7. 静态代码分析、格式化与 Kong 网关配置校验
make lint                   # 执行 .golangci.yml（gofmt、goimports、errcheck、govet、ineffassign、staticcheck、unused）
make kong-validate          # 在 Kong 容器内校验 kong/kong.yml
make kong-reload            # 修改 kong/kong.yml 后重启 DB-less 模式下的 Kong
```

---

## 6. 环境变量与运行时配置矩阵

各微服务从 Git 忽略的 `services/<service>/config.env`（复制自 `services/<service>/config.env.sample`）加载本地配置。在 Docker Compose 与 Dokploy 部署中，`docker-compose.yml` 通过 `env_file` 与 `environment` 注入共享基础设施覆盖项。严禁将真实凭据、私钥或支付密钥提交至仓库。

| 配置域 | 环境变量 | 默认值 / 示例与运行时行为 |
| :--- | :--- | :--- |
| **gRPC 传输与 TLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`、`GRPC_TLS_CERT_FILE`、`GRPC_TLS_KEY_FILE`、`GRPC_TLS_CA_FILE`、`GRPC_TLS_CLIENT_CERT_FILE`、`GRPC_TLS_CLIENT_KEY_FILE` | 默认 `GRPC_TLS_ENABLED=false`（证书位于 `/certs/grpc/*.{crt,key}`，可通过 `scripts/generate-grpc-certs.sh` 生成）。生产目标在 `MR-CORE-04` 升级为 `true` 并启用 TLS 1.3 + 强制 mTLS，以对齐 `security-http3-api`。 |
| **服务间内部认证** | `INTERNAL_SERVICE_SECRET` | 以 gRPC 元数据 `x-service-token` 传递（示例值为 `change-me-in-production`）。生产环境必须由安全密钥管理器注入，并在 `MR-CORE-01` 迁移至按服务授权的 mTLS/JWT 身份。 |
| **MySQL 8 持久化与迁移** | `MYSQL_ROOT_PASSWORD`、`MYSQL_DATABASE`、`MYSQL_USER`、`MYSQL_PASSWORD`、`DB_HOST`、`DB_PORT`、`DB_USER`、`DB_PASSWORD`、`DB_DATABASE`、`TZ`、`MIGRATE_DB_USER`、`MIGRATE_DB_PASSWORD`、`MIGRATE_FORCE`、`SKIP_MIGRATE` | 默认库名 `metarang_db`、端口 `3306`、时区 `TZ=Asia/Tehran`（确保波斯历与本地时间戳与 MySQL `NOW()` 一致）。Compose 会在所有依赖数据库的服务启动前运行一次性 `migrate` 任务；生产环境需配置 `APP_ENV=production` 与 `MIGRATE_FORCE=1`。 |
| **Redis 7 缓存、Pub/Sub 与限流** | `REDIS_HOST`、`REDIS_PORT`、`REDIS_PASSWORD`、`REDIS_DB`、`REDIS_URL`、`REDIS_ADDR` | 默认端口 `6379`、库 `0`。当设置 `REDIS_PASSWORD` 时 Redis 启用 `--requirepass`，服务置空静态 `REDIS_URL` 以便 `buildRedisURL` 注入 AUTH 凭据。 |
| **Kong 3.0 声明式网关** | `KONG_PROXY_LISTEN`、`KONG_ADMIN_LISTEN`、`kong/kong.yml` | 以 DB-less 模式运行 `kong:3.9.3`；代理监听 `0.0.0.0:8000`，管理 API 仅限容器本地 `127.0.0.1:8001`（不暴露至宿主机）。 |
| **外部服务集成 (`config.env.sample`)** | `OAUTH_SERVER_URL`、`OAUTH_CLIENT_ID`、`OAUTH_CLIENT_SECRET`、`KAVENEGAR_API_KEY`、`SMTP_*`、`PARSIAN_MERCHANT_ID`、`PARSIAN_PIN`、`SADAD_*`、`FTP_HOST`、`FTP_PORT`、`FTP_USER`、`FTP_PASSWORD`、`FTP_BASE_URL` | 对接**时间隧道统一身份认证 (Time-Tunnel SSO)**、Kavenegar 短信、SMTP 邮件（`make dev` 覆盖为 Mailpit `http://localhost:8025` / SMTP `:1025`）、Parsian/Sadad 支付网关与 FTP 存储后端。 |
| **可观测性 (Sentry、Prometheus、Grafana)** | `SENTRY_DSN`、`METRICS_PORT`、`GF_SERVER_HTTP_PORT`、`GF_SERVER_ROOT_URL`、`ISTIO_METRICS_URL` | `SENTRY_DSN` 通过 `shared/pkg/sentry` 开启错误遥测；各服务在 `METRICS_PORT=9090` 暴露 Prometheus 指标；Prometheus（`127.0.0.1:9090`）与 Grafana（`127.0.0.1:3001`）内置 `monitoring/grafana/dashboards/` 中的 5 大黄金信号仪表盘套件。 |

---

## 7. **`ci-actions@v2` 四重零妥协质量门禁**治理体系

所有指向 `main` 或 `staging` 分支的 Pull Request 均由 `.github/workflows/metarang-core.yml` 调用 `WORLD-OF-METARANG/ci-actions@v2` 执行 **4 重强制零妥协门禁**：

1. **`governance`（`reusable-pr-governance.yml@v2`）：** 强制验证 Conventional Commits（`feat(auth): ...`、`docs(core-microservices): ...`）、`git commit -s` DCO 签名、合法 `Citizen-ID`（`HM-\d{4,10}`）、关联 `WORLD-OF-METARANG/task-hub` 的 `Task-UID`，以及四段式双语 PR 模板中已勾选的 DCO 与 `GNU AGPL-3.0` 协议复选框。
2. **`auto-ci`（`reusable-auto-ci.yml@v2`）与 `domain-pr-gates`（`reusable-domain-pr-gates.yml@v2`）：** 执行受影响服务的 Go 构建、单元/集成校验、Protobuf/OpenAPI 一致性检查与 YAML/JSON 声明校验（修改 `shared/` 将触发全网验证）。
3. **`security-gate`（`reusable-security-gate.yml@v2`）：** 强制运行 Gitleaks 密钥扫描、Semgrep SAST 静态安全分析、Trivy 漏洞与容器扫描、严格 `LF`（`\n`）换行符检查、第三方 GitHub Actions 的 40 位 Commit SHA 锁定、显式密钥传递（严禁 `secrets: inherit`），并绝对禁止在代码或文档中内联任何静态分析或密钥扫描抑制指令。
4. **`ai-spec-gate`（`reusable-ai-spec-gate.yml@v2`）：** 运行 `gemini-spec-hard-gate`，验证所有变更与关联 `task-hub` 任务规范完全一致。

> **活跃 CI 取证审计提示（`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`）：** `.github/workflows/metarang-core.yml` 第 `37` 行当前将 `ai-spec-gate.needs` 设为 `[governance]` 而未包含 `security-gate`（可能导致与 `security-gate` 并发触发 Gemini `429` 限流冲突），且第 `16–20` 行在顶层声明了过宽的 `write` 权限而非按作业最小化授权。两项修复已排入 `MR-CORE-05`。

---

## 8. `task-hub` Issue-First 工作流与 XP 贡献归属

严禁直接向 `main` 分支提交代码。所有架构、安全、微服务与文档贡献均须遵循 **Metarang 国际开源元宇宙** Issue-First 规范，以在**XP 贡献积分账本与国际工程履历**中获得可验证的贡献记录：

1. **在 `task-hub` 认领已批准任务：** 从 [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) 中的活跃 `Task-UID` 启动工作——例如第三波文档同步（`MR-README-03-WAVE3` · 父级中心任务 [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · 关联子议题 [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)）或第 6 阶段安全/架构整改路线图（`MR-CORE-01` 至 `MR-CORE-05`）。
2. **推送前关联子议题与爆炸半径评估：** 必须在推送任何分支**之前**完成仓库子议题的创建、指派、标签绑定，并通过 GitHub 原生 Sub-Issues API 关联至 `task-hub` 父任务。修改任何 `.proto`、Kong 路由、数据表或认证/钱包不变量前，须查阅 `AGENTS.md`、`GEMINI.md` 及 `code-graph/snapshots/repos/core-microservices.symbols.json`，评估对 `shared-contracts`、`sso-core`、`security-http3-api`、`app-reactjs`、`web-nextjs` 与 `ai-mcp-server` 的影响。
3. **DCO 签名、双语交付文档与 7 语言同步：** 每次提交必须带 `git commit -s` 签名，保持 7 语言 `README.md`（`en`、`fa`、`ar`、`ru`、`zh`、`tr`、`ja`）完全等深同步，在 `docs/tasks/<TASK-UID>/README.md` 撰写中英/英波双语交付说明，并在四段式 PR 模板中填写 `Task-UID`、`Citizen-ID`、`Parent Hub Issue` 与 `Closes WORLD-OF-METARANG/core-microservices#<issue>`。
4. **五大治理档案库直达链接（Governance Vaults）：**
   - **档案库 1 — 深度取证档案（`audit-engine`）：** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **档案库 2 — AST 符号快照（`code-graph`）：** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **档案库 3 — 标准 AI 代理指南（`repo-topology`）：** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **档案库 4 — 执行架构宪章（`executive-specs`）：** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **档案库 5 — GEO / AI 爬虫知识档案（`metarang-media`）：** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## 实时治理、跨仓库拓扑与主表（Master Sheet）图谱

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **规范角色与架构层:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **GOV-STAGE-11 交付路径:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **治理控制平面仓库:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [动态治理宪章 `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **上游提供方:** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **下游消费方（`LOCKSTEP` 协同节点）:** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **已编目核心算法（`GOV-ALGO-10`）:** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [中央注册表](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **10 标签页主 Google Sheet 实时公开链接（Commenter 权限）:** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
