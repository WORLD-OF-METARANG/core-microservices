<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div dir="ltr" lang="ru-RU" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ru-RU" />
</div>

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**Официальные языки (7/7):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)
> **Архитектурная роль (`backend-distributed` · `REPO-019`):** Конституционная микросервисная основа уровня Tier-0 на Go 1.26.0 для экосистемы **Метавселенная Метаранг** (`go.work`: 16 независимо развертываемых сервисов + модуль `shared/`), объединяющая 14 базовых контрактов Protocol Buffers, декларативную маршрутизацию Kong 3.0, потоковую передачу Socket.IO v4, транзакционные реестры MySQL 8, Redis 7 и оркестрацию Kubernetes/Istio.
<!-- METARANG-7LANG-HEADER-END -->

# WORLD-OF-METARANG / `core-microservices` (`REPO-019`)

**Конституционная микросервисная основа уровня Tier-0 на Go** в гипермасштабной открытой экосистеме из 40 репозиториев **Метавселенная Метаранг** (`GNU AGPL-3.0`), спроектированная как многомодульное рабочее пространство Go **1.26.0** (`go.work`), обеспечивающее идентификацию, рынок виртуальных земель, коммерческие кошельки, 3D-строительство, прогрессию уровней граждан, династии, платежи, уведомления, файловое хранилище и потоковую передачу событий в реальном времени для `100M+` глобальных граждан.

