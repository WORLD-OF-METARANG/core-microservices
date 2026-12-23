<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div dir="ltr" lang="ja-JP" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ja-JP" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**公式言語 (7/7):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)
> **アーキテクチャ上の役割 (`backend-distributed` · `REPO-019`):** **Metarang オープンソースメタバース**における Tier-0 憲法級 Go 1.26.0 マイクロサービス基盤（`go.work`：16 の独立デプロイ可能サービス + `shared/`）。14 の主要 Protocol Buffers 契約、Kong 3.0 宣言的エッジルーティング、Socket.IO v4 リアルタイム Pub/Sub、MySQL 8 トランザクション台帳、Redis 7、および Kubernetes/Istio オーケストレーションを統合します。
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `core-microservices` (`REPO-019`)

40 リポジトリで構成される超大規模オープンソースメタバースエコシステム **Metarang オープンソースメタバース**（`GNU AGPL-3.0`）の **Tier-0 憲法級 Go マイクロサービス基盤**です。Go **1.26.0** マルチモジュールワークスペース（`go.work`）として設計され、`100M+` 規模のグローバル市民向けに、ID 認証、仮想土地マーケットプレイス、商用ウォレット台帳、3D 建築、市民レベル進行、王朝システム、決済、通知、ストレージ、およびリアルタイムイベント配信を担います。

