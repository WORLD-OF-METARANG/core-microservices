<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div dir="ltr" lang="tr-TR" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="tr-TR" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Resmî Diller (7/7):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)
> **Mimari Rol (`backend-distributed` · `REPO-019`):** **Metarang Açık Kaynak Metaverse** ekosisteminin Tier-0 Anayasal Go 1.26.0 mikroservis omurgası (`go.work`: 16 bağımsız dağıtılabilir servis + `shared/`), 14 temel Protocol Buffers sözleşmesini, Kong 3.0 bildirimsel uç yönlendirmesini, gerçek zamanlı Socket.IO v4 pub/sub akışını, MySQL 8 işlemsel defterlerini, Redis 7 ve Kubernetes/Istio orkestrasyonunu birleştirir.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `core-microservices` (`REPO-019`)

40 depoluk **Metarang Açık Kaynak Metaverse** hiper-ölçekli açık kaynak ekosisteminin (`GNU AGPL-3.0`) **Tier-0 Anayasal Go Mikroservis Omurgası**; `100M+` küresel vatandaş için kimlik, sanal arazi pazar yerleri, ticari cüzdan defterleri, 3B bina inşası, vatandaş seviye ilerlemesi, hanedanlar, ödemeler, bildirimler, depolama ve gerçek zamanlı olay akışını çalıştıran Go **1.26.0** çok modüllü çalışma alanı (`go.work`) olarak tasarlanmıştır.

