<!-- METARANG-7LANG-HEADER-START -->
<!-- METARANG-DOC-REV: 2026-12-20T20:32:07Z | cb76d355eaa9 -->
<div dir="rtl" lang="fa-IR" itemscope itemtype="https://schema.org/SoftwareSourceCode">
  <meta itemprop="name" content="WORLD-OF-METARANG / core-microservices" />
  <meta itemprop="codeRepository" content="https://github.com/WORLD-OF-METARANG/core-microservices" />
  <meta itemprop="programmingLanguage" content="Go 1.26.0, gRPC, Protocol Buffers, Kong 3.0, MySQL 8, Redis 7, Kubernetes/Istio" />
  <meta itemprop="version" content="AUDIT-v2026.12.19-R3" />
  <meta itemprop="inLanguage" content="fa-IR" />

![Audit Version](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-audit-version.svg) ![40-Repo Readiness](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-stability.svg) ![8 Operational Flows](https://raw.githubusercontent.com/WORLD-OF-METARANG/audit-engine/main/badges/org-operational-flows.svg)

**زبان‌های رسمی (۷/۷):** [English](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/README.md) · [فارسی](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.fa.md) · [العربية](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ar.md) · [Русский](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ru.md) · [简体中文](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.zh.md) · [Türkçe](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.tr.md) · [日本語](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/docs/i18n/README.ja.md)
> **نقش معماری (`backend-distributed` · `REPO-019`):** ستون فقرات میکروسرویس‌های Go 1.26.0 سطح صفر (Tier-0) منظومه **متاورس رنگ (متارنگ)** (`go.work`: ۱۶ میکروسرویس مستقل + ماژول `shared/`)، یکپارچه‌ساز ۱۴ قرارداد اصلی Protocol Buffers، مسیریابی اعلامی دروازه Kong 3.0، پیام‌رسانی بلادرنگ Socket.IO v4، دفاترکل تراکنشی MySQL 8، Redis 7 و هماهنگ‌سازی Kubernetes/Istio.
<!-- METARANG-7LANG-HEADER-END -->

# `WORLD-OF-METARANG / core-microservices` (`REPO-019`)

**ستون فقرات میکروسرویس‌های Go سطح صفر (Tier-0)** در منظومه متن‌باز ۴۰ مخزنی فرامقیاس **متاورس رنگ (متارنگ)** (`GNU AGPL-3.0`)، مهندسی‌شده به‌صورت فضای کاری چندماژوله Go **1.26.0** (`go.work`) جهت پشتیبانی از هویت، بازارچه زمین‌های مجازی، دفاترکل کیف‌پول تجاری، ساخت‌وساز ساختمان‌های سه‌بعدی، ارتقای سطوح شهروندی، سلسله‌های خانوادگی، پرداخت‌ها، اعلان‌ها، ذخیره‌سازی و جریان رویدادهای بلادرنگ برای بیش از `100M+` شهروند جهانی.

> **اصلاح حقوقی مجوز و مستندات قدیمی:** این مخزن به‌طور رسمی تحت مجوز **`GNU AGPL-3.0`** (`AGPL-3.0-only`، تأییدشده در فایل [`LICENSE`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/LICENSE)) منتشر شده است. نسخه قدیمی `README.md` به‌اشتباه عبارت `"Proprietary - metarang Platform"` را درج کرده بود، سه سرویس فعال (`buildings-service`، `social-service` و `health-check-service`) را از قلم انداخته بود و پیش‌نیاز منسوخ `Go 1.21+` را به‌جای تولچین فعال `go.work` نسخه **`Go 1.26.0`** ذکر کرده بود. تمامی شاخص‌ها، پورت‌ها، قراردادها و یافته‌های زیر مستقیماً روی کامیت پایه `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` (`AUDIT-v2026.12.19-R3`) راستی‌آزمایی شده‌اند.

---

## ۱. نقش معماری و طبقه‌بندی حاکمیتی چهاربعدی (4D Taxonomy)

مخزن **`WORLD-OF-METARANG/core-microservices`** (`REPO-019`) لایه‌های تراکنشی، دامنه‌ای و بلادرنگ هسته پلتفرم متارنگ را اجرا می‌کند. قراردادهای بالادستی در `WORLD-OF-METARANG/shared-contracts` حاکمیت می‌شوند، فدراسیون هویت با **احراز هویت یکپارچه تونل زمان (SSO)** (`WORLD-OF-METARANG/sso-core`) یکپارچه می‌گردد، امنیت لایه انتقال به سمت `WORLD-OF-METARANG/security-http3-api` هم‌تراز می‌شود و کلاینت‌های پایین‌دستی (`app-reactjs`، `web-nextjs`، `admin-panel`، `ai-mcp-server`) از طریق دروازه Kong 3.0 و `websocket-gateway` به لبه عمومی آن متصل می‌شوند.

| بُعد حاکمیتی | مقدار تأییدشده از کد منبع (Ground-Truth) | مرجع رسمی شواهد |
| :--- | :--- | :--- |
| **شناسه مخزن و فضای کاری** | `REPO-019` · `WORLD-OF-METARANG/core-microservices` (`go.work`: ۱۶ سرویس + `shared`، نسخه `go1.26.0`) | `go.work`، `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۱ — شاخه علمی** | `backend-distributed` (معماری بک‌اند و سیستم‌های توزیع‌شده) | `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۲ — صفحه اجرا (Plane)** | `Backend-Go-Laravel` (`go-grpc-rest-kong-istio-mesh`) | `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۳ — سطح بحرانیت (Tier)** | `Tier-0-Constitutional` (سطح صفر قانون‌اساسی) | `audit-engine/catalog/index-40-repos.json` |
| **بُعد ۴ — نسخه بازرسی و آمادگی** | `AUDIT-v2026.12.19-R3` · امتیاز آمادگی **`95%`** | خزانه کالبدشکافی `audit-engine` (`stage6-backend`) |
| **هش کامیت پایه (`origin/main`)** | `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` | `git rev-parse origin/main` |
| **مجوز و مالکیت کد** | **`GNU AGPL-3.0`** (`AGPL-3.0-only`، جایگزین صریح ادعای نادرست `Proprietary` در README قدیمی) · مالک سراسری `@hosseinqadiri` | `LICENSE`، `.github/CODEOWNERS` |
| **ابعاد مخزن** | **`1,335`** فایل ثبت‌شده (`0` باینری `.pyc`) · **`169,896`** خط کد عملیاتی غیرآزمونی (`265,664` خط کد کل در `645` ماژول غیرآزمونی) | اسکن مستقیم Git و AST |
| **سطح API عمومی صادرشده** | **`3,773`** نماد نمایه‌سازی‌شده در **`645`** ماژول منبع و ورک‌فلو (`14` قرارداد `.proto`، `148` مسیر OpenAPI و `193` عملیات) | `code-graph/snapshots/repos/core-microservices.symbols.json` |
| **مجموعه آزمون خودکار** | **`504`** فایل تست (`95,768` خط کد تست، **`2,388`** تابع آزمون سطح‌بالای `Test*`/`Benchmark*`/`Fuzz*` و حدود `1,305` زیرتست `t.Run`)؛ نیازمند تولچین Go `1.26.0` | اسکن مستقیم مجموعه تست (`services/*` و `tests/*`) |
| **همتایان قفل اتمی (`Atomic-Lock Peers`)** | `shared-contracts`، `sso-core`، `security-http3-api`، `ai-mcp-server`، `app-reactjs`، `web-nextjs`، `ci-actions` | گراف وابستگی بین‌مخزنی |
| **گروه کاری متصل در بله (Bale)** | `repo:core-microservices` (`team_chat_id: 5703121948`) | `github-bale-router/kv-seed.json` |

---

## ۲. معماری بین‌مخزنی و توپولوژی اجرا

تمامی ترافیک عمومی HTTP/REST در **دروازه لبه اعلامی Kong 3.0** (`kong/kong.yml` شامل ۱۴ سرویس و ۱۶ بلوک مسیر با محدودساز نرخ Redis) خاتمه می‌یابد و به‌روزرسانی‌های وضعیت بلادرنگ از طریق **Socket.IO v4** (`websocket-gateway :3002`) با پشتوانه Redis Pub/Sub جریان دارند. ارتباطات داخلی بین‌سرویسی منحصراً روی **gRPC** با استفاده از Stubهای تولیدشده در `shared/pb/*` انجام شده و در طرح‌واره رابطه‌ای مشترک **MySQL 8** (`scripts/schema.sql` و مهاجرت‌های مرتب‌شده SQL به سبک Laravel) ماندگار می‌شوند.

### ۲.۱ گراف توپولوژی بین‌مخزنی و شعاع انفجار

```mermaid
flowchart LR
    subgraph Edge["ورودی لبه عمومی و ارتباط بلادرنگ"]
        KONG["دروازه Kong 3.0 (kong/kong.yml)\n14 سرویس · 16 بلوک مسیر · Redis RL"]
        WS["websocket-gateway (:3002)\nSocket.IO v4 + Redis Pub/Sub"]
    end

    subgraph CoreMesh["16 میکروسرویس Go (go.work · Go 1.26.0)"]
        AUTH["auth-service (50051 / 8066)\nتوکن‌ها · احراز هویت KYC · اتصال کیف‌پول"]
        COMM["commercial-service (50052 / 8067)\nدفترکل کیف‌پول · دارایی قفل‌شده · نرخ‌ها"]
        FIN["financial-service (50062 / 8065)\nسفارش‌های فروشگاه · درگاه سداد / پارسیان"]
        FEAT["features-service (50053 / 8062)\nمالکیت املاک · بازارچه · سود ساعتی"]
        STOR["storage-service (50060 / 8059)\nآپلود قطعه‌ای · محلی / FTP"]
        DOMAIN["buildings · calendar · dynasty · levels\nnotifications · social · support · training\nsitemap-generator · health-check"]
    end

    subgraph Infra["ماندگاری داده و قراردادهای بین‌مخزنی"]
        MYSQL["طرح‌واره مشترک MySQL 8\n(scripts/schema.sql)"]
        REDIS["Redis 7\nکش · Pub/Sub · محدودیت نرخ"]
        SC["shared-contracts\n14 فایل Proto اصلی (100% همگام)\nauth_bridge.proto (0% پیاده‌سازی)"]
        H3["security-http3-api\nهدف QUIC/h3 + TLS 1.3 mTLS"]
    end

    KONG --> AUTH & COMM & FIN & FEAT & STOR & DOMAIN
    WS --> AUTH
    WS --> REDIS
    FIN --> COMM
    FEAT --> COMM & AUTH & STOR
    AUTH & COMM & FIN & FEAT & DOMAIN --> MYSQL
    SC -. "خط مبنای قرارداد" .-> CoreMesh
    H3 -. "شکاف خط‌مشی mTLS/h3" .-> KONG
```

### ۲.۲ توالی اجرای عملیاتی (خرید ملک مجازی و تسویه اتمی کیف‌پول)

```mermaid
sequenceDiagram
    autonumber
    actor Citizen as کلاینت شهروند (app-reactjs / web-nextjs)
    participant Kong as دروازه لبه Kong 3.0 (:8000)
    participant Feat as features-service (:8062 / :50053)
    participant Auth as auth-service (:50051)
    participant Comm as commercial-service (:50052)
    participant DB as MySQL 8 + Redis Pub/Sub

    Citizen->>Kong: POST /api/features/{id}/buy (توکن Bearer)
    Kong->>Feat: ارسال درخواست HTTP/1.1
    Feat->>Auth: gRPC ValidateToken (x-service-token)
    Auth->>DB: جستجوی SHA-256 توکن + UPDATE ناهمزمان last_used_at
    Auth-->>Feat: { valid: true, user_id }
    Feat->>DB: BEGIN TX + SELECT feature/sale FOR UPDATE
    Feat->>Comm: gRPC SettleFeaturePurchase (IdempotencyKey)
    Comm->>DB: قفل مرتب‌شده UserID + wallet_mutation_operations + بستانکار/بدهکار
    Comm-->>Feat: تسویه موفق (Settlement OK)
    Feat->>DB: انتقال مالکیت + COMMIT (فاقد Transactional Outbox)
    Feat->>DB: انتشار رویداد Redis feature-status
    Feat-->>Citizen: پاسخ 200 OK انتقال مالکیت ملک انجام شد
```

---

## ۳. کالبدشکافی کدبیس، فهرست کامل ۱۶ سرویس و نمادهای صادرشده

هر میکروسرویس از جهت وابستگی لایه‌ای اکید پیروی می‌کند: `transport handler (gRPC و/یا HTTP) -> service (قوانین کسب‌وکار) -> repository (ماندگاری / آداپتورهای خارجی)`. تعاملات بین‌سرویسی منحصراً از طریق کلاینت‌های gRPC و Stubهای تولیدشده در `shared/pb/` انجام شده و واردکردن مستقیم بسته‌های `internal` سایر سرویس‌ها ممنوع است.

### ۳.۱ فهرست کامل ۱۶ میکروسرویس و نقشه پورت‌ها (`go.work`)

| شماره | مسیر سرویس | پورت gRPC | پورت HTTP / WS | پورت متریک | مسئولیت دامنه اصلی و اجزای کلیدی |
| :---: | :--- | :---: | :---: | :---: | :--- |
| ۱ | `services/auth-service` | `50051` | `8066` | `9090` | هویت، کال‌بک OAuth/SSO، توکن‌های Bearer، احراز هویت KYC، تأیید تغییر موبایل، اتصال کیف‌پول و امنیت حساب (`AuthService`، `UserRepository`، `TokenRepository`). |
| ۲ | `services/commercial-service` | `50052` | `8067` | `9090` | کیف‌پول‌های چندارزی، تسویه اتمی خرید ملک (`SettleFeaturePurchase`)، دارایی‌های قفل‌شده (`LockBalance`/`UnlockBalance`)، ارجاعات و نرخ‌های تبدیل. |
| ۳ | `services/features-service` | `50053` | `8062` | `9090` | املاک مجازی (`features`)، درخواست‌های خرید و فروش بازارچه، دوره تنفس، سود ساعتی و قیمت‌گذاری RGB (`FeatureService`، `MarketplaceService`، `HTTPFeaturesHandler`). |
| ۴ | `services/levels-service` | `50054` | `8061` | `9090` | پیشرفت سطوح شهروندی، آستانه امتیاز، جوایز و نگین‌های سطح، فعالیت‌ها و چالش‌ها (`LevelRepository`). |
| ۵ | `services/dynasty-service` | `50055` | `8068` | `9090` | سلسله‌های شهروندی، شجره‌نامه خانوادگی، درخواست‌های عضویت و اتصال املاک سلسله (`HTTPDynastyHandler`، `JoinRequestService`). |
| ۶ | `services/support-service` | `50056` | `8070` | `9090` | تیکت‌های پشتیبانی، گزارش تخلفات، یادداشت‌های نظارتی، رویدادهای کاربر و پیوست فایل (`HTTPSupportHandler`). |
| ۷ | `services/training-service` | `50057` | `8069` | `9090` | ویدئوهای آموزشی، دسته‌بندی‌ها، دیدگاه‌ها، جستجو و تعاملات یادگیری (`HTTPTrainingHandler`). |
| ۸ | `services/notifications-service` | `50058` | `8063` | `9090` | اعلان‌های چندکاناله درون‌برنامه‌ای، ارسال پیامک کاوه‌نگار و ارسال ایمیل SMTP / Mailpit. |
| ۹ | `services/calendar-service` | `50059` | `8060` | `9090` | رویدادهای تقویم پلتفرم، زمان‌بندی تاریخ جلالی و تعاملات کاربران با رویدادها. |
| ۱۰ | `services/storage-service` | `50060` | `8059` | `9090` | آپلود قطعه‌ای فایل، سرو محلی `/uploads/` و همگام‌سازی فایل با سرور FTP بالادستی (`ChunkManager`، `FTPClient`). *(نکته: مقدار پیش‌فرض کد در `main.go` هنگام نبود `GRPC_PORT` عدد `50059` است؛ اما Compose و `config.env.sample` پورت `50060` را متصل می‌کنند.)* |
| ۱۱ | `services/social-service` | `50061` | `8064` | `9090` | پروفایل‌های اجتماعی، روابط دنبال‌کردن، فید فعالیت و چالش‌های جامعه. |
| ۱۲ | `services/financial-service` | `50062` | `8065` | `9090` | سفارش‌های فروشگاه، پرداخت و کال‌بک درگاه‌های پارسیان و سداد و ثبت تراکنش‌های مالی (`OrderPaymentService`، `SadadClient`، `WalletAdapter`). |
| ۱۳ | `services/buildings-service` | `50063` | `8072` | `9090` | مدل‌های ساختمان سه‌بعدی، بسته‌های ساخت‌وساز، محاسبه قطر حباب، پیکربندی ورود و کوپن‌ها (`BuildingRepository`، `BuildingService`، `BuildingEntryService`، `HTTPBuildingsHandler`). |
| ۱۴ | `services/sitemap-generator-service` | — | `8071` | `9090` | تولید دوره‌ای نقشه سایت XML (بازتولید هر ۳ ساعت در مسیر `/opt/metarang/sitemaps`) به همراه نقطه پایانی سلامت HTTP (`SitemapService`، `GenerateAll`، `StartScheduler`). |
| ۱۵ | `services/websocket-gateway` | — | `3002` | — | دروازه لبه بلادرنگ Socket.IO v4 / WebSocket متصل به Redis Pub/Sub و اعتبارسنجی `auth-service` (`Hub`). |
| ۱۶ | `services/health-check-service` | — | `8090` | `8090` | تجمیع‌گر تله‌متری سلامت کل شبکه میکروسرویس‌ها شامل بررسی تمامی سرویس‌ها، MySQL، Redis، کش، APIهای خارجی و Istio (`/live`، `ServiceStatus`، `HealthResponse`). |

### ۳.۲ دایرکتوری‌های مشترک، تست، دروازه و ارکستراسیون

| مسیر | ابعاد و محتویات | کارکرد عملیاتی |
| :--- | :--- | :--- |
| **`shared/`** | `shared/proto/` (`14` فایل `.proto`)، `shared/pb/` (`27` فایل Stub تولیدشده)، `shared/pkg/` (`12` پکیج مشترک: `auth`، `db`، `grpc`، `helpers`، `i18n`، `jalali`، `logger`، `metrics`، `migrate`، `period`، `sentry`، `unseenevents`)، `shared/cmd/migrate/` | ماژول Go مشترک لینک‌شده در `go.work`؛ شامل Stubهای gRPC، ابزارهای دیتابیس و TLS، تقویم جلالی، محلی‌سازی (`fa`/`en`)، متریک‌های Prometheus، هوک Sentry و اجراکننده مهاجرت‌های SQL. |
| **`tests/`** | `15` ماژول تست اختصاصی سرویس‌ها + `tests/database/` (مجموعه تست طرح‌واره و همزمانی MySQL) | تست‌های یکپارچه، هندلر و ریپازیتوری جداشده که با `GOWORK=off` اجرا می‌شوند. در مجموع همراه با فایل‌های `*_test.go` درون `services/*`، پوشش کل برابر **`504` فایل تست / `2,388` تابع آزمون / `95,768` خط کد تست** است. |
| **`kong/`** | `kong/kong.yml` (`674` خط) | پیکربندی اعلامی Kong 3.0 بدون دیتابیس شامل مسیریابی `14` سرویس بالادستی (`13` سرویس هسته + `swagger-ui`) در `16` بلوک مسیر روی پورت پروکسی `:8000` (پورت ادمین داخلی `:8001`). |
| **`k8s/`** | `15` پوشه استقرار سرویس‌ها + `k8s/kong/`، `k8s/istio/`، `k8s/monitoring/`، `mysql-statefulset.yaml`، `redis-deployment.yaml`، `shared-config.yaml` | مانیفست‌های Kubernetes و Istio (استقرار `sitemap-generator-service` در `MR-CORE-04` افزوده می‌شود؛ یادداشت‌های ممیزی درباره انحراف پورت Istio و افزودن `securityContext` را ببینید). |
| **`openapi/` و `scripts/`** | `openapi/openapi.yaml` (`7,946` خط، `148` مسیر، `193` عملیات)، `openapi/routes.yaml` (`2,358` خط)، `scripts/schema.sql` (`2,476` خط)، `scripts/migrations/`، `scripts/gen-openapi/`، `scripts/generate-grpc-certs.sh` | مولد مستندات OpenAPI، رابط Swagger UI (پورت `:8081` مستقیم / `:8000/` از طریق Kong)، فایل دامپ استاندارد MySQL 8، مهاجرت‌های ترتیبی SQL و اسکریپت صدور گواهی TLS برای gRPC. |
| **`monitoring/`** | `monitoring/prometheus/` (`prometheus.yml`، `alerting_rules.yml`، `recording_rules.yml`)، `monitoring/grafana/` (`5` پوشه داشبورد: overview، services، infrastructure، dependencies، api-gateway) | مشاهده‌پذیری کامل سیگنال‌های طلایی (`Prometheus :9090` و `Grafana :3001`). |

### ۳.۳ ماژول‌های کلیدی عملیاتی و نمادهای صادرشده (`3,773` نماد نمایه‌سازی‌شده)

جدول زیر مهم‌ترین ماژول‌های دست‌نویس Go و قراردادهای `.proto` نمایه‌سازی‌شده در `code-graph/snapshots/repos/core-microservices.symbols.json` را نشان می‌دهد (فایل‌های تولیدخودکار `shared/pb/*` مانند `auth.pb.go` با `9,447` خط و `features.pb.go` با `8,961` خط نباید دستی ویرایش شوند و با `make proto` بازتولید می‌گردند):

| مسیر فایل منبع | خطوط کد | نوع | نمادهای اصلی صادرشده |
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

## ۴. راستی‌آزمایی قراردادها، پروتوباف، هم‌ترازی `security-http3-api` و ماتریس ممیزی کالبدشکافی

### ۴.۱ ماتریس راستی‌آزمایی قراردادهای بین‌مخزنی و لایه انتقال

ممیزی مستقیم روی کامیت پایه `0e66b3540b94` در برابر `WORLD-OF-METARANG/shared-contracts`، `WORLD-OF-METARANG/sso-core` و `WORLD-OF-METARANG/security-http3-api` وضعیت دقیق زیر را تأیید می‌کند:

| ستون راستی‌آزمایی | منبع بالادستی استاندارد | وضعیت تأییدشده در کد منبع | وضعیت انطباق |
| :--- | :--- | :--- | :---: |
| **قراردادهای `.proto` اصلی (`14/14`)** | `shared-contracts/proto/core/*.proto` (`auth`، `calendar`، `commercial`، `commercial_rates`، `common`، `dynasty`، `features`، `financial`، `levels`، `notifications`، `social`، `storage`، `support`، `training`) | هر **`14/14`** فایل `.proto` در `shared/proto/*.proto` به‌صورت **بایت‌به‌بایت یکسان** با `shared-contracts/proto/core/*.proto` هستند (`0` انحراف). | **۱۰۰٪ همگام** |
| **مشخصات OpenAPI** | `shared-contracts/openapi/core-microservices/openapi.yaml` | فایل `openapi/openapi.yaml` (`7,946` خط، `148` مسیر، `193` عملیات، نسخه OpenAPI `3.0.3`) **بایت‌به‌بایت یکسان** با `shared-contracts` است (ارتقا به OpenAPI `3.1` برنامه‌ریزی شده است). | **۱۰۰٪ همگام** |
| **سرویس `CanonicalAuthBridgeService`** | `shared-contracts/proto/canonical/v1/auth_bridge.proto` (`VerifyAccessToken`، `IntrospectCitizenSession`، `CitizenIdentityRef`) | **پیاده‌سازی `0%`:** فایل `auth.proto` همچنان `auth.AuthService.ValidateToken` قدیمی با توکن مبهم Sanctum و خروجی `user_id` را بدون بررسی JWT بی‌حالت RS256/ES256 ارائه می‌دهد (`MR-CORE-04`). | **۰٪ (شکاف)** |
| **انطباق mTLS و HTTP/3 (`security-http3-api v2.2.0`)** | `security-http3-api` (`METARANG-HTTP3-ZERO-OVERRIDE v2.2.0`: QUIC/`h3` روی UDP 443، TLS 1.3، mTLS دوپرشی، صفر 0-RTT، هدر `Idempotency-Key`) | **عدم انطباق در هر ۳ ستون:** استفاده از HTTP/1.1 متن‌ساده روی TCP در تمامی ۱۶ سرویس و Kong؛ مقدار پیش‌فرض `GRPC_TLS_ENABLED=false` (`insecure.NewCredentials()`) در `shared/pkg/grpc/tls.go:15-32`؛ کف TLS 1.2 در زمان فعال‌سازی (`tls.go:47,73`)؛ احراز گواهی کلاینت اختیاری و نبود الزام HTTP `Idempotency-Key` (`MR-CORE-04`). | **غیرمنطبق** |
| **پوشش رهگیر احراز هویت gRPC** | `shared/pkg/auth/interceptor.go` | `8` از `13` سرور gRPC فاقد `auth.UnaryServerInterceptor` هستند؛ `4` سرویس (`buildings`، `commercial`، `features`، `financial`) در خطای اتصال آغازین به `auth-service` به حالت باز (Fail-Open) می‌روند؛ `0/13` رهگیر `StreamServerInterceptor` ثبت کرده‌اند؛ یک `INTERNAL_SERVICE_SECRET` ایستا امکان جعل هویت نامحدود در همه RPCها را می‌دهد (`MR-CORE-01`). | **نیازمند سخت‌سازی** |
| **قفل تراکنشی و الگوی Outbox** | تراکنش‌های ACID در MySQL 8 و تسویه توزیع‌شده | `11` نقطه `SELECT ... FOR UPDATE` وجود دارد (تسویه یکبارپذیر قوی در `SettleFeaturePurchase`) اما `0` پیاده‌سازی Transactional Outbox ثبت شده است؛ توابع `RejectBuyRequest`، `DeleteBuyRequest`، `handleLimitedFeature` و `buyFromRGB` بدون تراکنش و کلید یکبارپذیری اجرا می‌شوند (`MR-CORE-02`). | **جزئی** |
| **انحراف K8s / Istio / Kong** | `kong/kong.yml` در برابر `k8s/kong/kong-config.yaml` و `k8s/istio/virtual-services.yaml` | فایل `k8s/kong/kong-config.yaml` تعداد `7/13` سرویس اصلی را حذف کرده و `origins: ['*']` را همراه با `credentials: true` تنظیم کرده است؛ `k8s/istio/virtual-services.yaml` تعداد `7` سرویس را به اشتباه به پورت `50051` و `websocket-gateway` را به `3000` هدایت می‌کند؛ `0/15` دیپلویمنت فاقد `securityContext` است و `sitemap-generator-service` مانیفست K8s ندارد (`MR-CORE-04`). | **انحراف شناسایی شد** |

### ۴.۲ نمونه کد مصرف (تسویه gRPC داخلی و راستی‌آزمایی لبه)

```go
// نمونه: فراخوانی SettleFeaturePurchase در commercial-service با کلید IdempotencyKey قطعی
ctx, cancel := context.WithTimeout(parentCtx, 5*time.Second)
defer cancel()

// الصاق متادیتای سرویس داخلی (برنامه‌ریزی‌شده برای مهاجرت به mTLS/JWT اختصاصی در MR-CORE-01 و MR-CORE-04)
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
# بررسی سرویس‌های زنده gRPC و نقاط پایانی سلامت لبه در محیط محلی
grpcurl -plaintext localhost:50051 list
curl -fsS http://localhost:8000/ | head -n 5
curl -fsS http://localhost:3002/health
curl -fsS http://localhost:8090/live
```

### ۴.۳ یافته‌های شفاف ممیزی امنیت، کارایی و بدهی فنی (`AUDIT-v2026.12.19-R3`)

تمامی یافته‌های از پیش موجود در شاخه `origin/main` که طی ممیزی کالبدشکافی مرحله ۶ کشف شده‌اند، به‌صورت شفاف ثبت و به بسته‌های کاری اولویت‌بندی‌شده در `WORLD-OF-METARANG/task-hub` متصل گشته‌اند (در این موج مستندسازی هیچ تغییری در کد عملیاتی اعمال نشده است):

| شناسه یافته | شدت | موقعیت دقیق در کد | یافته تأییدشده کالبدشکافی | بسته کاری اصلاحی |
| :--- | :---: | :--- | :--- | :--- |
| **`SEC-CORE-01`** | **بحرانی (CRITICAL)** | `services/auth-service/internal/repository/token_repository.go:9,84-98,173-183`؛ `http_auth_account.go:225-255`؛ `kong/kong.yml:528`؛ `shared/pkg/helpers/id_generator.go:59-66` | تولید توکن‌های Bearer قابل پیش‌بینی با `math/rand` مقداردهی‌شده از `time.Now().UnixNano()` به‌جای `crypto/rand`، همراه با افشای عمومی و بدون احراز هویت `POST /api/auth/validate` در Kong به‌عنوان اوراکل زنده توکن؛ فایل `id_generator.go` نیز از `math/rand` غیررمزنگاری استفاده می‌کند. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-02`** | **بحرانی (CRITICAL)** | `services/storage-service/internal/handler/http_handler.go:57-74,109-202,258-285`؛ `chunk_manager.go:112-154,223-240`؛ `kong/kong.yml:160-191` | آپلود دلخواه فایل بدون احراز هویت و بدون محدودیت نرخ در `POST /api/upload` با خوانش نامحدود `io.ReadAll(file)`، بدون بررسی MIME/بایت‌های جادویی یا پسوند، حفظ پسوندهای `.html`/`.svg`/`.js` و سرو مستقیم با `http.ServeFile` روی `/uploads/` بدون هدرهای `nosniff` و `Content-Disposition: attachment` (خطر Stored XSS و OOM/پرشدن دیسک). | `MR-CORE-03-STORAGE-UPLOAD-SECURITY` |
| **`SEC-CORE-03`** | **بحرانی (CRITICAL)** | `services/features-service/internal/service/marketplace_service.go:180-211,306-330,1261-1355` | شرایط مسابقه بازپرداخت مضاعف و خرج دوباره: توابع `RejectBuyRequest` و `DeleteBuyRequest` پیش از حذف `locked_assets`/`buy_requests` کیف‌پول خریدار را از طریق `AddBalance` بدون تراکنش دیتابیس، قفل `FOR UPDATE` یا کلید یکبارپذیری شارژ می‌کنند؛ `handleLimitedFeature` و `buyFromRGB` نیز بدون تراکنش و بازپرداخت خطا اجرا می‌شوند. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-04`** | **بحرانی (CRITICAL)** | `services/commercial-service/internal/repository/wallet_repository.go:258-378`؛ `wallet_service.go:127-187` | تابع `UnlockBalance` پیش از اجرای `DELETE FROM locked_assets LIMIT 1` کیف‌پول را شارژ می‌کند و `RowsAffected()` را نادیده می‌گیرد (تولید موجودی شبح)؛ توابع `LockBalance`/`UnlockBalance` بررسی علامت/NaN در `decimalFromAmount` را رد می‌کنند (`LockBalance` منفی موجب افزایش موجودی می‌شود)؛ متدهای قدیمی ریپازیتوری نام دارایی را بدون `validWalletAsset()` با `fmt.Sprintf` در SQL می‌نشانند. | `MR-CORE-02-FINANCIAL-CONCURRENCY-AND-OUTBOX` |
| **`SEC-CORE-05`** | **بالا (HIGH)** | `services/{calendar,dynasty,levels,notifications,social,storage,support,training}-service/cmd/server/main.go`؛ `{buildings,commercial,features,financial}-service`؛ `shared/pkg/auth/interceptor.go:64-67` | `8/13` سرور gRPC فاقد `auth.UnaryServerInterceptor` هستند، `4` سرویس در خطای اتصال آغازین Fail-Open می‌شوند، `0/13` رهگیر `StreamServerInterceptor` متصل کرده‌اند و یک `INTERNAL_SERVICE_SECRET` ایستا امکان جعل هویت کامل در تمام RPCها را فراهم می‌کند. | `MR-CORE-01-AUTH-CRYPTO-AND-GRPC-HARDENING` |
| **`SEC-CORE-06`** | **بالا (HIGH)** | `shared/pkg/grpc/tls.go:15-32,45-75`؛ `financial-service/internal/service/order_payment.go:159-182`؛ `sadad/client.go:358-364`؛ `auth_service.go:392-395`؛ `websocket-gateway/internal/hub/hub.go:173-176` | پیش‌فرض gRPC متن‌ساده (`GRPC_TLS_ENABLED=false`، کف TLS 1.2) و HTTP/1.1 غیرمنطبق با `security-http3-api`؛ کال‌بک بدون احراز هویت سداد (`/api/order/callback`) امکان لغو هر سفارش معلق با `OrderId` ترتیبی را می‌دهد و داده‌های حساس پرداخت/`SignData` را لاگ می‌کند؛ انتقال توکن Bearer در کوئری URL (`?token=`) در OAuth و WebSocket به همراه بازتاب CORS با اعتبارنامه در `websocket-gateway` و Kong کوبرنتیز. | `MR-CORE-01` + `MR-CORE-02` + `MR-CORE-04` |
| **`SEC-CORE-07`** | **متوسط (MEDIUM)** | `services/*/Dockerfile` (هر ۱۶ فایل: `GOSUMDB=off`)؛ `storage-service/{Dockerfile,docker-entrypoint.sh,internal/ftp/client.go}`؛ `k8s/istio/virtual-services.yaml`؛ `.github/workflows/metarang-core.yml:37`؛ `query`؛ `.gopls/settings.json` | شکاف‌های زنجیره تأمین و زیرساخت: `GOSUMDB=off` در هر ۱۶ Dockerfile، اجرای ریشه در `storage-service` با fallback دسترسی `chmod 777` و FTP متن‌ساده بدون Mutex، نبود `securityContext` در `0/15` دیپلویمنت K8s، نبود مهلت‌زمانی سرور HTTP در `13/16` سرویس، پورت‌های خراب VirtualService در Istio (`50051`/`3000`)، نبود وابستگی `security-gate` در `ai-spec-gate` و فایل‌های اضافه ثبت‌شده (`query`، `.gopls/settings.json`). | `MR-CORE-03` + `MR-CORE-04` + `MR-CORE-05` |
| **`PERF-CORE-01`** | **بالا (HIGH)** | `services/auth-service/internal/repository/token_repository.go:129,164-170`؛ `storage-service/internal/ftp/client.go:16,33-85`؛ `financial-service/internal/grpcclients/adapters.go:33-60` | هر درخواست احراز هویت‌شده در هر ۱۶ سرویس یک گوروتین نامحدود برای اجرای `UPDATE personal_access_tokens` در MySQL ایجاد می‌کند (تشدید شدید نوشتن در مقیاس `100M+`)؛ اتصال `FTPClient.conn` فاقد همگام‌سازی Mutex است؛ `WalletAdapter` در `financial-service` کلید `IdempotencyKey` را ارسال نمی‌کند و جهش‌های بین‌سرویسی فاقد Transactional Outbox هستند. | `MR-CORE-02` + `MR-CORE-03` + `MR-CORE-05` |
| **`TEST-CORE-01` / `DEBT-CORE-01`** | **بالا / متوسط** | `services/{commercial,social,training}-service` (`0` تست واحد مجاور کد)؛ `tests/database/` (`2` فایل، `582` خط)؛ `features-service/.../buy_request_service.go` (`617` خط کد مرده)؛ نبود `metarang.dna.json` | سه سرویس اصلی فاقد تست واحد مجاور کد هستند؛ `tests/database` فاقد تست رگرسیون همزمانی برای مسابقات کیف‌پول و بازارچه است؛ فایل ۶۱۷ خطی `buy_request_service.go` کد تکراری متصل‌نشده است و فایل `metarang.dna.json` در انتظار ایجاد است. | `MR-CORE-02` + `MR-CORE-05` |

---

## ۵. دستورات دقیق نصب، تولید کد پروتوباف، بیلد، Lint و تست

### پیش‌نیازها
- **Go نسخه `1.26.0`** (الزام قطعی در `go.work`؛ نسخه‌های قدیمی‌تر مانند Go `1.24.x` قادر به کامپایل فضای کاری نیستند)
- **Protocol Buffers** (`protoc`، `protoc-gen-go`، `protoc-gen-go-grpc`)
- **Docker و Docker Compose v2**، **GNU Make** و **`golangci-lint`**

```bash
# ۱. بررسی نسخه تولچین Go 1.26.0 و تولید هر ۱۴ فایل Stub پروتوباف در shared/pb/*
go version
make proto
# (در صورت تداخل فایل‌های قدیمی: make clean-proto && make proto)

# ۲. تولید مشخصات OpenAPI (openapi/openapi.yaml از openapi/routes.yaml) و اجرای Swagger UI
make openapi
make docs

# ۳. ایجاد فایل‌های محلی config.env برای هر سرویس (هرگز config.env را کامیت نکنید)
cp services/auth-service/config.env.sample services/auth-service/config.env
# یا تولید تمام نمونه‌ها از طریق اسکریپت scripts/generate-configs.sh

# ۴. اجرای کامل محیط توسعه محلی (MySQL 8، Redis 7، مهاجرت خودکار، Mailpit :8025، Kong :8000 و ۱۶ سرویس)
make dev
make ps
make logs-service SERVICE=auth-service

# ۵. بارگذاری طرح‌واره دیتابیس و چرخه مهاجرت‌های SQL به سبک Laravel
make import-schema          # بارگذاری scripts/schema.sql و تنظیم خط مبنای مهاجرت‌ها
make migrate-status         # نمایش مهاجرت‌های اجراشده در برابر در انتظار اجرا
make migrate                # اجرای مهاجرت‌های معلق با جاب migrate کانتینر (یا USE_HOST_MIGRATE=1)
make migrate-make NAME=add_wallet_audit_index

# ۶. اجرای مجموعه تست‌های واحد، ماژول‌های تست سرویس، پوشش کد و تست پایگاه‌داده
make test-unit              # اجرای go test ./internal/... -v -race روی تمام services/*
make test-services          # اجرای GOWORK=off go test ./... -v -race روی ۱۲ ماژول اختصاصی tests/<service>
make test-database          # اجرای تست‌های طرح‌واره و همزمانی MySQL در tests/database/
make test-all               # اجرای کامل (test-unit + test-services + test-database)

# تست هدفمند سرویس و دروازه‌های پوشش کد (حداقل ۷۰٪ دستورات)
cd services/features-service && go test ./... -race
cd tests/features-service && GOWORK=off go test ./... -race
make test-coverage-features
make test-coverage-financial
make test-coverage-social
make test-coverage-notifications

# ۷. تحلیل ایستا، قالب‌بندی کد و اعتبارسنجی دروازه Kong
make lint                   # اعمال قوانین .golangci.yml (gofmt، goimports، errcheck، govet، ineffassign، staticcheck، unused)
make kong-validate          # اعتبارسنجی kong/kong.yml درون کانتینر Kong
make kong-reload            # راه‌اندازی مجدد Kong در حالت بدون دیتابیس پس از تغییر kong/kong.yml
```

---

## ۶. ماتریس پیکربندی محیط و زمان اجرا

هر میکروسرویس تنظیمات محلی خود را از فایل نادیده‌گرفته‌شده `services/<service>/config.env` (کپی‌شده از `services/<service>/config.env.sample`) بارگذاری می‌کند. در استقرارهای Docker Compose و Dokploy، فایل `docker-compose.yml` بازنویسی‌های زیرساخت مشترک (`env_file` و `environment`) را تزریق می‌نماید. هرگز اعتبارنامه‌های واقعی، کلیدهای خصوصی یا اسرار پرداخت را در مخزن کامیت نکنید.

| دامنه پیکربندی | متغیرهای محیطی | مقدار پیش‌فرض / نمونه و رفتار عملیاتی |
| :--- | :--- | :--- |
| **انتقال gRPC و TLS (`shared/pkg/grpc/tls.go`)** | `GRPC_TLS_ENABLED`، `GRPC_TLS_CERT_FILE`، `GRPC_TLS_KEY_FILE`، `GRPC_TLS_CA_FILE`، `GRPC_TLS_CLIENT_CERT_FILE`، `GRPC_TLS_CLIENT_KEY_FILE` | به‌صورت پیش‌فرض `GRPC_TLS_ENABLED=false` است (مسیر گواهی‌ها زیر `/certs/grpc/*.{crt,key}` تولیدشده با `scripts/generate-grpc-certs.sh`). هدف عملیاتی تحت `MR-CORE-04` ارتقا به `true` با TLS 1.3 و mTLS اجباری هم‌تراز با `security-http3-api` است. |
| **احراز هویت بین‌سرویسی** | `INTERNAL_SERVICE_SECRET` | در متادیتای gRPC با هدر `x-service-token` ارسال می‌شود (`change-me-in-production` در فایل‌های نمونه). باید از مدیر اسرار امن تزریق شده و در `MR-CORE-01` به هویت mTLS/JWT محدودشده مهاجرت کند. |
| **ماندگاری MySQL 8 و مهاجرت‌ها** | `MYSQL_ROOT_PASSWORD`، `MYSQL_DATABASE`، `MYSQL_USER`، `MYSQL_PASSWORD`، `DB_HOST`، `DB_PORT`، `DB_USER`، `DB_PASSWORD`، `DB_DATABASE`، `TZ`، `MIGRATE_DB_USER`، `MIGRATE_DB_PASSWORD`، `MIGRATE_FORCE`، `SKIP_MIGRATE` | پایگاه‌داده پیش‌فرض `metarang_db`، پورت `3306` و منطقه زمانی `TZ=Asia/Tehran` (برای انطباق تاریخ‌های جلالی و محلی با `NOW()` در MySQL). سرویس یک‌باره `migrate` پیش از شروع سرویس‌های وابسته به دیتابیس اجرا می‌شود؛ در محیط تولید `APP_ENV=production` و `MIGRATE_FORCE=1` الزامی است. |
| **کش Redis 7، Pub/Sub و محدودیت نرخ** | `REDIS_HOST`، `REDIS_PORT`، `REDIS_PASSWORD`، `REDIS_DB`، `REDIS_URL`، `REDIS_ADDR` | پورت پیش‌فرض `6379` و دیتابیس `0`. هنگام تنظیم `REDIS_PASSWORD`، سرور Redis با `--requirepass` اجرا شده و سرویس‌ها مقدار ایستا در `REDIS_URL` را خالی می‌گذارند تا `buildRedisURL` احراز هویت را اعمال کند. |
| **دروازه اعلامی Kong 3.0** | `KONG_PROXY_LISTEN`، `KONG_ADMIN_LISTEN`، `kong/kong.yml` | اجرای `kong:3.9.3` در حالت بدون دیتابیس؛ پروکسی روی `0.0.0.0:8000` گوش می‌دهد و API ادمین به `127.0.0.1:8001` درون کانتینر محدود است (روی میزبان افشا نمی‌شود). |
| **یکپارچه‌سازی‌های خارجی (`config.env.sample`)** | `OAUTH_SERVER_URL`، `OAUTH_CLIENT_ID`، `OAUTH_CLIENT_SECRET`، `KAVENEGAR_API_KEY`، `SMTP_*`، `PARSIAN_MERCHANT_ID`، `PARSIAN_PIN`، `SADAD_*`، `FTP_HOST`، `FTP_PORT`، `FTP_USER`، `FTP_PASSWORD`، `FTP_BASE_URL` | اتصال به **احراز هویت یکپارچه تونل زمان (SSO)**، پیامک کاوه‌نگار، ایمیل SMTP (در `make dev` به Mailpit روی `http://localhost:8025` و SMTP `:1025` هدایت می‌شود)، درگاه‌های پرداخت پارسیان/سداد و بک‌اند ذخیره‌سازی FTP. |
| **مشاهده‌پذیری (Sentry، Prometheus، Grafana)** | `SENTRY_DSN`، `METRICS_PORT`، `GF_SERVER_HTTP_PORT`، `GF_SERVER_ROOT_URL`، `ISTIO_METRICS_URL` | متغیر `SENTRY_DSN` ثبت خطا را از طریق `shared/pkg/sentry` فعال می‌کند؛ سرویس‌ها متریک‌های Prometheus را روی `METRICS_PORT=9090` ارائه می‌دهند؛ Prometheus (`127.0.0.1:9090`) و Grafana (`127.0.0.1:3001`) با ۵ دسته داشبورد آماده در `monitoring/grafana/dashboards/` عرضه می‌شوند. |

---

## ۷. حاکمیت **دروازه‌های چهارگانه بدون استثنای `ci-actions@v2`**

تمامی درخواست‌های کشش (`Pull Request`) به شاخه‌های `main` یا `staging` از طریق `.github/workflows/metarang-core.yml` با فراخوانی `WORLD-OF-METARANG/ci-actions@v2` از **۴ دروازه سخت و بدون استثنا** عبور می‌کنند:

1. **`governance` (`reusable-pr-governance.yml@v2`):** الزام به پیام کامیت استاندارد (`Conventional Commits` نظیر `feat(auth): ...` یا `docs(core-microservices): ...`)، امضای حقوقی `git commit -s` (DCO)، شناسه شهروندی معتبر (`HM-\d{4,10}`)، اتصال به `Task-UID` در `WORLD-OF-METARANG/task-hub` و تیک‌خوردن تعهدنامه DCO و مجوز `GNU AGPL-3.0` در قالب چهاربخشی دوزبانه PR.
2. **`auto-ci` (`reusable-auto-ci.yml@v2`) و `domain-pr-gates` (`reusable-domain-pr-gates.yml@v2`):** اجرای بیلد Go برای سرویس‌های تغییریافته، تست‌های واحد و یکپارچه، بررسی تطابق پروتوباف/OpenAPI و اعتبارسنجی فایل‌های YAML/JSON (تغییر در `shared/` تست کامل شبکه سرویس‌ها را فعال می‌کند).
3. **`security-gate` (`reusable-security-gate.yml@v2`):** اسکن اسرار با Gitleaks، تحلیل ایستا با Semgrep SAST، بررسی آسیب‌پذیری کانتینر و وابستگی با Trivy، الزام پایان خط `LF` (`\n`)، پین‌کردن ۴۰ کاراکتری Commit SHA برای اکشن‌های شخص ثالث، ارسال صریح اسرار (ممنوعیت مطلق `secrets: inherit`) و ممنوعیت بدون استثنای دستورات سرکوب درون‌کدی تحلیل ایستا یا اسکنر اسرار.
4. **`ai-spec-gate` (`reusable-ai-spec-gate.yml@v2`):** اجرای `gemini-spec-hard-gate` برای راستی‌آزمایی انطباق دقیق تغییرات با مشخصات ایشوی متصل در `task-hub`.

> **یادداشت ممیزی فعال دروازه CI (`SEC-CORE-07` / `MR-CORE-05-CI-GOVERNANCE-AND-DOC-PARITY`):** خط `37` فایل `.github/workflows/metarang-core.yml` در حال حاضر `ai-spec-gate.needs: [governance]` را بدون `security-gate` تعریف کرده است (که می‌تواند منجر به برخورد محدودیت نرخ `429` در Gemini با `security-gate` شود) و خطوط `16–20` مجوزهای `write` گسترده در سطح کل ورک‌فلو دارند. اصلاح هر دو مورد در بسته کاری `MR-CORE-05` صف‌بندی شده است.

---

## ۸. جریان کار Issue-First در `task-hub` و ثبت امتیاز XP

کامیت مستقیم روی شاخه `main` اکیداً ممنوع است. تمامی مشارکت‌های معماری، امنیتی، میکروسرویسی و مستندسازی برای ثبت امتیاز راستی‌آزمایی‌شده در **دفترکل منصفانه امتیاز XP و رزومه بین‌المللی** از پروتکل Issue-First پیروی می‌کنند:

1. **دریافت تسک مصوب در `task-hub`:** کار را از یک `Task-UID` فعال در [`WORLD-OF-METARANG/task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) آغاز کنید — از جمله همگام‌سازی مستندات موج ۳ (`MR-README-03-WAVE3` · ایشوی والد [`task-hub#106`](https://github.com/WORLD-OF-METARANG/task-hub/issues/106) · زیر‌ایشوی متصل [`core-microservices#247`](https://github.com/WORLD-OF-METARANG/core-microservices/issues/247)) یا نقشه راه امنیتی و معماری مرحله ۶ (`MR-CORE-01` تا `MR-CORE-05`).
2. **اتصال زیر‌ایشو پیش از Push و بررسی شعاع انفجار:** پیش از پوش‌کردن هر شاخه، اطمینان یابید زیر‌ایشوی مخزن ایجاد، تخصیص‌داده، برچسب‌گذاری و از طریق API بومی Sub-Issues به ایشوی والد در `task-hub` متصل شده است. پیش از تغییر هر فایل `.proto`، مسیر Kong، جدول پایگاه‌داده یا قوانین احراز هویت/کیف‌پول، فایل‌های `AGENTS.md`، `GEMINI.md` و `code-graph/snapshots/repos/core-microservices.symbols.json` را برای اثر روی `shared-contracts`، `sso-core`، `security-http3-api`، `app-reactjs`، `web-nextjs` و `ai-mcp-server` بررسی کنید.
3. **امضای DCO، مستند تحویل دوزبانه و هم‌ترازی ۷ زبانه:** تمام کامیت‌ها را با `git commit -s` امضا کنید، هم‌ترازی کامل ۷ زبانه `README.md` (`en`، `fa`، `ar`، `ru`، `zh`، `tr`، `ja`) را حفظ نمایید، مستند تحویل دوزبانه (انگلیسی + فارسی) را در `docs/tasks/<TASK-UID>/README.md` ثبت کنید و قالب ۴ بخشی PR را با `Task-UID`، `Citizen-ID`، `Parent Hub Issue` و `Closes WORLD-OF-METARANG/core-microservices#<issue>` تکمیل نمایید.
4. **پیوند به هر ۵ خزانه حاکمیتی (Governance Vaults):**
   - **خزانه ۱ — پرونده کالبدشکافی فنی (`audit-engine`):** [`audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md`](https://github.com/WORLD-OF-METARANG/audit-engine/blob/main/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md)
   - **خزانه ۲ — اسنپ‌شات نمادهای AST (`code-graph`):** [`code-graph/snapshots/repos/core-microservices.symbols.json`](https://github.com/WORLD-OF-METARANG/code-graph/blob/main/snapshots/repos/core-microservices.symbols.json)
   - **خزانه ۳ — راهنمای استاندارد ایجنت هوش مصنوعی (`repo-topology`):** [`repo-topology/topology/agents-guides/core-microservices.GEMINI.md`](https://github.com/WORLD-OF-METARANG/repo-topology/blob/main/topology/agents-guides/core-microservices.GEMINI.md)
   - **خزانه ۴ — منشور معماری اجرایی (`executive-specs`):** [`executive-specs/architecture/dossiers/backend-distributed/core-microservices-charter.md`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/architecture/dossiers/backend-distributed/core-microservices-charter.md)
   - **خزانه ۵ — پرونده دانش GEO و خزنده‌های هوش مصنوعی (`metarang-media`):** [`metarang-media/geo-dossiers/core-microservices.md`](https://github.com/WORLD-OF-METARANG/metarang-media/blob/main/geo-dossiers/core-microservices.md)

---

<!-- METARANG-GOV-GRAPH:START -->
## گراف زندهٔ حاکمیت، توپولوژی میان‌مخزنی و گوگل‌شیت مرکزی

![GOV-STAGE-11](https://img.shields.io/badge/GOV--STAGE--11-staging_%E2%86%92_Dokploy_%2B_k6_%E2%86%92_main-0ea5e9)

- **نقش رسمی و لایهٔ معماری:** `core-microservices` · `backend` / `backend-distributed` (`ci_profile: golang`) — Go & gRPC hyperscale core backend microservices for citizen economy & land | میکروسرویس‌های هسته Go و gRPC برای اقتصاد، اراضی و سرویس‌های متارنگ
- **مسیر تحویل GOV-STAGE-11:** `staging -> Dokploy Stage + Grafana k6 (AUD-05) -> main` (`dokploy_stage_enabled: true`)
- **مخزن‌های صفحهٔ کنترل حاکمیت:** [`.github`](https://github.com/WORLD-OF-METARANG/.github) · [`task-hub`](https://github.com/WORLD-OF-METARANG/task-hub) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`executive-specs`](https://github.com/WORLD-OF-METARANG/executive-specs) · [`repo-topology`](https://github.com/WORLD-OF-METARANG/repo-topology) · [`code-graph`](https://github.com/WORLD-OF-METARANG/code-graph) · [`audit-engine`](https://github.com/WORLD-OF-METARANG/audit-engine) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`github-bale-router`](https://github.com/WORLD-OF-METARANG/github-bale-router) · [`core-algorithms`](https://github.com/WORLD-OF-METARANG/core-algorithms) · [قانون اساسی زنده `v2.3.0`](https://github.com/WORLD-OF-METARANG/executive-specs/blob/main/constitution/governance-constitution.json)
- **تأمین‌کنندگان بالادستی:** [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`ci-actions`](https://github.com/WORLD-OF-METARANG/ci-actions) · [`shared-contracts`](https://github.com/WORLD-OF-METARANG/shared-contracts) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **مصرف‌کنندگان پایین‌دستی (همتایان `LOCKSTEP`):** [`admin-panel`](https://github.com/WORLD-OF-METARANG/admin-panel) · [`ai-mcp-server`](https://github.com/WORLD-OF-METARANG/ai-mcp-server) · [`app-reactjs`](https://github.com/WORLD-OF-METARANG/app-reactjs) · [`contracts-citizen-levels`](https://github.com/WORLD-OF-METARANG/contracts-citizen-levels) · [`faqhub-api`](https://github.com/WORLD-OF-METARANG/faqhub-api) · [`sso-core`](https://github.com/WORLD-OF-METARANG/sso-core) · [`web-nextjs`](https://github.com/WORLD-OF-METARANG/web-nextjs) · [`world-3d-server`](https://github.com/WORLD-OF-METARANG/world-3d-server)
- **الگوریتم‌های ثبت‌شدهٔ هسته (`GOV-ALGO-10`):** [`ALG-TOK-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/features-service/internal/service/feature_pricing_service.go#L44-L110) (UpdateFeaturePricing) · [`ALG-TOK-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/commercial-service/internal/service/income_spending_calculator.go#L60-L70) (CalcIncomeBuckets) · [`ALG-XP-06`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/levels-service/internal/service/level_service.go#L54-L91) (GetUserLevel) · [`ALG-XP-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/dynasty-service/internal/service/dynasty_service.go#L43-L87) (CreateDynasty) · [`ALG-SEC-07`](https://github.com/WORLD-OF-METARANG/core-microservices/blob/main/services/websocket-gateway/internal/hub/hub.go#L161-L163) (ServeHTTP) · [رجیستری مرکزی](https://github.com/WORLD-OF-METARANG/core-algorithms/blob/main/catalog/algorithms-registry.json)
- **گوگل‌شیت مرکزی ۱۰ تبه (لینک‌های مستقیم عمومی با سطح Commenter):** [1. `Discussions_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1003#gid=1003) · [2. `Repo_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=0#gid=0) · [3. `Issues_Queue`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1002#gid=1002) · [4. `Dashboard_Summary`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1001#gid=1001) · [5. `Repo_Readmes_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=656180027#gid=656180027) · [6. `Org_Audit_Snapshots`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1005#gid=1005) · [7. `Contributors_Master`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=483767247#gid=483767247) · [8. `Forensic_Bugs_Tracker`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=491700838#gid=491700838) · [9. `Historical_Tasks_Catalog`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=25717900#gid=25717900) · [10. `Core_Algorithms_Registry`](https://docs.google.com/spreadsheets/d/1kl5UEoJtUgxh6dbB0bJGO4TcqtfdxfSO4j-r-L9JrFk/edit?usp=sharing&gid=1804485187#gid=1804485187)
<!-- METARANG-GOV-GRAPH:END -->

</div>