> **憲法級ライセンスおよび旧ドキュメントの正式訂正:** 本リポジトリは正式に **`GNU AGPL-3.0`**（`AGPL-3.0-only`、[`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE) にて確認済み）のもとで公開されています。従来の旧 `README.md` は誤って `"Proprietary - metarang Platform"` と記載し、稼働中の 3 サービス（`buildings-service`、`social-service`、`health-check-service`）を欠落させ、現行 `go.work` の **`Go 1.26.0`** ツールチェーンではなく古い `Go 1.21+` を前提として記載していました。以下の全指標、ポート、契約状態、および監査所見はベースラインコミット `0e66b3540b94a59cdce52fe5ea94067404e1f8f3`（`AUDIT-v2026.12.19-R3`）から直接検証されています。

---

## 1. アーキテクチャ上の役割と 4 次元ガバナンス分類 (4D Taxonomy)

`WORLD-OF-METARANG/core-microservices`（`REPO-019`）は、MetaRang プラットフォームの中核トランザクション・ドメイン・リアルタイムバックエンド層を実行します。上流契約は `WORLD-OF-METARANG/shared-contracts` で統治され、ID 連携は**タイムトンネル統合認証 (Time-Tunnel SSO)**（`WORLD-OF-METARANG/sso-core`）と接続し、トランスポートセキュリティは `WORLD-OF-METARANG/security-http3-api` への適合を目指しており、下流クライアント（`app-reactjs`、`web-nextjs`、`admin-panel`、`ai-mcp-server`）は Kong 3.0 および `websocket-gateway` を介して公開エッジを利用します。

| ガバナンス次元 | ソースコード検証済み事実値 (Ground-Truth) | 公式証跡ソース |
| :--- | :--- | :--- |
| **リポジトリ ID・ワークスペース** | `REPO-019` · `WORLD-OF-METARANG/core-microservices`（`go.work`: 16 サービス + `shared`、`go1.26.0`） | `go.work`, `audit-engine/catalog/index-40-repos.json` |
| **次元 1 — 専門分野** | `backend-distributed`（分散バックエンド設計） | `audit-engine/catalog/index-40-repos.json` |
| **次元 2 — 実行プレーン** | `Backend-Go-Laravel`（`go-grpc-rest-kong-istio-mesh`） | `audit-engine/catalog/index-40-repos.json` |
| **次元 3 — 重要度ティア** | `Tier-0-Constitutional`（憲法級コア） | `audit-engine/catalog/index-40-repos.json` |
| **次元 4 — 監査版・成熟度** | `AUDIT-v2026.12.19-R3` · 監査レディネス **`95%`** | `audit-engine` フォレンジック保管庫（`stage6-backend`） |
| **ベースライン Commit SHA (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **ライセンス・コード所有権** | **`GNU AGPL-3.0`**（`AGPL-3.0-only`、旧 README の誤った `'Proprietary'` 記載を明示的に訂正）· グローバル CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **コードベース規模** | **`1,335`** 追跡ファイル（`.pyc` バイナリ `0`）· 非テストコード **`169,896`** LOC（`645` 非テストモジュール、総コード **`265,664`** LOC） | Git・AST 直接スキャン |
| **公開 API エクスポート面** | **`645`** 非テストソース・ワークフローモジュールに **`3,773`** 索引済みシンボル（`14` `.proto` 契約、`148` OpenAPI パス / `193` 操作） | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **自動テストスイート** | **`504`** テストファイル（`95,768` テスト LOC、**`2,388`** トップレベル `Test*`/`Benchmark*`/`Fuzz*` 関数、約 `1,305` `t.Run` サブテスト）；Go `1.26.0` ツールチェーン必須 | 直接テストスキャン（`services/*` & `tests/*`） |
| **アトミックロック連携ピア** | `shared-contracts`, `sso-core`, `security-http3-api`, `ai-mcp-server`, `app-reactjs`, `web-nextjs`, `ci-actions` | リポジトリ横断依存メッシュ |
| **連携 Bale ワーキンググループ** | `repo:core-microservices`（`team_chat_id: 5703121948`） | `github-bale-router/kv-seed.json` |

---

## 2. リポジトリ横断アーキテクチャと実行トポロジー

すべての公開 HTTP/REST API トラフィックは宣言型 **Kong 3.0 エッジゲートウェイ**（`kong/kong.yml`：Redis レート制限付き 14 サービス・16 ルートブロック）で終端され、リアルタイム状態更新は Redis Pub/Sub を背後に持つ **Socket.IO v4**（`websocket-gateway :3002`）経由で配信されます。サービス間通信は `shared/pb/*` の生成スタブを用いた **gRPC** に統一され、共通 **MySQL 8** リレーショナルスキーマ（`scripts/schema.sql` および Laravel 形式の順序付き SQL マイグレーション）に永続化されます。

### 2.1 リポジトリ横断トポロジー・影響範囲（Blast-Radius）図

```mermaid
flowchart LR
    subgraph Edge["公開エッジおよびリアルタイム入口"]
        KONG["Kong 3.0 ゲートウェイ (kong/kong.yml)\n14 サービス · 16 ルートブロック · Redis RL"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 Go マイクロサービス (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\nトークン · KYC · ウォレット連携"]
        COMM["commercial-service (50052 / 8067)\nウォレット台帳 · ロック資産 · レート"]
        FIN["financial-service (50062 / 8065)\nストア注文 · Sadad / Parsian 決済"]
        FEAT["features-service (50053 / 8062)\n土地所有権 · マーケット · 収益"]
        STOR["storage-service (50060 / 8059)\nチャンクアップロード · ローカル / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["永続化およびリポジトリ横断契約"]
        MYSQL["MySQL 8 共有スキーマ\n(scripts/schema.sql)"]
        REDIS["Redis 7\nキャッシュ · Pub/Sub · レート制限"]
        SC["shared-contracts\n14 コア Proto (100% 同期)\nauth_bridge.proto (0% 実装)"]
        H3["security-http3-api\nQUIC/h3 + TLS 1.3 mTLS 目標"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "契約ベースライン" .-> CoreMesh
    H3 -. "mTLS/h3 ポリシーギャップ" .-> KONG
```

### 2.2 業務実行シーケンス（仮想土地購入および冪等ウォレット決済）

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as 市民クライアント (app-reactjs / web-nextjs)
    participant Kong as Kong 3.0 エッジゲートウェイ (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (Bearer トークン)
    Kong->>Feat: HTTP/1.1 リクエスト転送
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: SHA-256 トークン照合 + 非同期 UPDATE last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: 昇順 UserID ロック + wallet_mutation_operations + 残高更新
    Comm-->>Feat: 決済完了 (Settlement OK)
    Feat->>DB: 所有権更新 + COMMIT (Transactional Outbox 未実装)
    Feat->>DB: Redis feature-status イベント発行
    Feat-->>Citizen: 200 OK 仮想土地の所有権移転完了
```

---

## 3. コードベース構造、全 16 サービス一覧および主要エクスポートシンボル

各マイクロサービスは厳格な階層依存方向に従います：`transport handler (gRPC / HTTP) -> service (ビジネスルール) -> repository (永続化・外部アダプタ)`。サービス間通信は他サービスの `internal` パッケージを直接インポートせず、`shared/pb/` の gRPC クライアントと生成スタブ経由に限定されます。

### 3.1 全 16 マイクロサービス一覧・ポートマップ (`go.work`)

| 番号 | サービスディレクトリ | gRPC ポート | HTTP / WS ポート | メトリクスポート | 主なドメイン責務および主要コンポーネント |
| :---: | :--- | :---: | :---: | :---: | :--- |
| 1 | `services/auth-service` | `50051` | `8066` | `9090` | 認証、OAuth/SSO コールバック、Bearer トークン、KYC、携帯番号変更検証、ウォレット連携、アカウント保護（`AuthService`, `UserRepository`, `TokenRepository`）。 |
| 2 | `services/commercial-service` | `50052` | `8067` | `9090` | マルチ通貨ウォレット、土地購入アトミック決済（`SettleFeaturePurchase`）、ロック資産（`LockBalance`/`UnlockBalance`）、紹介報酬、為替レート。 |
| 3 | `services/features-service` | `50053` | `8062` | `9090` | 仮想土地区画（`features`）、マーケット売買リクエスト、猶予期間、時間単位収益、RGB 価格設定（`FeatureService`, `MarketplaceService`, `HTTPFeaturesHandler`）。 |
| 4 | `services/levels-service` | `50054` | `8061` | `9090` | 市民レベル進行、スコア閾値、レベル報酬・ジェム、アクティビティ、チャレンジ（`LevelRepository`）。 |
| 5 | `services/dynasty-service` | `50055` | `8068` | `9090` | 市民王朝、家族ツリー、参加リクエスト、王朝土地紐付け（`HTTPDynastyHandler`, `JoinRequestService`）。 |
| 6 | `services/support-service` | `50056` | `8070` | `9090` | サポートチケット、違反報告、モデレーションノート、ユーザーイベント、添付ファイル（`HTTPSupportHandler`）。 |
| 7 | `services/training-service` | `50057` | `8069` | `9090` | 教育動画チュートリアル、カテゴリ、コメント、検索、学習インタラクション（`HTTPTrainingHandler`）。 |
| 8 | `services/notifications-service` | `50058` | `8063` | `9090` | アプリ内通知、Kavenegar SMS 配信、SMTP / Mailpit メール送信のマルチチャネル通知基盤。 |
| 9 | `services/calendar-service` | `50059` | `8060` | `9090` | プラットフォームカレンダーイベント、ジャラーリー暦スケジュール、ユーザー参加操作。 |
| 10 | `services/storage-service` | `50060` | `8059` | `9090` | チャンク分割アップロード、ローカル `/uploads/` 配信、上流 FTP 同期（`ChunkManager`, `FTPClient`）。*（注：`GRPC_PORT` 未設定時の `main.go` フォールバックは `50059`、Compose と `config.env.sample` は `50060` をバインド。）* |
| 11 | `services/social-service` | `50061` | `8064` | `9090` | ソーシャルプロフィール、フォロー関係、アクティビティフィード、コミュニティチャレンジ。 |
| 12 | `services/financial-service` | `50062` | `8065` | `9090` | ストア注文、Parsian・Sadad IPG 決済チェックアウトおよびコールバック、取引履歴記録（`OrderPaymentService`, `SadadClient`, `WalletAdapter`）。 |
| 13 | `services/buildings-service` | `50063` | `8072` | `9090` | 3D 建物モデル、建築パッケージ、バブル径計算、入場設定・クーポン（`BuildingRepository`, `BuildingService`, `BuildingEntryService`, `HTTPBuildingsHandler`）。 |
| 14 | `services/sitemap-generator-service` | — | `8071` | `9090` | 定期 XML サイトマップ生成（3 時間ごとに `/opt/metarang/sitemaps` へ出力）および HTTP ヘルスチェック（`SitemapService`, `GenerateAll`, `StartScheduler`）。 |
| 15 | `services/websocket-gateway` | — | `3002` | — | Redis Pub/Sub および `auth-service` 検証と連携するリアルタイム Socket.IO v4 / WebSocket エッジゲートウェイ（`Hub`）。 |
| 16 | `services/health-check-service` | — | `8090` | `8090` | 全サービス、MySQL、Redis、キャッシュ指標、外部 API、Istio 稼働率を集約監視するメッシュ横断ヘルスアグリゲータ（`/live`, `ServiceStatus`, `HealthResponse`）。 |

### 3.2 共有ワークスペース・テスト・ゲートウェイ・オーケストレーション構成

| パス | 規模と構成要素 | 運用上の役割 |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/`（`14` `.proto`）、`shared/pb/`（`27` 生成 Go スタブ）、`shared/pkg/`（`12` 共通パッケージ：`auth`, `db`, `grpc`, `helpers`, `i18n`, `jalali`, `logger`, `metrics`, `migrate`, `period`, `sentry`, `unseenevents`）、`shared/cmd/migrate/` | `go.work` で結合された単一の共有 Go モジュール。gRPC スタブ、DB/TLS ヘルパー、ジャラーリー暦、`fa`/`en` 多言語リソース、Prometheus メトリクス、Sentry 連携、SQL マイグレーション CLI を提供。 |
| **`tests/`** | `15` 専用サービステストモジュール + `tests/database/`（MySQL スキーマ・並行性スイート） | `GOWORK=off` で実行される独立統合・ハンドラ・リポジトリテスト。`services/*` の `*_test.go` と合わせた総カバレッジは **`504` テストファイル / `2,388` テスト関数 / `95,768` テスト LOC**。 |
| **`kong/`** | `kong/kong.yml`（`674` LOC） | DB-less Kong 3.0 宣言設定。プロキシポート `:8000` にて `16` ルートブロックを `14` 上流サービス（`13` コアサービス + `swagger-ui`）へ転送（コンテナ内部管理 API `:8001`）。 |
| **`k8s/`** | `15` サービスデプロイディレクトリ + `k8s/kong/`, `k8s/istio/`, `k8s/monitoring/`, `mysql-statefulset.yaml`, `redis-deployment.yaml`, `shared-config.yaml` | Kubernetes・Istio マニフェスト（`sitemap-generator-service` デプロイは `MR-CORE-04` で追加予定。Istio ポート不整合と `securityContext` 強化は監査表参照）。 |
| **`openapi/` & `scripts/`** | `openapi/openapi.yaml`（`7,946` LOC, `148` パス, `193` 操作）, `openapi/routes.yaml`（`2,358` LOC）, `scripts/schema.sql`（`2,476` LOC）, `scripts/migrations/`, `scripts/gen-openapi/`, `scripts/generate-grpc-certs.sh` | OpenAPI 仕様ジェネレータ、Swagger UI（直結 `:8081` / Kong 経由 `:8000/`）、基準 MySQL 8 スキーマダンプ、順序付き SQL マイグレーション、gRPC TLS 証明書生成スクリプト。 |
| **`monitoring/`** | `monitoring/prometheus/`（`prometheus.yml`, `alerting_rules.yml`, `recording_rules.yml`）, `monitoring/grafana/`（`5` ダッシュボード群：overview, services, infrastructure, dependencies, api-gateway） | フルスタック Golden Signals オブザーバビリティ（`Prometheus :9090`, `Grafana :3001`）。 |

### 3.3 主要プロダクションモジュール・エクスポートシンボル一覧（`3,773` 索引済みシンボル）

以下は `code-graph/snapshots/repos/core-microservices.symbols.json` に索引登録された主要手書き Go モジュールおよび `.proto` 契約です（`shared/pb/*` の `auth.pb.go` [9,447 LOC] や `features.pb.go` [8,961 LOC] などの自動生成コードは手動編集せず `make proto` で再生成します）：

| ソースファイルパス | LOC | 種別 | 主なエクスポートシンボル |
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

## 4. 契約・Protobuf 整合性、`security-http3-api` 適合性およびフォレンジック監査マトリクス

### 4.1 リポジトリ横断契約・トランスポート検証マトリクス

ベースライン `0e66b3540b94` に対する `WORLD-OF-METARANG/shared-contracts`、`WORLD-OF-METARANG/sso-core`、および `WORLD-OF-METARANG/security-http3-api` とのクロス検証結果は以下の通りです：

| 検証項目 | 上流公式ソース | 検証済み実態 | 適合ステータス |
| :--- | :--- | :--- | :---: |
| **コア `.proto` 契約 (`14/14`)** | `shared-contracts/proto/core/*.proto`（`auth`, `calendar`, `commercial`, `commercial_rates`, `common`, `dynasty`, `features`, `financial`, `levels`, `notifications`, `social`, `storage`, `support`, `training`） | `shared/proto/*.proto` の全 **`14/14`** ファイルが `shared-contracts/proto/core/*.proto` と **バイト単位で完全一致**（差分 `0`）。 | **100% 同期** |
| **OpenAPI 仕様** | `shared-contracts/openapi/core-microservices/openapi.yaml` | `openapi/openapi.yaml`（`7,946` 行、`148` パス、`193` 操作、OpenAPI `3.0.3`）が `shared-contracts` と **バイト単位で完全一致**（OpenAPI `3.1` 移行予定）。 | **100% 同期** |
| **`CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto`（`VerifyAccessToken`, `IntrospectCitizenSession`, `CitizenIdentityRef`） | **`0%` 実装:** `auth.proto` は依然としてステートレス RS256/ES256 JWT 検証を持たない旧 `auth.AuthService.ValidateToken`（不透明 Sanctum トークンの `user_id` 返却）のみを公開（`MR-CORE-04`）。 | **0%（未実装）** |
| **`security-http3-api` mTLS / HTTP/3 (`v2.2.0`)** | `security-http3-api`（`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`：UDP 443 QUIC/`h3`、TLS 1.3、二重ホップ mTLS、0-RTT 禁止、HTTP `Idempotency-Key`） | **3 原則すべて非準拠:** 全 16 サービスと Kong が TCP 上の平文 HTTP/1.1、`shared/pkg/grpc/tls.go:15-32` で `GRPC_TLS_ENABLED` が既定 `false`（`insecure.NewCredentials()`）、有効化時も下限 TLS 1.2（`tls.go:47,73`）、クライアント証明書検証は任意、HTTP `Idempotency-Key` 強制なし（`MR-CORE-04`）。 | **非準拠** |
| **gRPC 認証インターセプタ網羅率** | `shared/pkg/auth/interceptor.go` | `13` gRPC サーバー中 `8` つが `auth.UnaryServerInterceptor` を完全に欠落、`4` つ（`buildings`, `commercial`, `features`, `financial`）は起動時の `auth-service` 接続失敗で Fail-Open、`0/13` が `StreamServerInterceptor` 未登録、単一固定 `INTERNAL_SERVICE_SECRET` により全 RPC で無制限のなりすましが可能（`MR-CORE-01`）。 | **要強化** |
| **トランザクションロック・Outbox** | MySQL 8 ACID および分散決済 | `11` 箇所の `SELECT ... FOR UPDATE`（`SettleFeaturePurchase` の強固な冪等性）が存在する一方、Transactional Outbox 実装は `0` 件。`RejectBuyRequest`, `DeleteBuyRequest`, `handleLimitedFeature`, `buyFromRGB` はトランザクションや冪等キーなしで実行（`MR-CORE-02`）。 | **部分的** |
| **K8s / Istio / Kong 設定ドリフト** | `kong/kong.yml` 対 `k8s/kong/kong-config.yaml` および `k8s/istio/virtual-services.yaml` | `k8s/kong/kong-config.yaml` はコアサービス `7/13` を欠落させ `origins: ['*']` と `credentials: true` を併用。`k8s/istio/virtual-services.yaml` は `7` サービスを誤って `50051`、`websocket-gateway` を `3000` へ転送。`0/15` デプロイメントに `securityContext` なし。`sitemap-generator-service` は K8s マニフェスト未作成（`MR-CORE-04`）。 | **ドリフト検出** |

### 4.2 使用スニペット（内部 gRPC 決済およびエッジヘルス検証）

```go
// 例: 決定論的 IdempotencyKey を付与した commercial-service SettleFeaturePurchase 呼び出し
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// 内部サービスメタデータを付与（MR-CORE-01 / MR-CORE-04 にてサービス別 mTLS/JWT へ移行予定）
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
# ローカル環境で稼働中の gRPC サービスおよびエッジヘルスエンドポイントを検証
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### 4.3 セキュリティ・性能・技術的負債の透明な監査所見 (`AUDIT-v2026.12.19-R3`)

Stage 6 フォレンジック監査で `origin/main` 上に検出された既知の所見はすべて透明に公開し、優先度付き `WORLD-OF-METARANG/task-hub` 改修ワークパッケージへ紐付けています（本ドキュメント波ではプロダクションコードを変更していません）：

| 所見 ID | 深刻度 | 該当箇所 | 検証済みフォレンジック所見 | 改修ワークパッケージ |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **緊急 (CRITICAL)** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`; `http_auth_account.go:225-255`; `kong/kong.yml:528`; `shared/pkg/helpers/id_generator.go:59-66` | `crypto/rand` ではなく `time.Now().UnixNano()` でシードされた `math/rand` による予測可能な Bearer トークン生成と、Kong 経由で無認証公開されている `POST /api/auth/validate`（ライブトークンオラクル）の組み合わせ。`id_generator.go` も非暗号学的 `math/rand` を使用。 | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **緊急 (CRITICAL)** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`; `chunk_manager.go:112-154,223-240`; `kong/kong.yml:160-191` | 無認証・無制限の `POST /api/upload` における無制限 `io.ReadAll(file)`、MIME/マジックバイト・拡張子検証の欠如、`.html`/`.svg`/`.js` 拡張子の保持、および `/uploads/` での `nosniff` や `Content-Disposition: attachment` なしでの `http.ServeFile` インライン配信（Stored XSS + OOM/ディスク枯渇 DoS）。 | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **緊急 (CRITICAL)** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | 二重返金・二重支払いの競合状態：`RejectBuyRequest` および `DeleteBuyRequest` は `locked_assets`/`buy_requests` 削除前に DB トランザクション、`FOR UPDATE` ロック、冪等キーなしで `AddBalance` 返金を実行。`handleLimitedFeature` と `buyFromRGB` もトランザクションと失敗時返金ロールバックが欠如。 | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **緊急 (CRITICAL)** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`; `wallet_service.go:127-187` | `UnlockBalance` が `DELETE FROM locked_assets LIMIT 1` の前にウォレットへ入金し `RowsAffected()` を無視（架空残高生成）。`LockBalance`/`UnlockBalance` が `decimalFromAmount` の符号/NaN 検証を省略（負の `LockBalance` で残高増加）。レガシーリポジトリメソッドが `validWalletAsset()` なしで `fmt.Sprintf` により資産名を補間。 | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **高 (HIGH)** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`; `{buildings,commercial,features,financial}-service`; `shared/pkg/auth/interceptor.go:64-67` | `8/13` gRPC サーバーが `auth.UnaryServerInterceptor` を完全に欠落、`4` つが起動時接続失敗で Fail-Open、`0/13` が `StreamServerInterceptor` 未装着、単一固定 `INTERNAL_SERVICE_SECRET` により全 RPC で無制限になりすまし可能。 | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **高 (HIGH)** | `shared/pkg/grpc/tls.go:15-32,45-75`; `financial-service/internal/service/order_payment.go:159-182`; `sadad/client.go:358-364`; `auth_service.go:392-395`; `websocket-gateway/internal/hub/hub.go:173-176` | 既定平文 gRPC（`GRPC_TLS_ENABLED=false`, TLS 1.2 下限）と HTTP/1.1 の `security-http3-api` 非準拠。無認証 Sadad `/api/order/callback` が連番 `OrderId` で任意の保留注文をキャンセル可能かつ決済 PII/`SignData` を生ログ出力。OAuth リダイレクトと WebSocket ハンドシェイクの URL クエリ（`?token=`）へのトークン露出、`websocket-gateway` と K8s Kong の認証情報付き CORS リフレクション。 | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **中 (MEDIUM)** | `services/*/Dockerfile`（全 16 個：`GOSUMDB=off`）; `storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`; `k8s/istio/virtual-services.yaml`; `.github/workflows/metarang-core.yml:37`; `query`; `.gopls/settings.json` | サプライチェーン・インフラ課題：全 16 Dockerfile の `GOSUMDB=off`、`chmod 777` フォールバック付き root `storage-service` エントリポイントと排他制御なし平文 FTP、`0/15` K8s `securityContext`、`13/16` サービスの HTTP タイムアウト欠如、Istio VirtualService ポート不整合（`50051`/`3000`）、`ai-spec-gate` の `security-gate` 依存欠落、不要コミットファイル（`query`, `.gopls/settings.json`）。 | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **高 (HIGH)** | `services/auth-service/internal/repository/token_repository.go:129,164-170`; `storage-service/internal/ftp/client.go:16,33-85`; `financial-service/internal/grpcclients/adapters.go:33-60` | 全 16 サービスの認証済み API リクエストごとに無制限ゴルーチンを起動して MySQL `UPDATE personal_access_tokens` を発行（`100M+` 規模で深刻な書き込み増幅）。`FTPClient.conn` の Mutex 同期欠如、`financial-service` `WalletAdapter` の `IdempotencyKey` 未送信、およびサービス横断更新における Transactional Outbox 不在。 | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **高 / 中** | `services/{commercial,social,training}-service`（隣接単体テスト `0`）; `tests/database/`（`2` ファイル、`582` LOC）; `features-service/.../buy_request_service.go`（`617` LOC 未使用コード）; `metarang.dna.json` 未作成 | コア 3 サービスに隣接単体テストが欠落。`tests/database` にウォレット・マーケット競合の回帰テストが不足。617 行の `buy_request_service.go` が未接続の重複コード。`metarang.dna.json` の追加待ち。 | `MR-CORE-02` + `MR-CORE-05` |

---

## 5. インストール、Protobuf 生成、ビルド、Lint およびテストコマンド

### 前提条件
- **Go `1.26.0`**（`go.work` により厳密に必須。Go `1.24.x` などの旧ツールチェーンではワークスペースをコンパイル不可）
- **Protocol Buffers**（`protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`）
- **Docker & Docker Compose v2**、**GNU Make**、**`golangci-lint`**

```bash
# 1. Go 1.26.0 ツールチェーンを確認し、全 14 Protocol Buffer スタブを shared/pb/* へ生成
go version
make proto
# （古いスタブと競合する場合: make clean-proto && make proto）

# 2. OpenAPI 仕様書（openapi/routes.yaml から openapi/openapi.yaml）を生成し Swagger UI を起動
make openapi
make docs

# 3. 各サービスのローカル config.env を初期化（config.env は絶対にコミットしないこと）
cp services/auth-service/config.env.sample services/auth-service/config.env
# または scripts/generate-configs.sh で一括生成

# 4. ローカルフル開発スタックを起動（MySQL 8, Redis 7, 自動マイグレーション, Mailpit :8025, Kong :8000, 16 サービス）
make dev
make ps
make logs-service SERVICE=auth-service

# 5. データベーススキーマのインポートおよび Laravel 形式 SQL マイグレーション運用
make import-schema          # scripts/schema.sql を投入しマイグレーションをベースライン登録
make migrate-status         # 適用済み・未適用の SQL マイグレーション一覧を表示
make migrate                # Compose migrate ジョブで未適用マイグレーションを実行（または USE_HOST_MIGRATE=1）
make migrate-make NAME=add_wallet_audit_index

# 6. 単体テスト、専用サービステストモジュール、カバレッジゲート、DB テストの実行
make test-unit              # 全 services/* に対して go test ./internal/... -v -race を実行
make test-services          # 12 専用 tests/<service> モジュールで GOWORK=off go test ./... -v -race を実行
make test-database          # tests/database/ の MySQL スキーマ・並行性テストを実行
make test-all               # 全テストスイート実行（test-unit + test-services + test-database）

# 特定サービス向けテストおよびカバレッジゲート（最低 70% ステートメント）
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# 7. 静的解析、フォーマット、および Kong ゲートウェイ構成検証
make lint                   # .golangci.yml を強制（gofmt, goimports, errcheck, govet, ineffassign, staticcheck, unused）
make kong-validate          # Kong コンテナ内で kong/kong.yml を検証
make kong-reload            # kong/kong.yml 変更後に DB-less モードの Kong を再起動
```

---

## 6. 環境変数・ランタイム設定マトリクス

各マイクロサービスは `services/<service>/config.env.sample` からコピーした Git 追跡対象外の `services/<service>/config.env` からローカル設定を読み込みます。Docker Compose および Dokploy デプロイでは `docker-compose.yml` が共通インフラ上書き値（`env_file` + `environment`）を注入します。実際の認証情報、秘密鍵、決済シークレットは絶対にコミットしないでください。

| 設定ドメイン | 環境変数 | デフォルト・サンプル値およびランタイム挙動 |
| :--- | :--- | :--- |
| **gRPC 通信・TLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`, `GRPC_TLS_CA_FILE`, `GRPC_TLS_CLIENT_CERT_FILE`, `GRPC_TLS_CLIENT_KEY_FILE` | 既定は `GRPC_TLS_ENABLED=false`（証明書パス `/certs/grpc/*.{crt,key}`、`scripts/generate-grpc-certs.sh` で生成）。`MR-CORE-04` の本番目標では `security-http3-api` に適合する TLS 1.3 + 必須 mTLS による `true` 化を実施。 |
| **サービス間内部認証** | `INTERNAL_SERVICE_SECRET` | サービス間で gRPC メタデータ `x-service-token` として送信（サンプル値は `change-me-in-production`）。安全なシークレット管理基盤から注入し、`MR-CORE-01` でスコープ付き mTLS/JWT 認証へ移行予定。 |
| **MySQL 8 永続化・マイグレーション** | `MYSQL_ROOT_PASSWORD`, `MYSQL_DATABASE`, `MYSQL_USER`, `MYSQL_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_DATABASE`, `TZ`, `MIGRATE_DB_USER`, `MIGRATE_DB_PASSWORD`, `MIGRATE_FORCE`, `SKIP_MIGRATE` | 既定 DB `metarang_db`、ポート `3306`、タイムゾーン `TZ=Asia/Tehran`（ジャラーリー暦・ローカル時刻を MySQL `NOW()` と一致）。Compose は DB 利用サービス起動前にワンショット `migrate` を実行。本番は `APP_ENV=production` と `MIGRATE_FORCE=1` が必須。 |
| **Redis 7 キャッシュ・Pub/Sub・レート制限** | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_URL`, `REDIS_ADDR` | 既定ポート `6379`、DB `0`。`REDIS_PASSWORD` 設定時は `--requirepass` で起動し、各サービスは `buildRedisURL` による AUTH 適用のため静的 `REDIS_URL` を空にします。 |
| **Kong 3.0 宣言型ゲートウェイ** | `KONG_PROXY_LISTEN`, `KONG_ADMIN_LISTEN`, `kong/kong.yml` | DB-less モードで `kong:3.9.3` を実行。プロキシは `0.0.0.0:8000`、Admin API はコンテナ内部 `127.0.0.1:8001` に限定（ホスト非公開）。 |
| **外部サービス連携 (`config.env.sample`)** | `OAUTH_SERVER_URL`, `OAUTH_CLIENT_ID`, `OAUTH_CLIENT_SECRET`, `KAVENEGAR_API_KEY`, `SMTP_*`, `PARSIAN_MERCHANT_ID`, `PARSIAN_PIN`, `SADAD_*`, `FTP_HOST`, `FTP_PORT`, `FTP_USER`, `FTP_PASSWORD`, `FTP_BASE_URL` | **タイムトンネル統合認証 (Time-Tunnel SSO)**、Kavenegar SMS、SMTP メール（`make dev` では Mailpit `http://localhost:8025` / SMTP `:1025` へ上書き）、Parsian/Sadad 決済ゲートウェイ、FTP ストレージ基盤。 |
| **オブザーバビリティ (Sentry, Prometheus, Grafana)** | `SENTRY_DSN`, `METRICS_PORT`, `GF_SERVER_HTTP_PORT`, `GF_SERVER_ROOT_URL`, `ISTIO_METRICS_URL` | `SENTRY_DSN` により `shared/pkg/sentry` 経由のエラー監視を有効化。各サービスは `METRICS_PORT=9090` で Prometheus メトリクスを公開。Prometheus（`127.0.0.1:9090`）と Grafana（`127.0.0.1:3001`）は `monitoring/grafana/dashboards/` に 5 系統の Golden Signals ダッシュボードを標準搭載。 |

---

## 7. **`ci-actions@v2` 4段階ゼロオーバーライド品質ゲート** ガバナンス

`main` または `staging` 向けのすべての Pull Request は、`.github/workflows/metarang-core.yml` が `WORLD-OF-METARANG/ci-actions@v2` を呼び出す **4 段階の必須ゼロオーバーライドゲート** によって検証されます：

1. **`governance` (`reusable-pr-governance.yml@v2`):** Conventional Commits（`feat(auth): ...`, `docs(core-microservices): ...`）、`git commit -s` による DCO 署名、有効な `Citizen-ID`（`HM-\d{4,10}`）、`WORLD-OF-METARANG/task-hub` の `Task-UID` 紐付け、および 4 セクション二言語 PR テンプレートにおける DCO・`GNU AGPL-3.0` 同意チェックを強制します。
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) および `domain-pr-gates` (`reusable-domain-pr-gates.yml@v2`):** 変更サービスの Go ビルド、単体・統合テスト検証、Protobuf/OpenAPI 整合性チェック、宣言的 YAML/JSON 検証を実行します（`shared/` への変更は全メッシュ検証を起動）。
3. **`security-gate` (`reusable-security-gate.yml@v2`):** Gitleaks シークレットスキャン、Semgrep SAST、Trivy CVE/コンテナスキャン、厳格な `LF`（`\n`）改行コード、全サードパーティ GitHub Actions の 40 文字 Commit SHA ピン留め、明示的シークレット受け渡し（`secrets: inherit` 全面禁止）、および静的解析・シークレットスキャナのインライン抑制ディレクティブ全面禁止を適用します。
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** `gemini-spec-hard-gate` を実行し、すべての差分が関連付けられた `task-hub` イシュー仕様に厳密準拠しているかを自動検証します。

