<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div dir="rtl" lang="ar-SA" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="ar-SA" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**اللغات الرسمية (٧/٧):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)
> **الدور المعماري (`backend-distributed` · `REPO-019`):** العمود الفقري الدستوري من المستوى الصفري (Tier-0) للخدمات المصغّرة بلغة Go 1.26.0 في منظومة **عالم متارنغ (ميتافيرس الألوان)** (`go.work`: ١٦ خدمة قابلة للنشر المستقل + وحدة `shared/`)، يوحّد ١٤ عقداً أساسياً من Protocol Buffers، والتوجيه التصريحي عبر بوابة Kong 3.0، والبث اللحظي عبر Socket.IO v4، وسجلات المعاملات في MySQL 8، وRedis 7، وتنسيق Kubernetes/Istio.
<!-- METARANG-7LANG-HEADER-END -->

# `WORLD-OF-METARANG / core-microservices` (`REPO-019`)

**العمود الفقري الدستوري للخدمات المصغّرة بلغة Go من المستوى الصفري (Tier-0)** في منظومة **عالم متارنغ (ميتافيرس الألوان)** مفتوحة المصدر ذات الـ ٤٠ مستودعاً (`GNU AGPL-3.0`)، والمصمّم كمساحة عمل متعددة الوحدات بلغة Go **1.26.0** (`go.work`) لتشغيل الهوية، وأسواق الأراضي الافتراضية، ودفاتر المحافظ التجارية، وبناء المباني ثلاثية الأبعاد، وتقدّم مستويات المواطنين، والسلالات العائلية، والمدفوعات، والإشعارات، والتخزين، وتدفق الأحداث اللحظي لأكثر من `100M+` مواطن عالمي.