> **Исправление конституционной лицензии и устаревшей документации:** Данный репозиторий официально распространяется под лицензией **`GNU AGPL-3.0`** (`AGPL-3.0-only`, подтверждено в файле [`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE)). Прежняя устаревшая версия `README.md` ошибочно указывала `"Proprietary - metarang Platform"`, пропускала три действующих сервиса (`buildings-service`, `social-service` и `health-check-service`) и ссылалась на устаревший `Go 1.21+` вместо актуального инструментария `go.work` **`Go 1.26.0`**. Все приведенные ниже метрики, порты, контракты и выводы верифицированы непосредственно по базовому коммиту `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` (`AUDIT-v2026.12.19-R3`).

---

## 1. Архитектурная роль и 4D-таксономия управления

Репозиторий `WORLD-OF-METARANG/core-microservices` (`REPO-019`) реализует ключевой транзакционный, доменный и real-time бэкенд-уровень платформы Метаранг. Базовые контракты управляются в `WORLD-OF-METARANG/shared-contracts`, федерация идентификации интегрируется с **Единый вход «Туннель времени» (SSO)** (`WORLD-OF-METARANG/sso-core`), транспортная безопасность ориентирована на стандарты `WORLD-OF-METARANG/security-http3-api`, а клиентские приложения (`app-reactjs`, `web-nextjs`, `admin-panel`, `ai-mcp-server`) взаимодействуют с периметром через Kong 3.0 и `websocket-gateway`.

| Измерение управления | Верифицированное фактическое значение | Канонический источник доказательств |
| :--- | :--- | :--- |
| **ID репозитория и рабочее пространство** | `REPO-019` · `WORLD-OF-METARANG/core-microservices` (`go.work`: 16 сервисов + `shared`, `go1.26.0`) | `go.work`, `audit-engine/catalog/index-40-repos.json` |
| **Измерение 1 — Научная ветвь** | `backend-distributed` | `audit-engine/catalog/index-40-repos.json` |
| **Измерение 2 — Плоскость исполнения** | `Backend-Go-Laravel` (`go-grpc-rest-kong-istio-mesh`) | `audit-engine/catalog/index-40-repos.json` |
| **Измерение 3 — Уровень критичности** | `Tier-0-Constitutional` | `audit-engine/catalog/index-40-repos.json` |
| **Измерение 4 — Версия аудита и готовность** | `AUDIT-v2026.12.19-R3` · индекс готовности **`95%`** | Хранилище аудита `audit-engine` (`stage6-backend`) |
| **Базовый коммит SHA (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **Лицензия и владение кодом** | **`GNU AGPL-3.0`** (`AGPL-3.0-only`, официально отменяет ошибочное `'Proprietary'` в старом README) · Глобальный CODEOWNER `@hosseinqadiri` | `LICENSE`, `.github/CODEOWNERS` |
| **Масштаб кодовой базы** | **`1,335`** отслеживаемых файлов (`0` бинарных `.pyc`) · **`169,896`** строк нетестового кода (`265,664` строк кода всего в `645` рабочих модулях) | Прямое сканирование Git и AST |
| **Публичная поверхность API** | **`3,773`** проиндексированных символа в **`645`** нетестовых модулях и workflow (`14` контрактов `.proto`, `148` путей OpenAPI / `193` операции) | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **Автоматизированные тесты** | **`504`** тестовых файла (`95,768` строк тестов, **`2,388`** функций `Test*`/`Benchmark*`/`Fuzz*`, ~`1,305` подтестов `t.Run`); требуется Go `1.26.0` | Прямое сканирование тестов (`services/*` и `tests/*`) |
| **Атомарно связанные узлы (`Atomic-Lock Peers`)** | `shared-contracts`, `sso-core`, `security-http3-api`, `ai-mcp-server`, `app-reactjs`, `web-nextjs`, `ci-actions` | Межрепозиторный граф зависимостей |
| **Рабочая группа Bale** | `repo:core-microservices` (`team_chat_id: 5703121948`) | `github-bale-router/kv-seed.json` |

---

## 2. Межрепозиторная архитектура и топология исполнения

Весь публичный трафик HTTP/REST терминируется на декларативном **периметровом шлюзе Kong 3.0** (`kong/kong.yml`: 14 сервисов и 16 блоков маршрутизации с ограничением скорости через Redis), а обновления в реальном времени передаются через **Socket.IO v4** (`websocket-gateway :3002`) поверх Redis Pub/Sub. Внутреннее межсервисное взаимодействие выполняется по **gRPC** с использованием сгенерированных стабов в `shared/pb/*` и общей реляционной схемы **MySQL 8** (`scripts/schema.sql` + упорядоченные SQL-миграции в стиле Laravel).

### 2.1 Граф межрепозиторной топологии и радиуса воздействия

```mermaid
flowchart LR
    subgraph Edge["Публичный периметр и real-time вход"]
        KONG["Шлюз Kong 3.0 (kong/kong.yml)\n14 сервисов · 16 блоков маршрутов · Redis RL"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 микросервисов Go (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\nТокены · KYC · Привязка кошелька"]
        COMM["commercial-service (50052 / 8067)\nРеестр кошельков · Блокировки · Курсы"]
        FIN["financial-service (50062 / 8065)\nЗаказы магазина · Шлюзы Sadad / Parsian"]
        FEAT["features-service (50053 / 8062)\nВладение землями · Маркетплейс · Доходы"]
        STOR["storage-service (50060 / 8059)\nЧанковая загрузка · Локально / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["Хранение данных и межрепозиторные контракты"]
        MYSQL["Общая схема MySQL 8\n(scripts/schema.sql)"]
        REDIS["Redis 7\nКэш · Pub/Sub · Rate Limits"]
        SC["shared-contracts\n14 базовых Proto (100% синхр.)\nauth_bridge.proto (0% реал.)"]
        H3["security-http3-api\nЦель QUIC/h3 + TLS 1.3 mTLS"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "Эталон контрактов" .-> CoreMesh
    H3 -. "Разрыв политики mTLS/h3" .-> KONG
```

### 2.2 Последовательность операций (Покупка участка и идемпотентный расчет кошелька)

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as Клиент гражданина (app-reactjs / web-nextjs)
    participant Kong as Периметровый шлюз Kong 3.0 (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (Bearer-токен)
    Kong->>Feat: Пересылка HTTP/1.1-запроса
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: Поиск SHA-256 токена + асинхр. UPDATE last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: Упорядоченная блокировка UserID + wallet_mutation_operations + списание/зачисление
    Comm-->>Feat: Расчет выполнен (Settlement OK)
    Feat->>DB: Обновление владельца + COMMIT (без Transactional Outbox)
    Feat->>DB: Публикация события Redis feature-status
    Feat-->>Citizen: 200 OK Право собственности передано
```

---

## 3. Анатомия кодовой базы, полный каталог 16 сервисов и экспортируемые символы

Каждый сервис следует строгому слоистому направлению зависимостей: `transport handler (gRPC и/или HTTP) -> service (бизнес-правила) -> repository (хранилище / внешние адаптеры)`. Межсервисные вызовы выполняются исключительно через gRPC-клиенты и сгенерированные стабы в `shared/pb/` без прямого импорта `internal`-пакетов других сервисов.

### 3.1 Полный каталог 16 микросервисов и карта портов (`go.work`)

| № | Каталог сервиса | Порт gRPC | Порт HTTP / WS | Порт метрик | Основная доменная ответственность и ключевые компоненты |
| :---: | :--- | :---: | :---: | :---: | :--- |
| 1 | `services/auth-service` | `50051` | `8066` | `9090` | Идентификация, OAuth/SSO callback, Bearer-токены, KYC, подтверждение смены телефона, привязка кошелька, безопасность аккаунта (`AuthService`, `UserRepository`, `TokenRepository`). |
| 2 | `services/commercial-service` | `50052` | `8067` | `9090` | Мультивалютные кошельки, атомарный расчет покупки участков (`SettleFeaturePurchase`), заблокированные активы (`LockBalance`/`UnlockBalance`), рефералы, курсы обмена. |
| 3 | `services/features-service` | `50053` | `8062` | `9090` | Виртуальные земельные участки (`features`), заявки на покупку/продажу на маркетплейсе, льготные периоды, почасовая прибыль, RGB-ценообразование (`FeatureService`, `MarketplaceService`, `HTTPFeaturesHandler`). |
| 4 | `services/levels-service` | `50054` | `8061` | `9090` | Прогрессия уровней граждан, пороги баллов, призы и самоцветы уровней, активности, испытания (`LevelRepository`). |
| 5 | `services/dynasty-service` | `50055` | `8068` | `9090` | Династии граждан, семейные деревья, запросы на вступление, привязка земель династии (`HTTPDynastyHandler`, `JoinRequestService`). |
| 6 | `services/support-service` | `50056` | `8070` | `9090` | Тикеты поддержки, жалобы на нарушения, заметки модерации, события пользователей, вложения файлов (`HTTPSupportHandler`). |
| 7 | `services/training-service` | `50057` | `8069` | `9090` | Видеоуроки, категории, комментарии, поиск и взаимодействия обучения (`HTTPTrainingHandler`). |
| 8 | `services/notifications-service` | `50058` | `8063` | `9090` | Многоканальные уведомления в приложении, доставка SMS через Kavenegar и рассылка почты через SMTP / Mailpit. |
| 9 | `services/calendar-service` | `50059` | `8060` | `9090` | События календаря платформы, планирование по календарю Джалали и взаимодействия пользователей. |
| 10 | `services/storage-service` | `50060` | `8059` | `9090` | Чанковая загрузка файлов, локальная раздача `/uploads/` и синхронизация с внешним FTP (`ChunkManager`, `FTPClient`). *(Примечание: fallback в `main.go` задает `50059`, если `GRPC_PORT` не указан; Compose и `config.env.sample` привязывают `50060`.)* |
| 11 | `services/social-service` | `50061` | `8064` | `9090` | Социальные профили, подписки, ленты активности и общественные челленджи. |
| 12 | `services/financial-service` | `50062` | `8065` | `9090` | Заказы магазина, оплата и callback-обработка платежных шлюзов Parsian и Sadad, аудит транзакций (`OrderPaymentService`, `SadadClient`, `WalletAdapter`). |
| 13 | `services/buildings-service` | `50063` | `8072` | `9090` | 3D-модели зданий, строительные пакеты, расчет диаметра пузыря, настройки входа и купоны (`BuildingRepository`, `BuildingService`, `BuildingEntryService`, `HTTPBuildingsHandler`). |
| 14 | `services/sitemap-generator-service` | — | `8071` | `9090` | Периодическая генерация XML-карт сайта (раз в 3 часа в `/opt/metarang/sitemaps`) + HTTP health-эндпоинт (`SitemapService`, `GenerateAll`, `StartScheduler`). |
| 15 | `services/websocket-gateway` | — | `3002` | — | Периметровый шлюз реального времени Socket.IO v4 / WebSocket с мостом Redis Pub/Sub и валидацией через `auth-service` (`Hub`). |
| 16 | `services/health-check-service` | — | `8090` | `8090` | Агрегатор телеметрии здоровья всей сетки микросервисов: мониторинг всех сервисов, MySQL, Redis, метрик кэша, внешних API и Istio (`/live`, `ServiceStatus`, `HealthResponse`). |

### 3.2 Общее рабочее пространство, тестирование, шлюз и оркестрация

| Путь | Объем и состав | Операционное назначение |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/` (`14` `.proto`-файлов), `shared/pb/` (`27` сгенерированных Go-стабов), `shared/pkg/` (`12` общих пакетов: `auth`, `db`, `grpc`, `helpers`, `i18n`, `jalali`, `logger`, `metrics`, `migrate`, `period`, `sentry`, `unseenevents`), `shared/cmd/migrate/` | Единый общий Go-модуль в `go.work`; содержит gRPC-стабы, утилиты БД и TLS, календарь Джалали, локализацию (`fa`/`en`), метрики Prometheus, интеграцию Sentry и CLI-раннер SQL-миграций. |
| **`tests/`** | `15` выделенных тестовых модулей сервисов + `tests/database/` (набор тестов схемы и конкурентности MySQL) | Изолированные интеграционные и handler/repository тесты, запускаемые с `GOWORK=off`. Вместе с `*_test.go` внутри `services/*` суммарное покрытие составляет **`504` файла / `2,388` тестовых функций / `95,768` строк тестов**. |
| **`kong/`** | `kong/kong.yml` (`674` строки) | Декларативная DB-less конфигурация Kong 3.0 для `14` upstream-сервисов (`13` базовых сервисов + `swagger-ui`) в `16` блоках маршрутов на прокси-порту `:8000` (внутренний Admin API `:8001`). |
| **`k8s/`** | `15` каталогов развертывания сервисов + `k8s/kong/`, `k8s/istio/`, `k8s/monitoring/`, `mysql-statefulset.yaml`, `redis-deployment.yaml`, `shared-config.yaml` | Манифесты Kubernetes и Istio (деплоймент `sitemap-generator-service` запланирован в `MR-CORE-04`; см. заметки аудита о дрейфе портов Istio и добавлении `securityContext`). |
| **`openapi/` и `scripts/`** | `openapi/openapi.yaml` (`7,946` строк, `148` путей, `193` операции), `openapi/routes.yaml` (`2,358` строк), `scripts/schema.sql` (`2,476` строк), `scripts/migrations/`, `scripts/gen-openapi/`, `scripts/generate-grpc-certs.sh` | Генератор OpenAPI-спецификаций, Swagger UI (`:8081` напрямую / `:8000/` через Kong), канонический дамп схемы MySQL 8, упорядоченные SQL-миграции и скрипты выпуска TLS-сертификатов gRPC. |
| **`monitoring/`** | `monitoring/prometheus/` (`prometheus.yml`, `alerting_rules.yml`, `recording_rules.yml`), `monitoring/grafana/` (`5` категорий дашбордов: overview, services, infrastructure, dependencies, api-gateway) | Полная наблюдаемость Golden Signals (`Prometheus :9090`, `Grafana :3001`). |

### 3.3 Ключевые рабочие модули и экспортируемые символы (`3,773` проиндексированных символа)

Ниже представлены ключевые рукописные Go-модули и `.proto`-контракты из `code-graph/snapshots/repos/core-microservices.symbols.json` (сгенерированные файлы в `shared/pb/*`, такие как `auth.pb.go` [9,447 строк] и `features.pb.go` [8,961 строк], не редактируются вручную и перегенерируются командой `make proto`):

| Путь к исходному файлу | LOC | Тип | Основные экспортируемые символы |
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

## 4. Контракты, паритет Protobuf, соответствие `security-http3-api` и матрица аудита

### 4.1 Матрица верификации межрепозиторных контрактов и транспорта

Форензик-проверка базового коммита `0e66b3540b94` относительно `WORLD-OF-METARANG/shared-contracts`, `WORLD-OF-METARANG/sso-core` и `WORLD-OF-METARANG/security-http3-api` фиксирует следующее состояние:

| Область верификации | Вышестоящий канонический источник | Верифицированное фактическое состояние | Статус соответствия |
| :--- | :--- | :--- | :---: |
| **Базовые `.proto`-контракты (`14/14`)** | `shared-contracts/proto/core/*.proto` (`auth`, `calendar`, `commercial`, `commercial_rates`, `common`, `dynasty`, `features`, `financial`, `levels`, `notifications`, `social`, `storage`, `support`, `training`) | Все **`14/14`** файлов `.proto` в `shared/proto/*.proto` **побайтово идентичны** `shared-contracts/proto/core/*.proto` (`0` расхождений). | **100% синхр.** |
| **Спецификация OpenAPI** | `shared-contracts/openapi/core-microservices/openapi.yaml` | Файл `openapi/openapi.yaml` (`7,946` строк, `148` путей, `193` операции, OpenAPI `3.0.3`) **побайтово идентичен** `shared-contracts` (запланирован переход на OpenAPI `3.1`). | **100% синхр.** |
| **Сервис `CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto` (`VerifyAccessToken`, `IntrospectCitizenSession`, `CitizenIdentityRef`) | **Реализация `0%`:** `auth.proto` по-прежнему предоставляет устаревший `auth.AuthService.ValidateToken` с непрозрачным Sanctum-токеном `user_id` без stateless-интроспекции RS256/ES256 JWT (`MR-CORE-04`). | **0% (разрыв)** |
| **Соответствие `security-http3-api` mTLS / HTTP/3 (`v2.2.0`)** | `security-http3-api` (`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`: QUIC/`h3` UDP 443, TLS 1.3, двойной mTLS, запрет 0-RTT, HTTP `Idempotency-Key`) | **Не соответствует по всем 3 опорам:** открытый HTTP/1.1 поверх TCP на всех 16 сервисах и Kong; `GRPC_TLS_ENABLED` по умолчанию `false` (`insecure.NewCredentials()`) в `shared/pkg/grpc/tls.go:15-32`; нижний порог TLS 1.2 при включении (`tls.go:47,73`); опциональная проверка клиентских сертификатов и отсутствие проверки HTTP `Idempotency-Key` (`MR-CORE-04`). | **Не соответствует** |
| **Покрытие gRPC Auth Interceptors** | `shared/pkg/auth/interceptor.go` | `8` из `13` gRPC-серверов полностью пропускают `auth.UnaryServerInterceptor`; `4` (`buildings`, `commercial`, `features`, `financial`) переходят в fail-open при сбое подключения к `auth-service` при старте; `0/13` регистрируют `StreamServerInterceptor`; единый статический `INTERNAL_SERVICE_SECRET` дает неограниченную имперсонацию в любом RPC (`MR-CORE-01`). | **Требуется усиление** |
| **Транзакционные блокировки и Outbox** | ACID MySQL 8 и распределенные расчеты | Найдено `11` точек `SELECT ... FOR UPDATE` (надежная идемпотентность в `SettleFeaturePurchase`), но `0` реализаций Transactional Outbox; `RejectBuyRequest`, `DeleteBuyRequest`, `handleLimitedFeature` и `buyFromRGB` выполняются без транзакций и ключей идемпотентности (`MR-CORE-02`). | **Частично** |
| **Дрейф K8s / Istio / Kong** | `kong/kong.yml` против `k8s/kong/kong-config.yaml` и `k8s/istio/virtual-services.yaml` | `k8s/kong/kong-config.yaml` пропускает `7/13` базовых сервисов и задает `origins: ['*']` с `credentials: true`; `k8s/istio/virtual-services.yaml` ошибочно направляет `7` сервисов на порт `50051` и `websocket-gateway` на `3000`; `0/15` деплойментов задают `securityContext`; у `sitemap-generator-service` отсутствует K8s-манифест (`MR-CORE-04`). | **Обнаружен дрейф** |

### 4.2 Примеры использования (Внутренний gRPC-расчет и проверка периметра)

```go
// Пример: вызов commercial-service SettleFeaturePurchase с детерминированным IdempotencyKey
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// Передача метаданных внутреннего сервиса (миграция на mTLS/JWT запланирована в MR-CORE-01 / MR-CORE-04)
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
# Локальная проверка активных gRPC-сервисов и health-эндпоинтов периметра
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### 4.3 Прозрачные результаты аудита безопасности, производительности и техдолга (`AUDIT-v2026.12.19-R3`)

Все выявленные в `origin/main` проблемы задокументированы прозрачно и привязаны к приоритетным пакетам работ в `WORLD-OF-METARANG/task-hub` (в рамках данной волны документации рабочий код не изменялся):

| ID находки | Критичность | Расположение в коде | Верифицированное заключение аудита | Пакет исправления |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **CRITICAL** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`; `http_auth_account.go:225-255`; `kong/kong.yml:528`; `shared/pkg/helpers/id_generator.go:59-66` | Предсказуемые bearer-токены генерируются через `math/rand` с seed от `time.Now().UnixNano()` вместо `crypto/rand`, в сочетании с публично доступным неаутентифицированным `POST /api/auth/validate` через Kong (живой оракул токенов); `id_generator.go` также использует некриптографический `math/rand`. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **CRITICAL** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`; `chunk_manager.go:112-154,223-240`; `kong/kong.yml:160-191` | Неаутентифицированная загрузка произвольных файлов на `POST /api/upload` без rate-limiting с неограниченным `io.ReadAll(file)`, без проверки MIME/magic-байтов и расширений, с сохранением `.html`/`.svg`/`.js` и прямой отдачей через `http.ServeFile` на `/uploads/` без `nosniff` и `Content-Disposition: attachment` (Stored XSS + OOM/дисковый DoS). | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **CRITICAL** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | Состояния гонки двойного возврата и двойного списания: `RejectBuyRequest` и `DeleteBuyRequest` зачисляют средства покупателю через `AddBalance` без транзакций БД, блокировок `FOR UPDATE` или ключей идемпотентности до удаления `locked_assets`/`buy_requests`; `handleLimitedFeature` и `buyFromRGB` также выполняются без транзакций и отката. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **CRITICAL** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`; `wallet_service.go:127-187` | `UnlockBalance` зачисляет баланс до `DELETE FROM locked_assets LIMIT 1` и игнорирует `RowsAffected()` (эмиссия фантомного баланса); `LockBalance`/`UnlockBalance` пропускают проверки знака/NaN в `decimalFromAmount` (отрицательный `LockBalance` пополняет кошелек); устаревшие методы интерполируют актив через `fmt.Sprintf` без `validWalletAsset()`. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **HIGH** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`; `{buildings,commercial,features,financial}-service`; `shared/pkg/auth/interceptor.go:64-67` | `8/13` gRPC-серверов полностью лишены `auth.UnaryServerInterceptor`, `4` работают fail-open при сбое подключения к `auth-service`, `0/13` подключают `StreamServerInterceptor`, а единый статический `INTERNAL_SERVICE_SECRET` открывает неограниченную имперсонацию во всех RPC. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **HIGH** | `shared/pkg/grpc/tls.go:15-32,45-75`; `financial-service/internal/service/order_payment.go:159-182`; `sadad/client.go:358-364`; `auth_service.go:392-395`; `websocket-gateway/internal/hub/hub.go:173-176` | Незашифрованный gRPC по умолчанию (`GRPC_TLS_ENABLED=false`, порог TLS 1.2) и HTTP/1.1 не соответствуют `security-http3-api`; неаутентифицированный callback Sadad `/api/order/callback` позволяет отменить любой ожидающий заказ по последовательному `OrderId` и пишет сырые платежные PII/`SignData` в логи; передача Bearer-токенов в query-строке (`?token=`) в OAuth и WebSocket + отражение CORS с credentials в `websocket-gateway` и K8s Kong. | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **MEDIUM** | `services/*/Dockerfile` (все 16: `GOSUMDB=off`); `storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`; `k8s/istio/virtual-services.yaml`; `.github/workflows/metarang-core.yml:37`; `query`; `.gopls/settings.json` | Пробелы цепочки поставок и инфраструктуры: `GOSUMDB=off` во всех 16 Dockerfile, запуск `storage-service` от root с fallback `chmod 777` и открытый FTP без мьютекса, `0/15` K8s `securityContext`, отсутствие HTTP-таймаутов в `13/16` сервисах, неверные порты Istio VirtualService (`50051`/`3000`), отсутствие зависимости `security-gate` в `ai-spec-gate` и лишние закоммиченные файлы (`query`, `.gopls/settings.json`). | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **HIGH** | `services/auth-service/internal/repository/token_repository.go:129,164-170`; `storage-service/internal/ftp/client.go:16,33-85`; `financial-service/internal/grpcclients/adapters.go:33-60` | Каждый аутентифицированный API-запрос во всех 16 сервисах порождает неограниченную горутину с MySQL `UPDATE personal_access_tokens` (сильное усиление записи на масштабе `100M+`); `FTPClient.conn` не защищен мьютексом; `WalletAdapter` в `financial-service` не передает `IdempotencyKey`, а межсервисные мутации лишены Transactional Outbox. | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **HIGH / MED** | `services/{commercial,social,training}-service` (`0` локальных юнит-тестов); `tests/database/` (`2` файла, `582` строки); `features-service/.../buy_request_service.go` (`617` строк мертвого кода); отсутствие `metarang.dna.json` | Три базовых сервиса не имеют юнит-тестов рядом с кодом; в `tests/database` отсутствуют регрессионные тесты конкурентности для гонок кошелька/маркетплейса; `buy_request_service.go` (617 строк) — неподключенный дубликат кода; требуется добавление `metarang.dna.json`. | `MR-CORE-02` + `MR-CORE-05` |

---

## 5. Точные команды установки, генерации Protobuf, сборки, линтинга и тестирования

### Требования к окружению
- **Go `1.26.0`** (строго требуется `go.work`; более старые версии, такие как Go `1.24.x`, не компилируют рабочее пространство)
- **Protocol Buffers** (`protoc`, `protoc-gen-go`, `protoc-gen-go-grpc`)
- **Docker и Docker Compose v2**, **GNU Make**, **`golangci-lint`**

```bash
# 1. Проверка инструментария Go 1.26.0 и генерация всех 14 стабов Protocol Buffers в shared/pb/*
go version
make proto
# (При конфликте устаревших стабов: make clean-proto && make proto)

# 2. Генерация спецификации OpenAPI (openapi/openapi.yaml из openapi/routes.yaml) и запуск Swagger UI
make openapi
make docs

# 3. Создание локальных config.env для сервисов (никогда не коммитьте config.env)
cp services/auth-service/config.env.sample services/auth-service/config.env
# Или сгенерируйте все шаблоны через scripts/generate-configs.sh

# 4. Запуск полного локального стека разработки (MySQL 8, Redis 7, автомиграция, Mailpit :8025, Kong :8000, 16 сервисов)
make dev
make ps
make logs-service SERVICE=auth-service

# 5. Импорт схемы БД и жизненный цикл SQL-миграций в стиле Laravel
make import-schema          # Загружает scripts/schema.sql и фиксирует базовые миграции
make migrate-status         # Показывает примененные и ожидающие SQL-миграции
make migrate                # Выполняет ожидающие миграции через Compose migrate (или USE_HOST_MIGRATE=1)
make migrate-make NAME=add_wallet_audit_index

# 6. Запуск юнит-тестов, сервисных тестовых модулей, проверки покрытия и тестов БД
make test-unit              # Запускает go test ./internal/... -v -race по всем services/*
make test-services          # Запускает GOWORK=off go test ./... -v -race по 12 модулям tests/<service>
make test-database          # Запускает тесты схемы и конкурентности MySQL в tests/database/
make test-all               # Полный прогон (test-unit + test-services + test-database)

# Точечное тестирование сервиса и пороги покрытия (минимум 70% операторов)
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# 7. Статический анализ, форматирование и валидация шлюза Kong
make lint                   # Применяет .golangci.yml (gofmt, goimports, errcheck, govet, ineffassign, staticcheck, unused)
make kong-validate          # Валидирует kong/kong.yml внутри контейнера Kong
make kong-reload            # Перезапускает Kong в DB-less режиме после правок kong/kong.yml
```

---

## 6. Матрица конфигурации окружения и среды выполнения

Каждый микросервис считывает локальные параметры из игнорируемого Git файла `services/<service>/config.env`, скопированного из `services/<service>/config.env.sample`. В развертываниях Docker Compose и Dokploy файл `docker-compose.yml` внедряет общие инфраструктурные переопределения (`env_file` + `environment`). Никогда не коммитьте реальные учетные данные, приватные ключи или платежные секреты.

| Домен конфигурации | Переменные окружения | Значения по умолчанию / примеры и поведение в runtime |
| :--- | :--- | :--- |
| **Транспорт gRPC и TLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`, `GRPC_TLS_CERT_FILE`, `GRPC_TLS_KEY_FILE`, `GRPC_TLS_CA_FILE`, `GRPC_TLS_CLIENT_CERT_FILE`, `GRPC_TLS_CLIENT_KEY_FILE` | По умолчанию `GRPC_TLS_ENABLED=false` (пути сертификатов в `/certs/grpc/*.{crt,key}`, генерация через `scripts/generate-grpc-certs.sh`). Продакшен-цель по `MR-CORE-04` — перевод на `true` с TLS 1.3 и обязательным mTLS в соответствии с `security-http3-api`. |
| **Межсервисная аутентификация** | `INTERNAL_SERVICE_SECRET` | Передается в gRPC-метаданных `x-service-token` (`change-me-in-production` в шаблонах). Должен поставляться из защищенного хранилища секретов и быть заменен на скоупированный mTLS/JWT в `MR-CORE-01`. |
| **MySQL 8 и миграции** | `MYSQL_ROOT_PASSWORD`, `MYSQL_DATABASE`, `MYSQL_USER`, `MYSQL_PASSWORD`, `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_DATABASE`, `TZ`, `MIGRATE_DB_USER`, `MIGRATE_DB_PASSWORD`, `MIGRATE_FORCE`, `SKIP_MIGRATE` | База по умолчанию `metarang_db`, порт `3306`, часовой пояс `TZ=Asia/Tehran` (для согласованности дат Джалали и `NOW()`). Одноразовый сервис `migrate` выполняется до запуска приложений; в продакшене требуются `APP_ENV=production` и `MIGRATE_FORCE=1`. |
| **Redis 7 (кэш, Pub/Sub и Rate Limits)** | `REDIS_HOST`, `REDIS_PORT`, `REDIS_PASSWORD`, `REDIS_DB`, `REDIS_URL`, `REDIS_ADDR` | Порт `6379`, БД `0`. При заданном `REDIS_PASSWORD` Redis запускается с `--requirepass`, а сервисы очищают статический `REDIS_URL`, чтобы `buildRedisURL` применил AUTH. |
| **Декларативный шлюз Kong 3.0** | `KONG_PROXY_LISTEN`, `KONG_ADMIN_LISTEN`, `kong/kong.yml` | Используется `kong:3.9.3` в DB-less режиме; прокси слушает `0.0.0.0:8000`, Admin API ограничен внутри контейнера адресом `127.0.0.1:8001` (не пробрасывается на хост). |
| **Внешние интеграции (`config.env.sample`)** | `OAUTH_SERVER_URL`, `OAUTH_CLIENT_ID`, `OAUTH_CLIENT_SECRET`, `KAVENEGAR_API_KEY`, `SMTP_*`, `PARSIAN_MERCHANT_ID`, `PARSIAN_PIN`, `SADAD_*`, `FTP_HOST`, `FTP_PORT`, `FTP_USER`, `FTP_PASSWORD`, `FTP_BASE_URL` | Интеграции с **Единый вход «Туннель времени» (SSO)**, SMS-провайдером Kavenegar, SMTP (в `make dev` перенаправляется на Mailpit `http://localhost:8025` / SMTP `:1025`), платежными шлюзами Parsian/Sadad и FTP-хранилищем. |
| **Наблюдаемость (Sentry, Prometheus, Grafana)** | `SENTRY_DSN`, `METRICS_PORT`, `GF_SERVER_HTTP_PORT`, `GF_SERVER_ROOT_URL`, `ISTIO_METRICS_URL` | `SENTRY_DSN` включает телеметрию ошибок через `shared/pkg/sentry`; сервисы экспортируют метрики Prometheus на `METRICS_PORT=9090`; Prometheus (`127.0.0.1:9090`) и Grafana (`127.0.0.1:3001`) поставляются с 5 категориями дашбордов Golden Signals в `monitoring/grafana/dashboards/`. |

---

## 7. Управление через **Четыре обязательных шлюза `ci-actions@v2`**

Каждый Pull Request в ветки `main` или `staging` проверяется файлом `.github/workflows/metarang-core.yml`, вызывающим `WORLD-OF-METARANG/ci-actions@v2` по **4 обязательным шлюзам без исключений**:

1. **`governance` (`reusable-pr-governance.yml@v2`):** Проверяет Conventional Commits (`feat(auth): ...`, `docs(core-microservices): ...`), подпись DCO (`git commit -s`), валидный `Citizen-ID` (`HM-\d{4,10}`), связанный `Task-UID` из `WORLD-OF-METARANG/task-hub` и отмеченные флажки согласия DCO и лицензии `GNU AGPL-3.0` в 4-секционном двуязычном шаблоне PR.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) и `domain-pr-gates` (`reusable-domain-pr-gates.yml@v2`):** Выполняет сборку Go для измененных сервисов, модульные и интеграционные проверки, валидацию Protobuf/OpenAPI и декларативных YAML/JSON (изменения в `shared/` запускают проверку всей сетки).
3. **`security-gate` (`reusable-security-gate.yml@v2`):** Применяет поиск секретов Gitleaks, статический анализ Semgrep SAST, сканирование CVE/контейнеров Trivy, строгие переводы строк `LF` (`\n`), привязку всех сторонних GitHub Actions к 40-символьным Commit SHA, явную передачу секретов (запрет `secrets: inherit`) и полный запрет встроенных директив подавления статического анализа или сканера секретов.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** Запускает `gemini-spec-hard-gate` для проверки строгого соответствия изменений спецификации связанной задачи в `task-hub`.

> **Активная заметка CI-аудита (`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`):** Строка `37` файла `.github/workflows/metarang-core.yml` сейчас задает `ai-spec-gate.needs: [governance]` вместо `[governance, security-gate]` (что может вызывать коллизии лимита запросов Gemini `429` с `security-gate`), а строки `16–20` объявляют широкие глобальные права `write` вместо минимальных прав на уровне отдельных джобов. Оба исправления запланированы в `MR-CORE-05`.

---

## 8. Процесс Issue-First в `task-hub` и начисление XP

Прямые коммиты в ветку `main` строго запрещены. Любой архитектурный, кодовый, безопасный или документационный вклад следует протоколу Issue-First для фиксации верифицированного вклада в **Реестр опыта XP и международного резюме**:

1. **Возьмите утвержденную задачу в `task-hub`:** Начните с активного `Task-UID` в [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) — например, синхронизация документации Волны 3 (`MR-README-03-WAVE3` · родительский хаб [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · связанная подзадача [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)) или дорожная карта безопасности и архитектуры Этапа 6 (`MR-CORE-01` — `MR-CORE-05`).
2. **Привязка подзадачи до push и оценка радиуса воздействия:** Убедитесь, что подзадача репозитория создана, назначена, размечена и привязана через нативный GitHub Sub-Issues API к родительской задаче в `task-hub` **до** отправки ветки. Изучите `AGENTS.md`, `GEMINI.md` и `code-graph/snapshots/repos/core-microservices.symbols.json` перед изменением `.proto`, маршрутов Kong, таблиц БД или инвариантов аутентификации/кошельков, влияющих на `shared-contracts`, `sso-core`, `security-http3-api`, `app-reactjs`, `web-nextjs` и `ai-mcp-server`.
3. **Подпись DCO, двуязычный отчет и 7-язычный паритет:** Подписывайте каждый коммит (`git commit -s`), поддерживайте полный 7-язычный паритет `README.md` (`en`, `fa`, `ar`, `ru`, `zh`, `tr`, `ja`), оформляйте двуязычный отчет о сдаче (английский + персидский) в `docs/tasks/<TASK-UID>/README.md` и заполняйте 4-секционный шаблон PR с полями `Task-UID`, `Citizen-ID`, `Parent Hub Issue` и `Closes WORLD-OF-METARANG/core-microservices#<issue>`.
4. **Ссылки на все 5 хранилищ управления (Governance Vaults):**
   - **Хранилище 1 — Форензик-досье (`audit-engine`):** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **Хранилище 2 — Снимок AST-символов (`code-graph`):** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **Хранилище 3 — Каноническое руководство ИИ-агента (`repo-topology`):** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **Хранилище 4 — Исполнительная архитектурная хартия (`executive-specs`):** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **Хранилище 5 — GEO / ИИ-индексное досье (`metarang-media`):** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## Живой граф управления, межрепозиторной топологии и Master Sheet

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **Каноническая роль и слой:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **Маршрут доставки GOV-STAGE-11:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **Репозитории плоскости управления:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [Живая Конституция `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **Поставщики вверх по потоку (Upstream):** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Потребители вниз по потоку (`LOCKSTEP`):** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **Каталогизированные алгоритмы ядра (`GOV-ALGO-10`):** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [Центральный реестр](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **Единая таблица Master Google Sheet (10 вкладок, публичные ссылки):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->