> **現行 CI フォレンジック監査注記（`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`）：** `.github/workflows/metarang-core.yml` の `37` 行目は現在 `ai-spec-gate.needs: [governance]` となっており `security-gate` を含んでいません（`security-gate` との同時実行による Gemini `429` レート制限衝突のリスク）。また `16–20` 行目がジョブ最小権限ではなくトップレベルで広範な `write` 権限を宣言しています。両項目とも `MR-CORE-05` にて是正予定です。

---

## 8. `task-hub` Issue-First ワークフローと XP 帰属

`main` ブランチへの直接コミットは厳禁です。すべてのアーキテクチャ・セキュリティ・マイクロサービス・ドキュメント貢献は、**XP貢献台帳および国際エンジニア実績**へ検証済み実績を記録するため **Metarang オープンソースメタバース** の Issue-First プロトコルに従います：

1. **`task-hub` で承認済みタスクに着手:** [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) 上の有効な `Task-UID` から作業を開始します（例：Wave 3 ドキュメント同期 `MR-README-03-WAVE3` · 親ハブ [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · 紐付けサブイシュー [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)、または Stage 6 セキュリティ・アーキテクチャ改修ロードマップ `MR-CORE-01`〜`MR-CORE-05`）。
2. **プッシュ前のサブイシュー紐付けと影響範囲確認:** 新規ブランチをプッシュする**前に**、リポジトリのサブイシューを作成・担当割り当て・ラベル付与し、GitHub ネイティブ Sub-Issues API で `task-hub` 親イシューへ必ず紐付けてください。`.proto`、Kong ルート、DB テーブル、または認証・ウォレット不変条件を変更する前は、`AGENTS.md`、`GEMINI.md`、`code-graph/snapshots/repos/core-microservices.symbols.json` を確認し、`shared-contracts`、`sso-core`、`security-http3-api`、`app-reactjs`、`web-nextjs`、`ai-mcp-server` への影響範囲を評価してください。
3. **DCO 署名・二言語ハンドオフ・7 言語完全同期:** 全コミットに `git commit -s` を付与し、7 言語 `README.md`（`en`, `fa`, `ar`, `ru`, `zh`, `tr`, `ja`）の完全同等性を維持し、`docs/tasks/<TASK-UID>/README.md` に二言語（英語 + ペルシャ語）の引き継ぎ文書を記録し、4 セクション PR テンプレートへ `Task-UID`、`Citizen-ID`、`Parent Hub Issue`、`Closes WORLD-OF-METARANG/core-microservices#<issue>` を記載してください。
4. **5 つのガバナンス保管庫クロスリファレンス（Governance Vaults）：**
   - **保管庫 1 — フォレンジック詳細報告書（`audit-engine`）：** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **保管庫 2 — AST シンボルスナップショット（`code-graph`）：** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **保管庫 3 — 公式 AI エージェントガイド（`repo-topology`）：** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **保管庫 4 — エグゼクティブ・アーキテクチャ憲章（`executive-specs`）：** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **保管庫 5 — GEO / AI クローラ向けナレッジファイル（`metarang-media`）：** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## ライブ・ガバナンス、リポジトリ間トポロジー＆マスターシート・グラフ

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **標準ロールとアーキテクチャ層:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **GOV-STAGE-11 デリバリー経路:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **ガバナンス制御プレーン:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [リビング憲法 `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **上流プロバイダー:** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **下流コンシューマー（`LOCKSTEP` ピア）:** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **登録済みコアアルゴリズム（`GOV-ALGO-10`）:** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [中央レジストリ](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **ライブ 10 タブ Master Google Sheet（公開コメント権限ディープリンク）:** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