> **تصحيح الترخيص الدستوري والوثائق القديمة:** هذا المستودع مرخّص رسمياً بموجب **`GNU AGPL-3.0`** (`AGPL-3.0-only`، كما هو موثّق في ملف [`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE)). وقد احتوى ملف `README.md` القديم خطأً على عبارة `"Proprietary - metarang Platform"`، كما أغفل ثلاث خدمات نشطة (`buildings-service` و`social-service` و`health-check-service`) وأشار إلى متطلبات قديمة `Go 1.21+` بدلاً من سلسلة أدوات `go.work` النشطة **`Go 1.26.0`**. جرى التحقق من جميع المقاييس والمنافذ والعقود والنتائج أدناه مباشرةً على الالتزام المرجعي `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` (`AUDIT-v2026.12.19-R3`).

---

## ١. الدور المعماري وتصنيف الحوكمة رباعي الأبعاد (4D Taxonomy)

ينفّذ مستودع **`WORLD-OF-METARANG/core-microservices`** (`REPO-019`) طبقات المعاملات والنطاق والزمن الحقيقي الخلفية لمنصة متارنغ. تُحكم العقود الصاعدة في `WORLD-OF-METARANG/shared-contracts`، ويتكامل توحيد الهوية مع **بوابة الدخول الموحد نفق الزمن (SSO)** (`WORLD-OF-METARANG/sso-core`)، ويتجه أمان طبقة النقل نحو الامتثال مع `WORLD-OF-METARANG/security-http3-api`، بينما تستهلك تطبيقات العملاء (`app-reactjs`، `web-nextjs`، `admin-panel`، `ai-mcp-server`) الحافة العامة عبر Kong 3.0 و`websocket-gateway`.

| بُعد الحوكمة | القيمة الموثّقة من الشيفرة المصدرية | مصدر الأدلة الرسمي |
| :--- | :--- | :--- |
| **معرّف المستودع ومساحة العمل** | `REPO-019` · `WORLD-OF-METARANG/core-microservices` (`go.work`: ١٦ خدمة + `shared`، الإصدار `go1.26.0`) | `go.work`، `audit-engine/catalog/index-40-repos.json` |
| **البُعد ١ — الفرع العلمي** | `backend-distributed` (الأنظمة الخلفية والموزّعة) | `audit-engine/catalog/index-40-repos.json` |
| **البُعد ٢ — مستوى التنفيذ (Plane)** | `Backend-Go-Laravel` (`go-grpc-rest-kong-istio-mesh`) | `audit-engine/catalog/index-40-repos.json` |
| **البُعد ٣ — مستوى الأهمية (Tier)** | `Tier-0-Constitutional` (دستوري من المستوى الصفري) | `audit-engine/catalog/index-40-repos.json` |
| **البُعد ٤ — إصدار التدقيق والجاهزية** | `AUDIT-v2026.12.19-R3` · درجة الجاهزية **`95%`** | خزنة التدقيق الجنائي `audit-engine` (`stage6-backend`) |
| **بصمة الالتزام المرجعي (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **الترخيص وملكية الشيفرة** | **`GNU AGPL-3.0`** (`AGPL-3.0-only`، يصحّح صراحةً ادعاء `'Proprietary'` الخاطئ في README القديم) · المالك العام `@hosseinqadiri` | `LICENSE`، `.github/CODEOWNERS` |
| **حجم قاعدة الشيفرة** | **`1,335`** ملفاً متعقّباً (`0` ملفات `.pyc`) · **`169,896`** سطر شيفرة غير اختبارية (`265,664` إجمالي أسطر الشيفرة عبر `645` وحدة غير اختبارية) | فحص Git وAST المباشر |
| **سطح واجهة البرمجة العامة** | **`3,773`** رمزاً مفهرساً عبر **`645`** وحدة مصدر وسير عمل (`14` عقد `.proto`، `148` مسار OpenAPI و`193` عملية) | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **حزمة الاختبارات الآلية** | **`504`** ملف اختبار (`95,768` سطر اختبار، **`2,388`** دالة اختبار رئيسية `Test*`/`Benchmark*`/`Fuzz*` ونحو `1,305` اختبار فرعي `t.Run`)؛ تتطلب سلسلة أدوات Go `1.26.0` | فحص حزمة الاختبارات (`services/*` و`tests/*`) |
| **أقران القفل الذرّي (`Atomic-Lock Peers`)** | `shared-contracts`، `sso-core`، `security-http3-api`، `ai-mcp-server`، `app-reactjs`، `web-nextjs`، `ci-actions` | شبكة الاعتماديات العابرة للمستودعات |
| **مجموعة العمل المرتبطة في Bale** | `repo:core-microservices` (`team_chat_id: 5703121948`) | `github-bale-router/kv-seed.json` |

---

## ٢. المعمارية العابرة للمستودعات وطوبولوجيا التنفيذ

تنتهي جميع حركة مرور HTTP/REST العامة عند **بوابة الحافة التصريحية Kong 3.0** (`kong/kong.yml` بـ ١٤ خدمة و١٦ كتلة توجيه مدعومة بتحديد المعدل عبر Redis)، بينما تتدفق التحديثات اللحظية عبر **Socket.IO v4** (`websocket-gateway :3002`) المدعوم بـ Redis Pub/Sub. وتعمل الاتصالات الداخلية بين الخدمات حصرياً عبر **gRPC** باستخدام الوحدات المولّدة في `shared/pb/*`، وتُحفظ البيانات في مخطط **MySQL 8** مشترك (`scripts/schema.sql` مع ترحيلات SQL مرتّبة بنمط Laravel).

### ٢.١ مخطط الطوبولوجيا العابرة للمستودعات ونطاق التأثير

```mermaid
flowchart LR
    subgraph Edge["حافة الدخول العامة والبث اللحظي"]
        KONG["بوابة Kong 3.0 (kong/kong.yml)\n14 خدمة · 16 كتلة توجيه · Redis RL"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 خدمة مصغّرة بلغة Go (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\nالرموز · التحقق KYC · ربط المحفظة"]
        COMM["commercial-service (50052 / 8067)\nدفتر المحفظة · الأصول المقفلة · الأسعار"]
        FIN["financial-service (50062 / 8065)\nطلبات المتجر · بوابات سداد / بارسيان"]
        FEAT["features-service (50053 / 8062)\nملكية الأراضي · السوق · الأرباح"]
        STOR["storage-service (50060 / 8059)\nرفع مجزّأ · تخزين محلي / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["الاستمرارية والعقود العابرة للمستودعات"]
        MYSQL["مخطط MySQL 8 المشترك\n(scripts/schema.sql)"]
        REDIS["Redis 7\nالتخزين المؤقت · Pub/Sub · تحديد المعدل"]
        SC["shared-contracts\n14 عقد Proto أساسي (تطابق 100%)\nauth_bridge.proto (تنفيذ 0%)"]
        H3["security-http3-api\nهدف QUIC/h3 + TLS 1.3 mTLS"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "خط أساس العقود" .-> CoreMesh
    H3 -. "فجوة سياسة mTLS/h3" .-> KONG
```

### ٢.٢ تسلسل التنفيذ التشغيلي (شراء أرض افتراضية وتسوية المحفظة الذرية)

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as عميل المواطن (app-reactjs / web-nextjs)
    participant Kong as بوابة الحافة Kong 3.0 (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (رمز Bearer)
    Kong->>Feat: تمرير طلب HTTP/1.1
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: البحث ببصمة SHA-256 + تحديث غير متزامن last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: قفل UserID المرتّب + wallet_mutation_operations + خصم/إيداع
    Comm-->>Feat: تمت التسوية بنجاح
    Feat->>DB: تحديث الملكية + COMMIT (بدون Transactional Outbox)
    Feat->>DB: نشر حدث Redis feature-status
    Feat-->>Citizen: 200 OK تم نقل ملكية العقار الافتراضي
```

---

## ٣. تشريح الشيفرة المصدرية، الدليل الكامل للخدمات الـ ١٦ والرموز المصدّرة

تلتزم كل خدمة بتدفق اعتماديات طبقي صارم: `transport handler (gRPC و/أو HTTP) -> service (قواعد الأعمال) -> repository (الاستمرارية والمحوّلات الخارجية)`. وتقتصر الاتصالات بين الخدمات على عملاء gRPC والوحدات المولّدة في `shared/pb/` دون استيراد مباشر لحزم `internal` من خدمات أخرى.

### ٣.١ الدليل الكامل للخدمات الـ ١٦ وخريطة المنافذ (`go.work`)

| # | مسار الخدمة | منفذ gRPC | منفذ HTTP / WS | منفذ القياسات | المسؤولية النطاقية الأساسية والمكوّنات الرئيسية |
| :---: | :--- | :---: | :---: | :---: | :--- |
| ١ | `services/auth-service` | `50051` | `8066` | `9090` | الهوية، استدعاء OAuth/SSO، رموز Bearer، التحقق KYC، تأكيد تغيير الهاتف، ربط المحفظة وأمان الحساب (`AuthService`، `UserRepository`، `TokenRepository`). |
| ٢ | `services/commercial-service` | `50052` | `8067` | `9090` | المحافظ متعددة العملات، التسوية الذرية لشراء الأراضي (`SettleFeaturePurchase`)، الأصول المقفلة (`LockBalance`/`UnlockBalance`)، الإحالات وأسعار الصرف. |
| ٣ | `services/features-service` | `50053` | `8062` | `9090` | الأراضي الافتراضية (`features`)، طلبات الشراء والبيع في السوق، فترات السماح، الأرباح الساعية وتسعير RGB (`FeatureService`، `MarketplaceService`، `HTTPFeaturesHandler`). |
| ٤ | `services/levels-service` | `50054` | `8061` | `9090` | تقدّم مستويات المواطنين، عتبات النقاط، جوائز وأحجار المستوى، الأنشطة والتحديات (`LevelRepository`). |
| ٥ | `services/dynasty-service` | `50055` | `8068` | `9090` | السلالات العائلية للمواطنين، شجرة العائلة، طلبات الانضمام وربط أراضي السلالة (`HTTPDynastyHandler`، `JoinRequestService`). |
| ٦ | `services/support-service` | `50056` | `8070` | `9090` | تذاكر الدعم، بلاغات المخالفات، ملاحظات الإشراف، أحداث المستخدم ومرفقات الملفات (`HTTPSupportHandler`). |
| ٧ | `services/training-service` | `50057` | `8069` | `9090` | الدروس المرئية، التصنيفات، التعليقات، البحث وتفاعلات التعلم (`HTTPTrainingHandler`). |
| ٨ | `services/notifications-service` | `50058` | `8063` | `9090` | إشعارات متعددة القنوات داخل التطبيق، رسائل SMS عبر Kavenegar وإرسال البريد الإلكتروني عبر SMTP / Mailpit. |
| ٩ | `services/calendar-service` | `50059` | `8060` | `9090` | أحداث تقويم المنصة، جدولة التاريخ الجلالي وتفاعلات المواطنين مع الأحداث. |
| ١٠ | `services/storage-service` | `50060` | `8059` | `9090` | رفع الملفات المجزّأ، تقديم المسار المحلي `/uploads/` ومزامنة الأصول عبر FTP (`ChunkManager`، `FTPClient`). *(ملاحظة: القيمة الاحتياطية في `main.go` هي `50059` عند غياب `GRPC_PORT`؛ بينما يربط Compose و`config.env.sample` المنفذ `50060`.)* |
| ١١ | `services/social-service` | `50061` | `8064` | `9090` | الملفات الاجتماعية، علاقات المتابعة، خلاصات النشاط وتحديات المجتمع. |
| ١٢ | `services/financial-service` | `50062` | `8065` | `9090` | طلبات المتجر، الدفع والاستدعاء العكسي لبوابتي Parsian وSadad وسجل المعاملات المالية (`OrderPaymentService`، `SadadClient`، `WalletAdapter`). |
| ١٣ | `services/buildings-service` | `50063` | `8072` | `9090` | نماذج المباني ثلاثية الأبعاد، حزم البناء، حساب قطر الفقاعة، إعدادات الدخول والقسائم (`BuildingRepository`، `BuildingService`، `BuildingEntryService`، `HTTPBuildingsHandler`). |
| ١٤ | `services/sitemap-generator-service` | — | `8071` | `9090` | توليد خرائط الموقع XML دورياً (كل ٣ ساعات إلى `/opt/metarang/sitemaps`) ونقطة فحص صحة HTTP (`SitemapService`، `GenerateAll`، `StartScheduler`). |
| ١٥ | `services/websocket-gateway` | — | `3002` | — | بوابة حافة لحظية Socket.IO v4 / WebSocket مرتبطة بـ Redis Pub/Sub وتحقق `auth-service` (`Hub`). |
| ١٦ | `services/health-check-service` | — | `8090` | `8090` | مجمّع قياسات الصحة على مستوى الشبكة لمراقبة جميع الخدمات وMySQL وRedis والذاكرة المؤقتة والواجهات الخارجية وIstio (`/live`، `ServiceStatus`، `HealthResponse`). |

### ٣.٢ مجلدات مساحة العمل المشتركة والاختبار والبوابة والتنسيق

| المسار | الحجم والمحتوى | الغرض التشغيلي |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/` (`14` ملف `.proto`)، `shared/pb/` (`27` ملف Stub مولّد)، `shared/pkg/` (`12` حزمة قابلة لإعادة الاستخدام: `auth`، `db`، `grpc`، `helpers`، `i18n`، `jalali`، `logger`، `metrics`، `migrate`، `period`، `sentry`، `unseenevents`)، `shared/cmd/migrate/` | وحدة Go مشتركة مرتبطة عبر `go.work`؛ تضم Stubs لـ gRPC، أدوات قاعدة البيانات وTLS، التقويم الجلالي، التوطين (`fa`/`en`)، قياسات Prometheus، Sentry ومنفّذ ترحيلات SQL. |
| **`tests/`** | `15` وحدة اختبار مخصّصة للخدمات + `tests/database/` (مجموعة اختبارات مخطط وتزامن MySQL) | حزم اختبارات تكامل ومستودعات مستقلة تُشغّل مع `GOWORK=off`. وبالجمع مع ملفات `*_test.go` داخل `services/*` تبلغ التغطية **`504` ملف اختبار / `2,388` دالة اختبار / `95,768` سطر اختبار**. |
| **`kong/`** | `kong/kong.yml` (`674` سطراً) | إعداد Kong 3.0 التصريحي بلا قاعدة بيانات لتوجيه `14` خدمة صاعدة (`13` خدمة أساسية + `swagger-ui`) عبر `16` كتلة توجيه على منفذ الوكيل `:8000` (واجهة الإدارة الداخلية `:8001`). |
| **`k8s/`** | `15` مجلد نشر للخدمات + `k8s/kong/`، `k8s/istio/`، `k8s/monitoring/`، `mysql-statefulset.yaml`، `redis-deployment.yaml`، `shared-config.yaml` | ملفات Kubernetes وIstio (نشر `sitemap-generator-service` قيد الإضافة في `MR-CORE-04`؛ انظر ملاحظات التدقيق حول انحراف منافذ Istio وتقوية `securityContext`). |
| **`openapi/` و`scripts/`** | `openapi/openapi.yaml` (`7,946` سطراً، `148` مساراً، `193` عملية)، `openapi/routes.yaml` (`2,358` سطراً)، `scripts/schema.sql` (`2,476` سطراً)، `scripts/migrations/`، `scripts/gen-openapi/`، `scripts/generate-grpc-certs.sh` | مولّد وثائق OpenAPI، واجهة Swagger UI (`:8081` مباشر / `:8000/` عبر Kong)، مخطط MySQL 8 القياسي، الترحيلات المرتّبة ونصوص توليد شهادات TLS لـ gRPC. |
| **`monitoring/`** | `monitoring/prometheus/` (`prometheus.yml`، `alerting_rules.yml`، `recording_rules.yml`)، `monitoring/grafana/` (`5` مجلدات لوحات قياس: overview، services، infrastructure، dependencies، api-gateway) | رصد الإشارات الذهبية الكامل (`Prometheus :9090` و`Grafana :3001`). |

### ٣.٣ الوحدات الإنتاجية الرئيسية والرموز المصدّرة (`3,773` رمزاً مفهرساً)

يستعرض الجدول أدناه أبرز وحدات Go المكتوبة يدوياً وعقود `.proto` المفهرسة في `code-graph/snapshots/repos/core-microservices.symbols.json` (لا يجوز تعديل الملفات المولّدة آلياً تحت `shared/pb/*` مثل `auth.pb.go` [9,447 سطراً] و`features.pb.go` [8,961 سطراً] بل يُعاد توليدها عبر `make proto`):

| مسار ملف المصدر | عدد الأسطر | النوع | الرموز المصدّرة الرئيسية |
| :--- | :---: | :---: | :--- |
| `services/features-service/internal/service/marketplace_service.go` | `1,524` | `go` | `MarketplaceService`، `NewMarketplaceService`، `BuyFeature`، `SendBuyRequest`، `AcceptBuyRequest`، `CreateSellRequest`، `DeleteSellRequest`، `RequestGracePeriod` |
| `services/health-check-service/main.go` | `1,287` | `go` | `ServiceStatus`، `DependencyHealth`، `DBConnectionStatus`، `CacheMetrics`، `ExternalAPIStatus`، `ThirdPartyService`، `ServiceUptime`، `HealthResponse` |
| `services/support-service/internal/handler/http_support_handler.go` | `1,168` | `go` | `HTTPSupportHandler`، `NewHTTPSupportHandler`، `RegisterHTTPRoutes`، `StartHTTPServer`، `ListTickets`، `CreateTicket`، `AddTicketResponse`، `CreateReport` |
| `services/training-service/internal/handler/http_training_handler.go` | `1,081` | `go` | `HTTPTrainingHandler`، `NewHTTPTrainingHandler`، `RegisterHTTPRoutes`، `StartHTTPServer`، `GetVideos`، `GetVideo`، `SearchVideos`، `AddInteraction`، `GetCategories` |
| `shared/proto/auth.proto` | `997` | `proto` | `AuthService`، `Register`، `Redirect`، `Callback`، `GetMe`، `Logout`، `ValidateToken`، `RequestAccountSecurity`، `VerifyAccountSecurity`، `VerifyMobileChange` |
| `services/features-service/internal/handler/http_features_handler.go` | `984` | `go` | `HTTPFeaturesHandler`، `NewHTTPFeaturesHandler`، `SearchFeatures`، `ListFeatures`، `GetFeature`، `HandleFeaturesRoutes`، `BuyFeature`، `TradeHistory` |
| `services/buildings-service/internal/repository/building_repository.go` | `973` | `go` | `BuildingRepository`، `NewBuildingRepository`، `UpsertBuildingModel`، `FindBuildingModelByModelID`، `HasBuilding`، `CreateBuilding`، `UpdateBuilding`، `DeleteBuilding` |
| `shared/proto/features.proto` | `917` | `proto` | `FeatureService`، `ListFeatures`، `GetFeature`، `UpdateFeature`، `AddFeatureImages`، `GetMyFeatures`، `ListMyFeatures`، `GetFeatureTradeHistory` |
| `services/auth-service/internal/repository/user_repository.go` | `863` | `go` | `UserRepository`، `UserLevel`، `UserWithRelations`، `UserListLevel`، `LinkWalletResult`، `NewUserRepository`، `Create`، `FindByEmail`، `FindByID`، `UpdateLastSeen` |
| `services/dynasty-service/internal/handler/http_dynasty_handler.go` | `847` | `go` | `HTTPDynastyHandler`، `NewHTTPDynastyHandler`، `RegisterHTTPRoutes`، `StartHTTPServer`، `GetDynasty`، `CreateDynasty`، `GetFamily`، `SendJoinRequest`، `AcceptJoinRequest` |
| `services/buildings-service/internal/service/building_entry_service.go` | `842` | `go` | `BuildingEntryService`، `NewBuildingEntryService`، `SetConfig`، `GetConfig`، `CreateCoupon`، `ListCoupons`، `Enter`، `Exit` |
| `services/levels-service/internal/repository/level_repository.go` | `810` | `go` | `LevelRepository`، `LevelRepositoryInterface`، `NewLevelRepository`، `GetUserLatestLevel`، `GetLevelsBelowScore`، `GetNextLevel`، `GetLevelPrize`، `GetLevelGem` |
| `services/buildings-service/internal/service/building_service.go` | `742` | `go` | `BuildingService`، `NewBuildingService`، `SetCommercialClient`، `GetBuildPackage`، `BuildFeature`، `CalculateBubbleDiameter`، `ValidateBuildingInformation`، `DestroyBuilding` |
| `services/dynasty-service/internal/service/join_request_service.go` | `740` | `go` | `NotificationPort`، `JoinRequestService`، `NewJoinRequestService`، `SendJoinRequest`، `AcceptJoinRequest`، `RejectJoinRequest`، `DeleteJoinRequest`، `FormatRelationshipMessage` |
| `services/features-service/internal/service/feature_service.go` | `712` | `go` | `FeatureService`، `NewFeatureService`، `ListFeatures`، `GetFeature`، `UpdateFeature`، `AddFeatureImages`، `GetMyFeatures`، `RemoveMyFeatureImage` |
| `services/sitemap-generator-service/internal/service/sitemap_service.go` | `660` | `go` | `Repository`، `Writer`، `Config`، `SitemapService`، `NewSitemapService`، `WithLogger`، `GenerateAll`، `GenerateTarget`، `StartScheduler` |
| `services/auth-service/internal/service/auth_service.go` | `637` | `go` | `AuthService`، `CallbackResult`، `UserDetails`، `LevelInfo`، `NewAuthService`، `IsProductionEnv`، `Register`، `Redirect`، `Callback`، `GetMe` |
| `services/buildings-service/internal/handler/http_buildings_handler.go` | `636` | `go` | `HTTPBuildingsHandler`، `NewHTTPBuildingsHandler`، `SetEntry`، `HandleFeaturesBuildRoutes`، `BuildPackage`، `BuildFeature`، `ListCompletedBuildings`، `CreateEntryCoupon` |

---

## ٤. العقود، تطابق Protobuf، مواءمة `security-http3-api` ومصفوفة التدقيق الجنائي

### ٤.١ مصفوفة التحقق من العقود العابرة للمستودعات والنقل

يثبت التحقق الجنائي على الالتزام المرجعي `0e66b3540b94` مقابل `WORLD-OF-METARANG/shared-contracts` و`WORLD-OF-METARANG/sso-core` و`WORLD-OF-METARANG/security-http3-api` الحقائق التالية:

| ركيزة التحقق | المصدر القياسي الصاعد | الحالة الفعلية الموثّقة | حالة التوافق |
| :--- | :--- | :--- | :---: |
| **عقود `.proto` الأساسية (`14/14`)** | `shared-contracts/proto/core/*.proto` (`auth`، `calendar`، `commercial`، `commercial_rates`، `common`، `dynasty`، `features`، `financial`، `levels`، `notifications`، `social`، `storage`، `support`، `training`) | جميع ملفات `.proto` الـ **`14/14`** في `shared/proto/*.proto` **متطابقة بايت ببايت** مع `shared-contracts/proto/core/*.proto` (`0` انحراف). | **تطابق ١٠٠٪** |
| **مواصفة OpenAPI** | `shared-contracts/openapi/core-microservices/openapi.yaml` | ملف `openapi/openapi.yaml` (`7,946` سطراً، `148` مساراً، `193` عملية، OpenAPI `3.0.3`) **متطابق بايت ببايت** مع `shared-contracts` (المستهدف الترقية إلى OpenAPI `3.1`). | **تطابق ١٠٠٪** |
| **خدمة `CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto` (`VerifyAccessToken`، `IntrospectCitizenSession`، `CitizenIdentityRef`) | **تنفيذ `0%`:** لا يزال `auth.proto` يقدّم الخدمة القديمة `auth.AuthService.ValidateToken` التي تعيد `user_id` من رمز Sanctum مبهم دون فحص JWT عديم الحالة RS256/ES256 (`MR-CORE-04`). | **٠٪ (فجوة)** |
| **مواءمة mTLS وHTTP/3 (`security-http3-api v2.2.0`)** | `security-http3-api` (`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`: QUIC/`h3` عبر UDP 443، TLS 1.3، mTLS مزدوج، منع 0-RTT، فرض `Idempotency-Key`) | **غير ممتثل عبر الركائز الثلاث:** HTTP/1.1 نصي عبر TCP في جميع الخدمات الـ ١٦ وKong؛ افتراضياً `GRPC_TLS_ENABLED=false` (`insecure.NewCredentials()`) في `shared/pkg/grpc/tls.go:15-32`؛ حد أدنى TLS 1.2 عند التفعيل (`tls.go:47,73`)؛ تحقق اختياري من شهادة العميل وغياب فرض HTTP `Idempotency-Key` (`MR-CORE-04`). | **غير ممتثل** |
| **تغطية معترضات مصادقة gRPC** | `shared/pkg/auth/interceptor.go` | `8` من `13` خادم gRPC تفتقر كلياً إلى `auth.UnaryServerInterceptor`؛ `4` خدمات (`buildings`، `commercial`، `features`، `financial`) تفشل بوضع مفتوح (Fail-Open) عند تعذّر الاتصال بـ `auth-service`؛ `0/13` تسجّل `StreamServerInterceptor`؛ ومفتاح `INTERNAL_SERVICE_SECRET` ثابت وحيد يمنح انتحالاً غير مقيّد لكل RPC (`MR-CORE-01`). | **يتطلب تحصيناً** |
| **الأقفال المعاملاتية وOutbox** | معاملات ACID في MySQL 8 والتسوية الموزّعة | يوجد `11` موقع `SELECT ... FOR UPDATE` (تطابق قوي في `SettleFeaturePurchase`) مقابل `0` تطبيق لـ Transactional Outbox؛ كما تعمل `RejectBuyRequest` و`DeleteBuyRequest` و`handleLimitedFeature` و`buyFromRGB` بلا معاملات أو مفاتيح عدم تكرار (`MR-CORE-02`). | **جزئي** |
| **انحراف K8s / Istio / Kong** | `kong/kong.yml` مقابل `k8s/kong/kong-config.yaml` و`k8s/istio/virtual-services.yaml` | يحذف `k8s/kong/kong-config.yaml` عدد `7/13` خدمة أساسية ويضبط `origins: ['*']` مع `credentials: true`؛ ويوجّه `k8s/istio/virtual-services.yaml` عدد `7` خدمات خطأً إلى المنفذ `50051` و`websocket-gateway` إلى `3000`؛ وتخلو `0/15` من `securityContext` كما تفتقر `sitemap-generator-service` لملف نشر K8s (`MR-CORE-04`). | **انحراف مرصود** |

### ٤.٢ مقتطفات الاستخدام (التسوية عبر gRPC والتحقق من الحافة)

```go
// مثال: استدعاء SettleFeaturePurchase في commercial-service مع مفتاح IdempotencyKey حتمي
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// إرفاق بيانات الخدمة الداخلية (مجدولة للترحيل إلى هوية mTLS/JWT مقيدة ضمن MR-CORE-01 وMR-CORE-04)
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
# فحص خدمات gRPC الحية ونقاط الصحة المحلية عبر الحافة
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### ٤.٣ نتائج التدقيق الجنائي الشفافة للأمان والأداء والدين التقني (`AUDIT-v2026.12.19-R3`)

تم توثيق جميع النتائج القائمة مسبقاً في `origin/main` بشفافية كاملة وربطها بحزم عمل مرتّبة الأولوية في `WORLD-OF-METARANG/task-hub` دون أي تعديل على شيفرة الإنتاج خلال موجة التوثيق هذه:

| معرّف النتيجة | الخطورة | موقع الشيفرة | الملاحظة الجنائية الموثّقة | حزمة المعالجة |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **حرج (CRITICAL)** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`؛ `http_auth_account.go:225-255`؛ `kong/kong.yml:528`؛ `shared/pkg/helpers/id_generator.go:59-66` | توليد رموز وصول Bearer قابلة للتنبؤ عبر `math/rand` ببذرة `time.Now().UnixNano()` بدلاً من `crypto/rand`، مقترناً بتعريض `POST /api/auth/validate` علنياً بلا مصادقة عبر Kong كأداة تخمين حية للرموز؛ كما يستخدم `id_generator.go` مولّد `math/rand` غير التشفيري. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **حرج (CRITICAL)** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`؛ `chunk_manager.go:112-154,223-240`؛ `kong/kong.yml:160-191` | رفع ملفات عشوائية بلا مصادقة أو تحديد معدل على `POST /api/upload` مع `io.ReadAll(file)` غير المحدود، وغياب التحقق من نوع MIME أو البايتات السحرية والامتدادات، والاحتفاظ بامتدادات `.html`/`.svg`/`.js`، وتقديمها مضمّنة عبر `http.ServeFile` على `/uploads/` بلا `nosniff` أو `Content-Disposition: attachment` (ثغرة Stored XSS وهجوم استنزاف الذاكرة والقرص). | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **حرج (CRITICAL)** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | حالات سباق للاسترداد المزدوج والإنفاق المزدوج: تقوم `RejectBuyRequest` و`DeleteBuyRequest` بإيداع رصيد في محفظة المشتري عبر `AddBalance` دون معاملات قاعدة بيانات أو أقفال `FOR UPDATE` أو مفاتيح عدم تكرار قبل حذف `locked_assets`/`buy_requests`؛ كما تنفَّذ `handleLimitedFeature` و`buyFromRGB` بلا معاملات أو استرجاع عند الفشل. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **حرج (CRITICAL)** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`؛ `wallet_service.go:127-187` | تودع `UnlockBalance` الرصيد في المحفظة قبل `DELETE FROM locked_assets LIMIT 1` وتتجاهل `RowsAffected()` (سك أرصدة وهمية)؛ وتتخطى `LockBalance`/`UnlockBalance` فحوص الإشارة وNaN في `decimalFromAmount` (القفل السالب يضيف رصيداً)؛ كما تدمج طرق قديمة اسم الأصل عبر `fmt.Sprintf` دون `validWalletAsset()`. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **عالي (HIGH)** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`؛ `{buildings,commercial,features,financial}-service`؛ `shared/pkg/auth/interceptor.go:64-67` | تفتقر `8/13` خوادم gRPC إلى `auth.UnaryServerInterceptor` كلياً، وتفشل `4` بوضع مفتوح عند تعذّر الاتصال بـ `auth-service`، ولا ترفق `0/13` أي `StreamServerInterceptor`، ويمنح سر ثابت وحيد `INTERNAL_SERVICE_SECRET` انتحالاً مطلقاً لكل نداءات RPC. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **عالي (HIGH)** | `shared/pkg/grpc/tls.go:15-32,45-75`؛ `financial-service/internal/service/order_payment.go:159-182`؛ `sadad/client.go:358-364`؛ `auth_service.go:392-395`؛ `websocket-gateway/internal/hub/hub.go:173-176` | gRPC نصي افتراضياً (`GRPC_TLS_ENABLED=false`، حد TLS 1.2) وHTTP/1.1 غير ممتثل لـ `security-http3-api`؛ استدعاء Sadad `/api/order/callback` غير المصادق يسمح بإلغاء أي طلب معلق عبر `OrderId` تسلسلي ويسجّل بيانات دفع حساسة و`SignData` في السجلات؛ تمرير رموز Bearer في معاملات URL (`?token=`) في OAuth وWebSocket مع عكس CORS ببيانات اعتماد في `websocket-gateway` وKong في K8s. | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **متوسط (MEDIUM)** | `services/*/Dockerfile` (جميع الـ ١٦: `GOSUMDB=off`)؛ `storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`؛ `k8s/istio/virtual-services.yaml`؛ `.github/workflows/metarang-core.yml:37`؛ `query`؛ `.gopls/settings.json` | فجوات سلسلة التوريد والبنية: `GOSUMDB=off` في جميع ملفات Dockerfile الـ ١٦، تشغيل `storage-service` بصلاحيات root مع احتياطي `chmod 777` وFTP نصي بلا Mutex، غياب `securityContext` في `0/15` من K8s، غياب مهلات خادم HTTP في `13/16` خدمة، منافذ VirtualService خاطئة في Istio (`50051`/`3000`)، غياب اعتماد `security-gate` في `ai-spec-gate`، وملفات مهملة ملتزم بها (`query`، `.gopls/settings.json`). | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **عالي (HIGH)** | `services/auth-service/internal/repository/token_repository.go:129,164-170`؛ `storage-service/internal/ftp/client.go:16,33-85`؛ `financial-service/internal/grpcclients/adapters.go:33-60` | كل طلب API مصادق عبر الـ ١٦ خدمة يطلق goroutine غير مقيّد لتنفيذ `UPDATE personal_access_tokens` في MySQL (تضخيم كتابة حاد عند نطاق `100M+`)؛ يفتقر `FTPClient.conn` لمزامنة Mutex؛ ولا يمرّر `WalletAdapter` في `financial-service` مفتاح `IdempotencyKey` مع غياب Transactional Outbox للتعديلات العابرة للخدمات. | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **عالي / متوسط** | `services/{commercial,social,training}-service` (`0` اختبارات وحدة مجاورة)؛ `tests/database/` (`2` ملف، `582` سطراً)؛ `features-service/.../buy_request_service.go` (`617` سطراً ميتاً)؛ غياب `metarang.dna.json` | ثلاث خدمات أساسية تفتقر لاختبارات وحدة مجاورة؛ يفتقر `tests/database` لاختبارات تراجع التزامن لسباقات المحفظة والسوق؛ وملف `buy_request_service.go` (617 سطراً) شيفرة مكرّرة غير موصولة؛ وملف `metarang.dna.json` بانتظار الإنشاء. | `MR-CORE-02` + `MR-CORE-05` |

---

## ٥. الأوامر الدقيقة للتثبيت وتوليد Protobuf والبناء والتدقيق والاختبار

### المتطلبات المسبقة
- **Go الإصدار `1.26.0`** (مطلوب بصرامة في `go.work`؛ الإصدارات الأقدم مثل Go `1.24.x` لا تبني مساحة العمل)
- **Protocol Buffers** (`protoc`، `protoc-gen-go`، `protoc-gen-go-grpc`)
- **Docker وDocker Compose v2** و**GNU Make** و**`golangci-lint`**

```bash
# ١. التحقق من سلسلة أدوات Go 1.26.0 وتوليد جميع وحدات Protocol Buffers الـ ١٤ داخل shared/pb/*
go version
make proto
# (في حال تعارض الملفات القديمة: make clean-proto && make proto)

# ٢. توليد مواصفة OpenAPI (openapi/openapi.yaml من openapi/routes.yaml) وتشغيل Swagger UI
make openapi
make docs

# ٣. تهيئة ملفات config.env المحلية لكل خدمة (لا تلتزم بملف config.env أبداً)
cp services/auth-service/config.env.sample services/auth-service/config.env
# أو توليد جميع النماذج عبر scripts/generate-configs.sh

# ٤. تشغيل بيئة التطوير المحلية الكاملة (MySQL 8، Redis 7، الترحيل الآلي، Mailpit :8025، Kong :8000، و١٦ خدمة)
make dev
make ps
make logs-service SERVICE=auth-service

# ٥. استيراد مخطط قاعدة البيانات وإدارة دورة ترحيلات SQL بنمط Laravel
make import-schema          # تحميل scripts/schema.sql وضبط خط أساس الترحيلات
make migrate-status         # عرض الترحيلات المنفّذة مقابل المعلّقة
make migrate                # تنفيذ الترحيلات المعلّقة عبر وظيفة migrate في Compose (أو USE_HOST_MIGRATE=1)
make migrate-make NAME=add_wallet_audit_index

# ٦. تشغيل حزم اختبارات الوحدة والخدمات والتغطية وقاعدة البيانات
make test-unit              # تشغيل go test ./internal/... -v -race عبر جميع services/*
make test-services          # تشغيل GOWORK=off go test ./... -v -race عبر ١٢ وحدة اختبار في tests/<service>
make test-database          # تشغيل اختبارات المخطط والتزامن لـ MySQL في tests/database/
make test-all               # الحزمة الكاملة (test-unit + test-services + test-database)

# اختبارات خدمة محددة وبوابات التغطية (بحد أدنى ٧٠٪ للعبارات)
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# ٧. التحليل الثابت والتنسيق والتحقق من بوابة Kong
make lint                   # تطبيق .golangci.yml (gofmt، goimports، errcheck، govet، ineffassign، staticcheck، unused)
make kong-validate          # التحقق من kong/kong.yml داخل حاوية Kong
make kong-reload            # إعادة تشغيل Kong في وضع بلا قاعدة بيانات بعد تعديل kong/kong.yml
```

---

## ٦. مصفوفة إعدادات البيئة ووقت التشغيل

تحمّل كل خدمة مصغّرة إعداداتها المحلية من ملف `services/<service>/config.env` المتجاهل في Git والمنسوخ من `services/<service>/config.env.sample`. وفي عمليات نشر Docker Compose وDokploy، يحقن `docker-compose.yml` تجاوزات البنية التحتية المشتركة (`env_file` و`environment`). يُحظر تماماً إيداع بيانات اعتماد حقيقية أو مفاتيح خاصة أو أسرار دفع.

| نطاق الإعداد | متغيرات البيئة | القيمة الافتراضية / النموذجية والسلوك التشغيلي |
| :--- | :--- | :--- |
| **نقل gRPC وTLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`، `GRPC_TLS_CERT_FILE`، `GRPC_TLS_KEY_FILE`، `GRPC_TLS_CA_FILE`، `GRPC_TLS_CLIENT_CERT_FILE`، `GRPC_TLS_CLIENT_KEY_FILE` | القيمة الافتراضية `GRPC_TLS_ENABLED=false` (مسارات الشهادات تحت `/certs/grpc/*.{crt,key}` وتُولَّد عبر `scripts/generate-grpc-certs.sh`). يستهدف الإنتاج ضمن `MR-CORE-04` الترقية إلى `true` مع TLS 1.3 وmTLS إلزامي متوافق مع `security-http3-api`. |
| **المصادقة بين الخدمات** | `INTERNAL_SERVICE_SECRET` | يُمرّر كبيانات وصفية `x-service-token` في gRPC (`change-me-in-production` في العينات). يجب حقنه من مدير أسرار محصّن وترحيله إلى هوية mTLS/JWT مقيدة النطاق ضمن `MR-CORE-01`. |
| **استمرارية MySQL 8 والترحيلات** | `MYSQL_ROOT_PASSWORD`، `MYSQL_DATABASE`، `MYSQL_USER`، `MYSQL_PASSWORD`، `DB_HOST`، `DB_PORT`، `DB_USER`، `DB_PASSWORD`، `DB_DATABASE`، `TZ`، `MIGRATE_DB_USER`، `MIGRATE_DB_PASSWORD`، `MIGRATE_FORCE`، `SKIP_MIGRATE` | قاعدة البيانات الافتراضية `metarang_db`، المنفذ `3306`، والمنطقة الزمنية `TZ=Asia/Tehran` (لتطابق التوقيت المحلي والجلالي مع `NOW()` في MySQL). تُشغّل خدمة `migrate` لمرة واحدة قبل إقلاع أي خدمة معتمدة على القاعدة؛ ويتطلب الإنتاج `APP_ENV=production` و`MIGRATE_FORCE=1`. |
| **Redis 7 للتخزين المؤقت وPub/Sub وتحديد المعدل** | `REDIS_HOST`، `REDIS_PORT`، `REDIS_PASSWORD`، `REDIS_DB`، `REDIS_URL`، `REDIS_ADDR` | المنفذ الافتراضي `6379` والقاعدة `0`. عند ضبط `REDIS_PASSWORD` يعمل Redis مع `--requirepass` وتفرّغ الخدمات `REDIS_URL` الثابت لتطبيق المصادقة عبر `buildRedisURL`. |
| **بوابة Kong 3.0 التصريحية** | `KONG_PROXY_LISTEN`، `KONG_ADMIN_LISTEN`، `kong/kong.yml` | تشغيل `kong:3.9.3` بوضع بلا قاعدة بيانات؛ يستمع الوكيل على `0.0.0.0:8000`، وتقتصر واجهة الإدارة على `127.0.0.1:8001` داخل الحاوية دون تعريضها للمضيف. |
| **التكاملات الخارجية (`config.env.sample`)** | `OAUTH_SERVER_URL`، `OAUTH_CLIENT_ID`، `OAUTH_CLIENT_SECRET`، `KAVENEGAR_API_KEY`، `SMTP_*`، `PARSIAN_MERCHANT_ID`، `PARSIAN_PIN`، `SADAD_*`، `FTP_HOST`، `FTP_PORT`، `FTP_USER`، `FTP_PASSWORD`، `FTP_BASE_URL` | التكامل مع **بوابة الدخول الموحد نفق الزمن (SSO)**، ورسائل Kavenegar SMS، وبريد SMTP (يُحوَّل إلى Mailpit على `http://localhost:8025` وSMTP `:1025` في `make dev`)، وبوابتي الدفع Parsian وSadad، وخادم FTP. |
| **قابلية الرصد (Sentry وPrometheus وGrafana)** | `SENTRY_DSN`، `METRICS_PORT`، `GF_SERVER_HTTP_PORT`، `GF_SERVER_ROOT_URL`، `ISTIO_METRICS_URL` | يفعّل `SENTRY_DSN` تتبّع الأخطاء عبر `shared/pkg/sentry`؛ وتعرض الخدمات قياسات Prometheus على `METRICS_PORT=9090`؛ وتأتي Prometheus (`127.0.0.1:9090`) وGrafana (`127.0.0.1:3001`) مع ٥ مجموعات لوحات جاهزة في `monitoring/grafana/dashboards/`. |

---

## ٧. حوكمة **بوابات الجودة والأمان الأربع `ci-actions@v2`**

يخضع كل طلب سحب (`Pull Request`) يستهدف `main` أو `staging` لملف `.github/workflows/metarang-core.yml` الذي يستدعي `WORLD-OF-METARANG/ci-actions@v2` عبر **٤ بوابات صارمة دون استثناء**:

1. **`governance` (`reusable-pr-governance.yml@v2`):** تفرض الالتزامات القياسية (`Conventional Commits` مثل `feat(auth): ...` و`docs(core-microservices): ...`)، وتوقيع `git commit -s` (DCO)، ومعرّف مواطن صالح (`HM-\d{4,10}`)، وربط `Task-UID` من `WORLD-OF-METARANG/task-hub`، وتفعيل مربعات الموافقة على DCO وترخيص `GNU AGPL-3.0` في قالب طلب السحب ثنائي اللغة ذي الأقسام الأربعة.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) و`domain-pr-gates` (`reusable-domain-pr-gates.yml@v2`):** تنفّذ بناء Go للخدمات المعدّلة، واختبارات الوحدة والتكامل، وفحوص تطابق Protobuf/OpenAPI والتحقق التصريحي من YAML/JSON (التعديلات في `shared/` تطلق التحقق لكامل الشبكة).
3. **`security-gate` (`reusable-security-gate.yml@v2`):** تفرض فحص الأسرار بـ Gitleaks، والتحليل الثابت Semgrep SAST، وفحص الثغرات Trivy، ونهايات الأسطر `LF` (`\n`) حصراً، وتثبيت إجراءات GitHub الخارجية ببصمة Commit SHA من ٤٠ محرفاً، وتمرير الأسرار صراحةً (منع `secrets: inherit`)، وحظراً مطلقاً لأي توجيهات مضمّنة لتجاوز فحوص التحليل الثابت أو فحص الأسرار.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** تشغّل `gemini-spec-hard-gate` للتحقق من مطابقة كل تغيير لمواصفات القضية المرتبطة في `task-hub`.

> **ملاحظة تدقيق CI نشطة (`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`):** يعلن السطر `37` من `.github/workflows/metarang-core.yml` حالياً `ai-spec-gate.needs: [governance]` دون `security-gate` (مما قد يسبّب تصادمات حد معدل Gemini `429` مع `security-gate`)، كما تمنح الأسطر `16–20` صلاحيات `write` واسعة على مستوى سير العمل بالكامل بدلاً من تقييدها لكل وظيفة. كلا الإصلاحين مجدولان ضمن `MR-CORE-05`.

---

## ٨. سير عمل Issue-First في `task-hub` وإسناد نقاط XP

يُحظر الدفع المباشر إلى فرع `main` حظراً باتاً. وتتبع جميع المساهمات المعمارية والأمنية والتوثيقية بروتوكول Issue-First لتسجيل رصيد موثّق في **سجل نقاط الخبرة XP والسيرة الدولية**:

1. **استلام مهمة معتمدة في `task-hub`:** ابدأ من `Task-UID` نشط في [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) — مثل موجة التوثيق الثالثة (`MR-README-03-WAVE3` · القضية الأم [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · القضية الفرعية المرتبطة [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)) أو خارطة طريق الأمان والمعمارية للمرحلة السادسة (`MR-CORE-01` حتى `MR-CORE-05`).
2. **ربط القضية الفرعية قبل الدفع وفحص نطاق التأثير:** تأكد من إنشاء القضية الفرعية للمستودع وتعيينها ووسمها وربطها عبر واجهة Sub-Issues الأصلية بالقضية الأم في `task-hub` **قبل** دفع أي فرع. راجع `AGENTS.md` و`GEMINI.md` و`code-graph/snapshots/repos/core-microservices.symbols.json` قبل تعديل أي `.proto` أو مسار Kong أو جدول قاعدة بيانات أو قاعدة مصادقة/محفظة تؤثر على `shared-contracts` و`sso-core` و`security-http3-api` و`app-reactjs` و`web-nextjs` و`ai-mcp-server`.
3. **توقيع DCO والتسليم ثنائي اللغة وتكافؤ اللغات السبع:** وقّع كل التزام عبر `git commit -s`، وحافظ على التكافؤ الكامل للغات السبع لـ `README.md` (`en`، `fa`، `ar`، `ru`، `zh`، `tr`، `ja`)، ووثّق المخرجات ثنائياً (الإنجليزية + الفارسية) في `docs/tasks/<TASK-UID>/README.md`، وأكمل قالب طلب السحب بـ `Task-UID` و`Citizen-ID` و`Parent Hub Issue` و`Closes WORLD-OF-METARANG/core-microservices#<issue>`.
4. **روابط خزائن الحوكمة الخمس (Governance Vaults):**
   - **الخزنة ١ — الملف الجنائي الفني (`audit-engine`):** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **الخزنة ٢ — لقطة رموز AST (`code-graph`):** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **الخزنة ٣ — دليل وكيل الذكاء الاصطناعي المعياري (`repo-topology`):** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **الخزنة ٤ — ميثاق المعمارية التنفيذي (`executive-specs`):** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **الخزنة ٥ — ملف المعرفة GEO وفهرسة الذكاء الاصطناعي (`metarang-media`):** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## مخطط الحوكمة الحي وطوبولوجيا المستودعات وجدول البيانات المركزي

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **الدور المعماري والطبقة:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **مسار التسليم GOV-STAGE-11:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **مستودعات مستوى التحكم الحوكمي:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [الدستور الحي `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **المزودون الأعلى (Upstream):** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **المستهلكون الأدنى (أقران `LOCKSTEP`):** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **الخوارزميات الأساسية المسجلة (`GOV-ALGO-10`):** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [السجل المركزي](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **جدول Google المركزي ذو 10 علامات تبويب (روابط مباشرة للتعليق):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->

</div>