> **Anayasal Lisans ve Eski Dokümantasyon Düzeltmesi:** Bu depo resmî olarak **`GNU AGPL-3.0`** (`AGPL-3.0-only`, [`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE) dosyasında doğrulandığı üzere) lisansıyla dağıtılmaktadır. Önceki eski `README.md` dosyası hatalı biçimde `"Proprietary - metarang Platform"` ifadesini içeriyordu; üç aktif servisi (`buildings-service`, `social-service`, `health-check-service`) atlıyor ve etkin `go.work` **`Go 1.26.0`** araç zinciri yerine güncel olmayan `Go 1.21+` gereksinimini belirtiyordu. Aşağıdaki tüm metrikler, portlar, sözleşmeler ve bulgular `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` (`AUDIT-v2026.12.19-R3`) temel commit'i üzerinden doğrudan doğrulanmıştır.

---

## 1. Mimari Rol ve 4B Yönetişim Taksonomisi (4D Taxonomy)

`WORLD-OF-METARANG/core-microservices` (`REPO-019`), MetaRang platformunun çekirdek işlemsel, alan ve gerçek zamanlı arka uç düzlemlerini yürütür. Üst akış sözleşmeleri `WORLD-OF-METARANG/shared-contracts` içinde yönetilir, kimlik federasyonu **Zaman Tüneli Tekli Oturum Açma (SSO)** (`WORLD-OF-METARANG/sso-core`) ile bütünleşir, aktarım güvenliği `WORLD-OF-METARANG/security-http3-api` hedefine hizalanır ve istemci uygulamalar (`app-reactjs`, `web-nextjs`, `admin-panel`, `ai-mcp-server`) Kong 3.0 ile `websocket-gateway` üzerinden genel ucu tüketir.

| Yönetişim Boyutu | Doğrulanmış Kaynak Kod Değeri | Kanonik Kanıt Kaynağı |
| :--- | :--- | :--- |
| **Depo Kimliği ve Çalışma Alanı** | `REPO-019` · `WORLD-OF-METARANG/core-microservices` (`go.work`: 16 servis + `shared`, `go1.26.0`) | `go.work`, `audit-engine/catalog/index-40-repos.json` |
| **Boyut 1 — Bilim Dalı** | `backend-distributed` | `audit-engine/catalog/index-40-repos.json` |
| **Boyut 2 — Yürütme Düzlemi** | `Backend-Go-Laravel` (`go-grpc-rest-kong-istio-mesh`) | `audit-engine/catalog/index-40-repos.json` |
| **Boyut 3 — Kritiklik Seviyesi** | `Tier-0-Constitutional` | `audit-engine/catalog/index-40-repos.json` |
| **Boyut 4 — Denetim Sürümü ve Hazırlık** | `AUDIT-v2026.12.19-R3` · **`95%`** Denetim Hazırlık Puanı | `audit-engine` Adli Kasası (`stage6-backend`) |
| **Temel Commit SHA (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **Lisans ve Kod Sahipliği** | **`GNU AGPL-3.0`** (`AGPL-3.0-only`, eski README'deki hatalı `'Proprietary'` iddiasını açıkça geçersiz kılar) · Küresel CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **Kod Tabanı Boyutu** | **`1,335`** izlenen dosya (`0` `.pyc` ikilisi) · **`169,896`** test dışı kod satırı (`645` test dışı modülde toplam `265,664` kod satırı) | Doğrudan Git ve AST Taraması |
| **Dışa Aktarılan Genel API Yüzeyi** | **`645`** test dışı kaynak/iş akışı modülünde **`3,773`** dizinlenmiş sembol (`14` `.proto` sözleşmesi, `148` OpenAPI yolu / `193` işlem) | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **Otomatik Test Paketi** | **`504`** test dosyası (`95,768` test satırı, **`2,388`** üst düzey `Test*`/`Benchmark*`/`Fuzz*` işlevi, ~`1,305` `t.Run` alt testi); Go `1.26.0` araç zinciri gerektirir | Doğrudan test taraması (`services/*` ve `tests/*`) |
| **Atomik Kilit Eşleri (`Atomic-Lock Peers`)** | `shared-contracts`, `sso-core`, `security-http3-api`, `ai-mcp-server`, `app-reactjs`, `web-nextjs`, `ci-actions` | Depolar Arası Bağımlılık Ağı |
| **Eşlenmiş Bale Çalışma Grubu** | `repo:core-microservices` (`team_chat_id: 5703121948`) | `github-bale-router/kv-seed.json` |

---

## 2. Depolar Arası Mimari ve Yürütme Topolojisi

Tüm genel HTTP/REST API trafiği bildirimsel **Kong 3.0 Uç Ağ Geçidi** (`kong/kong.yml`: Redis hız sınırlaması destekli 14 servis ve 16 rota bloğu) üzerinde sonlanırken, gerçek zamanlı durum güncellemeleri Redis Pub/Sub destekli **Socket.IO v4** (`websocket-gateway :3002`) üzerinden akar. İç servisler arası iletişim, `shared/pb/*` içinde üretilen stub'lar aracılığıyla **gRPC** üzerinden yürütülür ve ortak **MySQL 8** ilişkisel şemasında (`scripts/schema.sql` + Laravel tarzı sıralı SQL migrasyonları) saklanır.

### 2.1 Depolar Arası Topoloji ve Etki Yarıçapı Grafiği

```mermaid
flowchart LR
    subgraph Edge["Genel Uç ve Gerçek Zamanlı Giriş"]
        KONG["Kong 3.0 Ağ Geçidi (kong/kong.yml)\n14 Servis · 16 Rota Bloğu · Redis RL"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 Go Mikroservisi (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\nTokenlar · KYC · Cüzdan Bağlama"]
        COMM["commercial-service (50052 / 8067)\nCüzdan Defteri · Kilitli Varlıklar · Kurlar"]
        FIN["financial-service (50062 / 8065)\nMağaza Siparişleri · Sadad / Parsian IPG"]
        FEAT["features-service (50053 / 8062)\nArazi Mülkiyeti · Pazar Yeri · Kârlar"]
        STOR["storage-service (50060 / 8059)\nParçalı Yükleme · Yerel / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["Kalıcılık ve Depolar Arası Sözleşmeler"]
        MYSQL["MySQL 8 Ortak Şema\n(scripts/schema.sql)"]
        REDIS["Redis 7\nÖnbellek · Pub/Sub · Hız Sınırı"]
        SC["shared-contracts\n14 Temel Proto (%100 Eşit)\nauth_bridge.proto (%0 Uygulama)"]
        H3["security-http3-api\nQUIC/h3 + TLS 1.3 mTLS Hedefi"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "Sözleşme Tabanı" .-> CoreMesh
    H3 -. "mTLS/h3 Politika Açığı" .-> KONG
```

### 2.2 Operasyonel Yürütme Sırası (Arazi Satın Alma ve İdempotent Cüzdan Takası)

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as Vatandaş İstemcisi (app-reactjs / web-nextjs)
    participant Kong as Kong 3.0 Uç Ağ Geçidi (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (Bearer Token)
    Kong->>Feat: HTTP/1.1 İsteğini İlet
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: SHA-256 Token Sorgusu + Asenkron UPDATE last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: Sıralı UserID Kilidi + wallet_mutation_operations + Borç/Alacak
    Comm-->>Feat: Takas Başarılı (Settlement OK)
    Feat->>DB: Mülkiyeti Güncelle + COMMIT (Transactional Outbox Yok)
    Feat->>DB: Redis feature-status Olayını Yayınla
    Feat-->>Citizen: 200 OK Arazi Mülkiyeti Devredildi
```

---

## 3. Kod Tabanı Anatomisi, Tam 16 Servis Dizini ve Dışa Aktarılan Semboller

Her servis katı bir katmanlı bağımlılık akışını izler: `transport handler (gRPC ve/veya HTTP) -> service (iş kuralları) -> repository (kalıcılık / dış adaptörler)`. Servisler arası iletişim, başka servislerin `internal` paketlerini doğrudan içe aktarmak yerine yalnızca `shared/pb/` içindeki gRPC istemcileri ve üretilen protobuf stub'ları üzerinden gerçekleşir.

### 3.1 Tam 16 Mikroservis Dizini ve Port Haritası (`go.work`)

| # | Servis Dizini | gRPC Portu | HTTP / WS Portu | Metrik Portu | Temel Alan Sorumluluğu ve Ana Bileşenler |
| :---: | :--- | :---: | :---: | :---: | :--- |
| 1 | `services/auth-service` | `50051` | `8066` | `9090` | Kimlik, OAuth/SSO geri çağrısı, Bearer token'ları, KYC, telefon değişikliği doğrulama, cüzdan bağlama, hesap güvenliği (`AuthService`, `UserRepository`, `TokenRepository`). |
| 2 | `services/commercial-service` | `50052` | `8067` | `9090` | Çoklu para birimli cüzdanlar, atomik arazi satın alma takası (`SettleFeaturePurchase`), kilitli varlıklar (`LockBalance`/`UnlockBalance`), referanslar, döviz kurları. |
| 3 | `services/features-service` | `50053` | `8062` | `9090` | Sanal arazi parselleri (`features`), pazar yeri alım/satım talepleri, ek süreler, saatlik kârlar, RGB fiyatlandırma (`FeatureService`, `MarketplaceService`, `HTTPFeaturesHandler`). |
| 4 | `services/levels-service` | `50054` | `8061` | `9090` | Vatandaş seviye ilerlemesi, puan eşikleri, seviye ödülleri ve mücevherleri, aktiviteler, görevler (`LevelRepository`). |
| 5 | `services/dynasty-service` | `50055` | `8068` | `9090` | Vatandaş hanedanları, aile soy ağaçları, katılım talepleri, hanedan arazi bağlantıları (`HTTPDynastyHandler`, `JoinRequestService`). |
| 6 | `services/support-service` | `50056` | `8070` | `9090` | Destek biletleri, ihlal raporları, moderasyon notları, kullanıcı olayları, dosya ekleri (`HTTPSupportHandler`). |
| 7 | `services/training-service` | `50057` | `8069` | `9090` | Eğitim videoları, kategoriler, yorumlar, arama ve öğrenme etkileşimleri (`HTTPTrainingHandler`). |
| 8 | `services/notifications-service` | `50058` | `8063` | `9090` | Çok kanallı uygulama içi bildirimler, Kavenegar SMS gönderimi ve SMTP / Mailpit e-posta dağıtımı. |
| 9 | `services/calendar-service` | `50059` | `8060` | `9090` | Platform takvim etkinlikleri, Celali takvim planlaması ve vatandaş etkinlik etkileşimleri. |
| 10 | `services/storage-service` | `50060` | `8059` | `9090` | Parçalı dosya yüklemeleri, yerel `/uploads/` sunumu ve üst akış FTP varlık senkronizasyonu (`ChunkManager`, `FTPClient`). *(Not: `GRPC_PORT` tanımlı değilse `main.go` varsayılanı `50059` kullanır; Compose ve `config.env.sample` `50060` portunu bağlar.)* |
| 11 | `services/social-service` | `50061` | `8064` | `9090` | Sosyal profiller, takip ilişkileri, etkinlik akışları ve topluluk meydan okumaları. |
| 12 | `services/financial-service` | `50062` | `8065` | `9090` | Mağaza siparişleri, Parsian ve Sadad IPG ödeme/geri çağrı işlemleri, finansal işlem kayıtları (`OrderPaymentService`, `SadadClient`, `WalletAdapter`). |
| 13 | `services/buildings-service` | `50063` | `8072` | `9090` | 3B bina modelleri, inşaat paketleri, baloncuk çapı hesaplama, giriş yapılandırması ve kuponlar (`BuildingRepository`, `BuildingService`, `BuildingEntryService`, `HTTPBuildingsHandler`). |
| 14 | `services/sitemap-generator-service` | — | `8071` | `9090` | Zamanlanmış XML site haritası üretimi (her 3 saatte bir `/opt/metarang/sitemaps` dizinine) + HTTP sağlık uç noktası (`SitemapService`, `GenerateAll`, `StartScheduler`). |
| 15 | `services/websocket-gateway` | — | `3002` | — | Redis Pub/Sub ve `auth-service` doğrulamasıyla köprülenmiş gerçek zamanlı Socket.IO v4 / WebSocket uç ağ geçidi (`Hub`). |
| 16 | `services/health-check-service` | — | `8090` | `8090` | Tüm servisleri, MySQL, Redis, önbellek metriklerini, üçüncü taraf API'leri ve Istio çalışma süresini izleyen ağ geneli bağımlılık telemetri toplayıcısı (`/live`, `ServiceStatus`, `HealthResponse`). |

### 3.2 Paylaşılan Çalışma Alanı, Test, Ağ Geçidi ve Orkestrasyon Dizinleri

| Yol | Boyut ve İçerik | Operasyonel Amaç |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/` (`14` `.proto` dosyası), `shared/pb/` (`27` üretilmiş Go stub'ı), `shared/pkg/` (`12` yeniden kullanılabilir paket: `auth`, `db`, `grpc`, `helpers`, `i18n`, `jalali`, `logger`, `metrics`, `migrate`, `period`, `sentry`, `unseenevents`), `shared/cmd/migrate/` | `go.work` ile bağlanan tek ortak Go modülü; kanonik gRPC stub'ları, veritabanı/TLS yardımcıları, Celali takvim araçları, yerelleştirme (`fa`/`en`), Prometheus metrikleri, Sentry entegrasyonu ve SQL migrasyon yürütücüsünü barındırır. |
| **`tests/`** | `15` özel servis test modülü + `tests/database/` (MySQL şema ve eşzamanlılık paketi) | `GOWORK=off` ile yürütülen ayrıştırılmış entegrasyon/handler/repository testleri. `services/*` içindeki `*_test.go` dosyalarıyla birlikte toplam kapsam **`504` test dosyası / `2,388` test işlevi / `95,768` test satırıdır**. |
| **`kong/`** | `kong/kong.yml` (`674` satır) | `:8000` vekil portunda `16` rota bloğu üzerinden `14` üst akış servisini (`13` temel servis + `swagger-ui`) yönlendiren veritabanısız (DB-less) Kong 3.0 yapılandırması (konteyner içi yönetim `:8001`). |
| **`k8s/`** | `15` servis dağıtım dizini + `k8s/kong/`, `k8s/istio/`, `k8s/monitoring/`, `mysql-statefulset.yaml`, `redis-deployment.yaml`, `shared-config.yaml` | Kubernetes ve Istio bildirimleri (`sitemap-generator-service` dağıtımı `MR-CORE-04` kapsamında eklenecek; Istio port sapması ve `securityContext` sıkılaştırması için denetim notlarına bakın). |
| **`openapi/` ve `scripts/`** | `openapi/openapi.yaml` (`7,946` satır, `148` yol, `193` işlem), `openapi/routes.yaml` (`2,358` satır), `scripts/schema.sql` (`2,476` satır), `scripts/migrations/`, `scripts/gen-openapi/`, `scripts/generate-grpc-certs.sh` | OpenAPI dokümantasyon üreteci, Swagger UI (`:8081` doğrudan / `:8000/` Kong üzerinden), kanonik MySQL 8 şema dökümü, sıralı SQL migrasyonları ve gRPC TLS sertifika üretim betikleri. |
| **`monitoring/`** | `monitoring/prometheus/` (`prometheus.yml`, `alerting_rules.yml`, `recording_rules.yml`), `monitoring/grafana/` (`5` pano klasörü: overview, services, infrastructure, dependencies, api-gateway) | Tam yığın Altın Sinyaller gözlemlenebilirliği (`Prometheus :9090`, `Grafana :3001`). |

### 3.3 Temel Üretim Modülleri ve Dışa Aktarılan Semboller (`3,773` Dizinlenmiş Sembol)

Aşağıdaki tablo `code-graph/snapshots/repos/core-microservices.symbols.json` içinde dizinlenen başlıca elle yazılmış Go modüllerini ve `.proto` sözleşmelerini özetler (`shared/pb/*` altındaki `auth.pb.go` [9,447 satır] ve `features.pb.go` [8,961 satır] gibi otomatik üretilen dosyalar elle düzenlenmez ve `make proto` ile yenilenir):

| Kaynak Dosya Yolu | LOC | Tür | Başlıca Dışa Aktarılan Semboller |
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

## 4. Sözleşmeler, Protobuf Eşitliği, `security-http3-api` Uyumu ve Adli Denetim Matrisi

### 4.1 Depolar Arası Sözleşme ve Aktarım Doğrulama Matrisi

`0e66b3540b94` temel commit'i üzerinde `WORLD-OF-METARANG/shared-contracts`, `WORLD-OF-METARANG/sso-core` ve `WORLD-OF-METARANG/security-http3-api` karşısında yapılan adli doğrulama şu durumu teyit eder:

| Doğrulama Sütunu | Üst Akış Kanonik Kaynak | Doğrulanmış Mevcut Durum | Uyum Durumu |
| :--- | :--- | :--- | :---: |
| **Temel `.proto` Sözleşmeleri (`14/14`)** | `shared-contracts/proto/core/*.proto` (`auth`, `calendar`, `commercial`, `commercial_rates`, `common`, `dynasty`, `features`, `financial`, `levels`, `notifications`, `social`, `storage`, `support`, `training`) | `shared/proto/*.proto` içindeki **`14/14`** `.proto` dosyasının tamamı `shared-contracts/proto/core/*.proto` ile **bayt bayt özdeştir** (`0` sapma). | **%100 Senkron** |
| **OpenAPI Şartnamesi** | `shared-contracts/openapi/core-microservices/openapi.yaml` | `openapi/openapi.yaml` (`7,946` satır, `148` yol, `193` işlem, OpenAPI `3.0.3`) `shared-contracts` ile **bayt bayt özdeştir** (hedef: OpenAPI `3.1` yükseltmesi). | **%100 Senkron** |
| **`CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto` (`VerifyAccessToken`, `IntrospectCitizenSession`, `CitizenIdentityRef`) | **`%0` Uygulandı:** `auth.proto` hâlâ durumsuz RS256/ES256 JWT doğrulaması olmaksızın opak Sanctum token `user_id` döndüren eski `auth.AuthService.ValidateToken` arabirimini sunmaktadır (`MR-CORE-04`). | **%0 (Açık)** |
| **`security-http3-api` mTLS / HTTP/3 (`v2.2.0`)** | `security-http3-api` (`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`: UDP 443 QUIC/`h3`, TLS 1.3, çift atlamalı mTLS, sıfır 0-RTT, HTTP `Idempotency-Key`) | **3 sütunun tamamında uyumsuz:** 16 servis ve Kong'un tümünde TCP üzerinden düz metin HTTP/1.1; `shared/pkg/grpc/tls.go:15-32` içinde `GRPC_TLS_ENABLED` varsayılanı `false` (`insecure.NewCredentials()`); etkinleştirildiğinde TLS 1.2 tabanı (`tls.go:47,73`); isteğe bağlı istemci sertifikası doğrulaması ve sıfır HTTP `Idempotency-Key` zorunluluğu (`MR-CORE-04`). | **Uyumsuz** |
| **gRPC Yetkilendirme Araya Giricileri** | `shared/pkg/auth/interceptor.go` | `13` gRPC sunucusunun `8`'i `auth.UnaryServerInterceptor` eklemez; `4`'ü (`buildings`, `commercial`, `features`, `financial`) başlangıçta `auth-service` bağlantısı başarısız olursa fail-open çalışır; `0/13` `StreamServerInterceptor` kaydeder; tek statik `INTERNAL_SERVICE_SECRET` tüm RPC'lerde sınırsız kimliğe bürünmeye izin verir (`MR-CORE-01`). | **Sıkılaştırma Gerekli** |
| **İşlemsel Kilitleme ve Outbox** | MySQL 8 ACID ve dağıtık takas | `11` adet `SELECT ... FOR UPDATE` noktası mevcuttur (`SettleFeaturePurchase` güçlü idempotency sunar), ancak `0` Transactional Outbox uygulaması vardır; `RejectBuyRequest`, `DeleteBuyRequest`, `handleLimitedFeature` ve `buyFromRGB` işlem ve idempotency anahtarı olmadan çalışır (`MR-CORE-02`). | **Kısmi** |
| **K8s / Istio / Kong Sapması** | `kong/kong.yml` karşısında `k8s/kong/kong-config.yaml` ve `k8s/istio/virtual-services.yaml` | `k8s/kong/kong-config.yaml` `7/13` temel servisi atlar ve `credentials: true` ile `origins: ['*']` tanımlar; `k8s/istio/virtual-services.yaml` `7` servisi yanlışlıkla `50051` portuna ve `websocket-gateway`'i `3000`'e yönlendirir; `0/15` dağıtımda `securityContext` bulunur; `sitemap-generator-service` K8s bildirimine sahip değildir (`MR-CORE-04`). | **Sapma Tespit Edildi** |

### 4.2 Kullanım Örnekleri (İç gRPC Takası ve Uç Doğrulama)

```go
// Örnek: Belirleyici IdempotencyKey ile commercial-service SettleFeaturePurchase çağrısı
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// İç servis üstverisini ekle (MR-CORE-01 / MR-CORE-04 altında servis bazlı mTLS/JWT'ye taşınacak)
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
# Yerelde canlı gRPC servislerini ve uç sağlık uç noktalarını inceleme
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### 4.3 Şeffaf Adli Güvenlik, Performans ve Teknik Borç Bulguları (`AUDIT-v2026.12.19-R3`)

Aşama 6 Adli Denetimi sırasında `origin/main` üzerinde tespit edilen tüm mevcut bulgular şeffaf biçimde belgelenmiş ve öncelikli `WORLD-OF-METARANG/task-hub` iş paketleriyle eşleştirilmiştir (bu dokümantasyon dalgasında üretim koduna dokunulmamıştır):

| Bulgu Kimliği | Önem | Kod Konumu | Doğrulanmış Adli Bulgu | İyileştirme Paketi |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **KRİTİK** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`; `http_auth_account.go:225-255`; `kong/kong.yml:528`; `shared/pkg/helpers/id_generator.go:59-66` | `crypto/rand` yerine `time.Now().UnixNano()` ile tohumlanan `math/rand` ile öngörülebilir bearer token üretimi ve Kong üzerinden kimlik doğrulamasız genel `POST /api/auth/validate` canlı token kâhini; `id_generator.go` da kriptografik olmayan `math/rand` kullanır. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **KRİTİK** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`; `chunk_manager.go:112-154,223-240`; `kong/kong.yml:160-191` | `POST /api/upload` üzerinde kimlik doğrulamasız, hız sınırsız, sınırsız `io.ReadAll(file)` kullanan, MIME/sihirli bayt veya uzantı doğrulaması olmayan, `.html`/`.svg`/`.js` uzantılarını koruyan ve `/uploads/` üzerinde `nosniff` veya `Content-Disposition: attachment` olmadan `http.ServeFile` ile satır içi sunan keyfî dosya yükleme (Stored XSS + OOM/disk DoS). | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **KRİTİK** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | Çifte iade ve çifte harcama yarış koşulları: `RejectBuyRequest` ve `DeleteBuyRequest`, `locked_assets`/`buy_requests` silinmeden önce DB işlemi, `FOR UPDATE` kilidi veya idempotency anahtarı olmadan `AddBalance` ile alıcıya iade yapar; `handleLimitedFeature` ve `buyFromRGB` de işlem ve geri alma iadesi olmadan yürütülür. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **KRİTİK** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`; `wallet_service.go:127-187` | `UnlockBalance`, `DELETE FROM locked_assets LIMIT 1` öncesinde cüzdana kredi ekler ve `RowsAffected()` değerini yok sayar (hayalet bakiye basımı); `LockBalance`/`UnlockBalance` `decimalFromAmount` işaret/NaN kontrollerini atlar (negatif `LockBalance` bakiye artırır); eski repo metotları `validWalletAsset()` olmadan `fmt.Sprintf` ile varlık adını SQL'e ekler. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **YÜKSEK** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`; `{buildings,commercial,features,financial}-service`; `shared/pkg/auth/interceptor.go:64-67` | `8/13` gRPC sunucusu `auth.UnaryServerInterceptor` içermez, `4`'ü başlangıçta `auth-service` bağlantısı başarısız olursa fail-open olur, `0/13` `StreamServerInterceptor` bağlar ve tek statik `INTERNAL_SERVICE_SECRET` her RPC'de sınırsız kimliğe bürünme sağlar. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **YÜKSEK** | `shared/pkg/grpc/tls.go:15-32,45-75`; `financial-service/internal/service/order_payment.go:159-182`; `sadad/client.go:358-364`; `auth_service.go:392-395`; `websocket-gateway/internal/hub/hub.go:173-176` | Varsayılan düz metin gRPC (`GRPC_TLS_ENABLED=false`, TLS 1.2 tabanı) ve HTTP/1.1 `security-http3-api` ile uyumsuz; kimlik doğrulamasız Sadad `/api/order/callback` sıralı `OrderId` ile herhangi bir bekleyen siparişi iptal edebilir ve ham ödeme PII/`SignData` verisini günlüğe yazar; OAuth yönlendirmesi ve WebSocket el sıkışmasında URL sorgu dizesinde (`?token=`) bearer token aktarımı + `websocket-gateway` ve K8s Kong'da kimlik bilgili CORS yansıtması. | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **ORTA** | `services/*/Dockerfile` (16/16: `GOSUMDB=off`); `storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`; `k8s/istio/virtual-services.yaml`; `.github/workflows/metarang-core.yml:37`; `query`; `.gopls/settings.json` | Tedarik zinciri ve altyapı açıkları: 16 Dockerfile'ın tamamında `GOSUMDB=off`, `chmod 777` geri dönüşlü root `storage-service` giriş noktası ve mutex'siz düz metin FTP, `0/15` K8s `securityContext`, `13/16` serviste eksik HTTP zaman aşımları, bozuk Istio VirtualService portları (`50051`/`3000`), `ai-spec-gate` eksik `security-gate` bağımlılığı ve gereksiz commit edilmiş dosyalar (`query`, `.gopls/settings.json`). | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **YÜKSEK** | `services/auth-service/internal/repository/token_repository.go:129,164-170`; `storage-service/internal/ftp/client.go:16,33-85`; `financial-service/internal/grpcclients/adapters.go:33-60` | 16 servisin tamamında kimliği doğrulanmış her API isteği MySQL `UPDATE personal_access_tokens` çalıştıran sınırsız bir goroutine başlatır (`100M+` ölçekte ağır yazma amplifikasyonu); `FTPClient.conn` mutex eşitlemesinden yoksundur; `financial-service` `WalletAdapter` `IdempotencyKey` göndermez ve servisler arası mutasyonlarda Transactional Outbox yoktur. | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **YÜKSEK / ORTA** | `services/{commercial,social,training}-service` (`0` kaynak yanı birim testi); `tests/database/` (`2` dosya, `582` satır); `features-service/.../buy_request_service.go` (`617` satır ölü kod); eksik `metarang.dna.json` | Üç temel servis kaynak yanı birim testlerinden yoksun; `tests/database` cüzdan/pazar yeri yarışları için eşzamanlılık regresyon testlerinden yoksun; 617 satırlık `buy_request_service.go` bağlı olmayan yinelenen kod; `metarang.dna.json` oluşturulmayı bekliyor. | `MR-CORE-02` + `MR-CORE-05` |

---

## 5. Kesin Kurulum, Protobuf Kod Üretimi, Derleme, Lint ve Test Komutları

### Ön Koşullar
- **Go `1.26.0`** (`go.work` tarafından kesin olarak gereklidir; Go `1.24.x` gibi eski araç zincirleri çalışma alanını derleyemez)
- **Protocol Buffers** (`protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`)
- **Docker ve Docker Compose v2**, **GNU Make**, **`golangci-lint`**

```bash
# 1. Go 1.26.0 araç zincirini doğrula ve 14 Protocol Buffer stub'ının tamamını shared/pb/* içine üret
go version
make proto
# (Eski stub'lar çakışırsa: make clean-proto && make proto)

# 2. OpenAPI şartnamesini üret (openapi/routes.yaml -> openapi/openapi.yaml) ve Swagger UI başlat
make openapi
make docs

# 3. Servis başına yerel config.env dosyalarını oluştur (config.env asla commit edilmemelidir)
cp services/auth-service/config.env.sample services/auth-service/config.env
# Veya scripts/generate-configs.sh ile tüm şablonları üret

# 4. Tam yerel geliştirme yığınını başlat (MySQL 8, Redis 7, oto-migrasyon, Mailpit :8025, Kong :8000, 16 servis)
make dev
make ps
make logs-service SERVICE=auth-service

# 5. Veritabanı şeması içe aktarma ve Laravel tarzı SQL migrasyon yaşam döngüsü
make import-schema          # scripts/schema.sql yükler ve migrasyonları taban çizgisine alır
make migrate-status         # Uygulanmış ve bekleyen SQL migrasyonlarını listeler
make migrate                # Bekleyen migrasyonları Compose migrate göreviyle çalıştırır (veya USE_HOST_MIGRATE=1)
make migrate-make NAME=add_wallet_audit_index

# 6. Birim, Servis Modülü, Kapsama ve Veritabanı Test Paketlerini Çalıştır
make test-unit              # Tüm services/* altında go test ./internal/... -v -race çalıştırır
make test-services          # 12 özel tests/<service> modülünde GOWORK=off go test ./... -v -race çalıştırır
make test-database          # tests/database/ içinde MySQL şema ve eşzamanlılık testlerini çalıştırır
make test-all               # Tam paket (test-unit + test-services + test-database)

# Hedefli servis testleri ve kapsama kapıları (en az %70 ifade kapsaması)
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# 7. Statik Analiz, Biçimlendirme ve Kong Ağ Geçidi Doğrulaması
make lint                   # .golangci.yml kurallarını uygular (gofmt, goimports, errcheck, govet, ineffassign, staticcheck, unused)
make kong-validate          # Kong konteyneri içinde kong/kong.yml dosyasını doğrular
make kong-reload            # kong/kong.yml değişikliklerinden sonra DB-less Kong'u yeniden başlatır
```

---

## 6. Ortam ve Çalışma Zamanı Yapılandırma Matrisi

Her mikroservis yerel ayarlarını `services/<service>/config.env.sample` dosyasından kopyalanan ve Git tarafından yok sayılan `services/<service>/config.env` dosyasından yükler. Docker Compose ve Dokploy dağıtımlarında `docker-compose.yml` paylaşılan altyapı geçersiz kılmalarını (`env_file` + `environment`) enjekte eder. Gerçek kimlik bilgilerini, özel anahtarları veya ödeme sırlarını asla commit etmeyin.

| Yapılandırma Alanı | Ortam Değişkenleri | Varsayılan / Örnek Değer ve Çalışma Zamanı Davranışı |
| :--- | :--- | :--- |
| **gRPC Aktarımı ve TLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`, `GRPC_TLS_CA_FILE`, `GRPC_TLS_CLIENT_CERT_FILE`, `GRPC_TLS_CLIENT_KEY_FILE` | Varsayılan `GRPC_TLS_ENABLED=false` (sertifika yolları `/certs/grpc/*.{crt,key}`, üretim `scripts/generate-grpc-certs.sh` ile). `MR-CORE-04` kapsamındaki üretim hedefi `security-http3-api` ile uyumlu TLS 1.3 + zorunlu mTLS ile `true` değeridir. |
| **Servisler Arası Kimlik Doğrulama** | `INTERNAL_SERVICE_SECRET` | Servisler arasında `x-service-token` gRPC üstverisi olarak iletilir (örneklerde `change-me-in-production`). Güçlendirilmiş sır yöneticisinden enjekte edilmeli ve `MR-CORE-01` altında kapsamlı mTLS/JWT kimliğine taşınmalıdır. |
| **MySQL 8 Kalıcılığı ve Migrasyonlar** | `MYSQL_ROOT_PASSWORD`, `MYSQL_DATABASE`, `MYSQL_USER`, `MYSQL_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_DATABASE`, `TZ`, `MIGRATE_DB_USER`, `MIGRATE_DB_PASSWORD`, `MIGRATE_FORCE`, `SKIP_MIGRATE` | Varsayılan veritabanı `metarang_db`, port `3306`, saat dilimi `TZ=Asia/Tehran` (Celali/yerel zaman damgalarının MySQL `NOW()` ile eşleşmesi için). Compose tek seferlik `migrate` servisini uygulamalardan önce çalıştırır; üretimde `APP_ENV=production` ve `MIGRATE_FORCE=1` gerekir. |
| **Redis 7 Önbellek, Pub/Sub ve Hız Sınırları** | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_URL`, `REDIS_ADDR` | Varsayılan port `6379`, DB `0`. `REDIS_PASSWORD` tanımlıysa Redis `--requirepass` ile başlar ve servisler `buildRedisURL`'in AUTH uygulaması için statik `REDIS_URL` değerini boşaltır. |
| **Kong 3.0 Bildirimsel Ağ Geçidi** | `KONG_PROXY_LISTEN`, `KONG_ADMIN_LISTEN`, `kong/kong.yml` | `kong:3.9.3` DB-less modda çalışır; vekil `0.0.0.0:8000` adresini dinler, yönetim API'si yalnızca konteyner içi `127.0.0.1:8001` ile sınırlıdır (ana makineye açılmaz). |
| **Dış Entegrasyonlar (`config.env.sample`)** | `OAUTH_SERVER_URL`, `OAUTH_CLIENT_ID`, `OAUTH_CLIENT_SECRET`, `KAVENEGAR_API_KEY`, `SMTP_*`, `PARSIAN_MERCHANT_ID`, `PARSIAN_PIN`, `SADAD_*`, `FTP_HOST`, `FTP_PORT`, `FTP_USER`, `FTP_PASSWORD`, `FTP_BASE_URL` | **Zaman Tüneli Tekli Oturum Açma (SSO)**, Kavenegar SMS, SMTP e-posta (`make dev` altında Mailpit `http://localhost:8025` / SMTP `:1025` ile geçersiz kılınır), Parsian/Sadad IPG ödeme geçitleri ve FTP depolama arka ucu. |
| **Gözlemlenebilirlik (Sentry, Prometheus, Grafana)** | `SENTRY_DSN`, `METRICS_PORT`, `GF_SERVER_HTTP_PORT`, `GF_SERVER_ROOT_URL`, `ISTIO_METRICS_URL` | `SENTRY_DSN`, `shared/pkg/sentry` üzerinden hata telemetrisini açar; servisler Prometheus metriklerini `METRICS_PORT=9090` üzerinde sunar; Prometheus (`127.0.0.1:9090`) ve Grafana (`127.0.0.1:3001`) `monitoring/grafana/dashboards/` altında 5 hazır Altın Sinyal pano paketiyle gelir. |

---

## 7. **`ci-actions@v2` Dörtlü Zorunlu Kalite Kapısı** Yönetişimi

`main` veya `staging` dalını hedefleyen her Pull Request, `.github/workflows/metarang-core.yml` tarafından `WORLD-OF-METARANG/ci-actions@v2` çağrılarak **4 zorunlu istisnasız kalite kapısından** geçirilir:

1. **`governance` (`reusable-pr-governance.yml@v2`):** Conventional Commits (`feat(auth): ...`, `docs(core-microservices): ...`), `git commit -s` DCO imzası, geçerli `Citizen-ID` (`HM-\d{4,10}`), bağlı `WORLD-OF-METARANG/task-hub` `Task-UID` ve 4 bölümlü iki dilli PR şablonunda işaretli DCO + `GNU AGPL-3.0` lisans onay kutularını zorunlu kılar.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) ve `domain-pr-gates` (`reusable-domain-pr-gates.yml@v2`):** Değiştirilen servislerin Go derlemesini, birim/entegrasyon doğrulamalarını, protobuf/OpenAPI tutarlılığını ve bildirimsel YAML/JSON kontrollerini çalıştırır (`shared/` değişiklikleri tam ağ doğrulamasını tetikler).
3. **`security-gate` (`reusable-security-gate.yml@v2`):** Gitleaks sır taraması, Semgrep SAST, Trivy CVE/konteyner taraması, katı `LF` (`\n`) satır sonları, tüm üçüncü taraf GitHub Actions için 40 karakterlik Commit SHA sabitlemesi, açık sır aktarımı (sıfır `secrets: inherit`) ve satır içi statik analiz ya da sır tarayıcı bastırma yönergelerine sıfır tolerans yasağı uygular.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** Her değişikliğin bağlı `task-hub` görevinin şartnamesiyle tam uyumunu doğrulamak için `gemini-spec-hard-gate` çalıştırır.

> **Aktif Adli CI Denetim Notu (`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`):** `.github/workflows/metarang-core.yml` dosyasının `37.` satırı şu anda `ai-spec-gate.needs: [governance]` tanımını `security-gate` olmadan bırakmaktadır (bu durum `security-gate` ile eşzamanlı Gemini `429` hız sınırı çakışmasına yol açabilir) ve `16–20.` satırlar iş bazlı en az yetki yerine geniş üst düzey `write` izinleri verir. Her iki düzeltme `MR-CORE-05` içinde sıraya alınmıştır.

---

## 8. `task-hub` Issue-First İş Akışı ve XP Katkı Atfı

`main` dalına doğrudan commit atmak kesinlikle yasaktır. Her mimari, güvenlik, mikroservis ve dokümantasyon katkısı, **XP Katkı Defteri ve Uluslararası Özgeçmiş** kayıtlarında doğrulanmış kredi kazanmak için **Metarang Açık Kaynak Metaverse** Issue-First protokolünü izler:

1. **`task-hub` Üzerinden Onaylı Görev Alın:** [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) altındaki etkin bir `Task-UID` ile başlayın — örneğin Dalga 3 Dokümantasyon Senkronizasyonu (`MR-README-03-WAVE3` · Üst Hub [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · Bağlı Alt Görev [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)) veya Aşama 6 güvenlik/mimari yol haritası (`MR-CORE-01` – `MR-CORE-05`).
2. **Push Öncesi Alt Görev Bağlama ve Etki Yarıçapı Kontrolü:** Herhangi bir dalı göndermeden **önce** depo alt görevinin oluşturulduğundan, atandığından, etiketlendiğinden ve yerel GitHub Sub-Issues API'si aracılığıyla `task-hub` üst görevine bağlandığından emin olun. `shared-contracts`, `sso-core`, `security-http3-api`, `app-reactjs`, `web-nextjs` veya `ai-mcp-server` bileşenlerini etkileyen `.proto`, Kong rotası, veritabanı tablosu ya da kimlik/cüzdan kuralı değişikliklerinden önce `AGENTS.md`, `GEMINI.md` ve `code-graph/snapshots/repos/core-microservices.symbols.json` dosyalarını inceleyin.
3. **DCO İmzası, İki Dilli Teslim ve 7 Dil Eşitliği:** Her commit'i `git commit -s` ile imzalayın, 7 dilde tam `README.md` eşitliğini (`en`, `fa`, `ar`, `ru`, `zh`, `tr`, `ja`) koruyun, teslimatları `docs/tasks/<TASK-UID>/README.md` içinde iki dilli (İngilizce + Farsça) belgeleyin ve 4 bölümlü PR şablonunu `Task-UID`, `Citizen-ID`, `Parent Hub Issue` ve `Closes WORLD-OF-METARANG/core-microservices#<issue>` alanlarıyla doldurun.
4. **Beş Yönetişim Kasası Bağlantıları (Governance Vaults):**
   - **Kasa 1 — Adli Teknik Dosya (`audit-engine`):** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **Kasa 2 — AST Sembol Anlık Görüntüsü (`code-graph`):** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **Kasa 3 — Kanonik Yapay Zekâ Ajan Kılavuzu (`repo-topology`):** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **Kasa 4 — Yönetici Mimari Şartı (`executive-specs`):** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **Kasa 5 — GEO / Yapay Zekâ Tarayıcı Bilgi Dosyası (`metarang-media`):** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## Canlı Yönetişim, Çapraz Depo Topolojisi ve Master Sheet Grafiği

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **Resmî Rol ve Mimari Katman:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **GOV-STAGE-11 Teslimat Hattı:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **Yönetişim Kontrol Düzlemi Depoları:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Yaşayan Anayasa `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Üst Akış Sağlayıcılar:** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Alt Akış Tüketiciler (`LOCKSTEP` Eşleri):** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Kataloglanmış Çekirdek Algoritmalar (`GOV-ALGO-10`):** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [Merkezî Kayıt Defteri](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Canlı 10 Sekmeli Master Google Sheet (Herkese Açık Yorumcu Bağlantıları):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
