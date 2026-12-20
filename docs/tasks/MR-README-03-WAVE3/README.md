# MR-README-03-WAVE3 — Full-Depth 7-Language `README.md` & Schema.org Sync (`core-microservices`)

## English Architecture & Handoff Summary

- **Task-UID:** `MR-README-03-WAVE3`
- **Citizen-ID:** `HM-2000001` (`@hosseinqadiri`)
- **Parent Hub Issue:** `WORLD-OF-METARANG/task-hub#106`
- **Linked Sub-Issue:** `WORLD-OF-METARANG/core-microservices#247`
- **Target Repository:** `WORLD-OF-METARANG/core-microservices` (`REPO-019`)
- **Audit Baseline:** `AUDIT-v2026.12.19-R3` · Baseline Commit `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` (`stage6-backend`)

### Deliverables
1. **Root English `README.md` (`en-US`, LTR):** Authored as a complete, code-grounded 8-section enterprise README synthesized directly from `audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md` and `technical-analysis.json`. Includes `<!-- METARANG-7LANG-HEADER-START --> ... <!-- METARANG-7LANG-HEADER-END -->` with `https://schema.org/SoftwareSourceCode` microdata (`version="AUDIT-v2026.12.19-R3"`), 3 live `audit-engine` SVG badges, 7-language switcher, explicit correction of the legacy README's erroneous `"Proprietary - metarang Platform"` license claim to **`GNU AGPL-3.0`** (`AGPL-3.0-only`), complete 16-service directory and gRPC/HTTP/Metrics port map (`go.work` Go 1.26.0), 2 `mermaid` architecture/sequence diagrams, key exported symbols table (`3,773` indexed symbols), `14/14` `.proto` & `openapi/openapi.yaml` contract parity + `0%` `CanonicalAuthBridgeService` & `security-http3-api` mTLS/HTTP3 verification matrix, transparent audit findings (`SEC-CORE-01..07`, `PERF-CORE-01`, `TEST-CORE-01`, `DEBT-CORE-01`), exact CLI/Makefile verification commands, runtime environment configuration matrix, 4-gate `ci-actions@v2` governance, and `task-hub` Issue-First workflow linking all 5 Governance Vaults.
2. **Full-Depth 6-Language Translations (`docs/i18n/`):** Complete, zero-summarization translations of all 8 sections, tables, Mermaid diagrams, and CLI blocks using the canonical MetaRang glossary:
   - `docs/i18n/README.fa.md` (`dir="rtl" lang="fa-IR"`, closing `</div>` at EOF)
   - `docs/i18n/README.ar.md` (`dir="rtl" lang="ar-SA"`, closing `</div>` at EOF)
   - `docs/i18n/README.ru.md` (`dir="ltr" lang="ru-RU"`)
   - `docs/i18n/README.zh.md` (`dir="ltr" lang="zh-CN"`)
   - `docs/i18n/README.tr.md` (`dir="ltr" lang="tr-TR"`)
   - `docs/i18n/README.ja.md` (`dir="ltr" lang="ja-JP"`)
3. **Scope Discipline & Zero-Override Compliance:** Documentation-only deliverable; zero production Go source files, `.proto` contracts, or GitHub Actions workflows modified; strict LF (`\n`) line endings enforced; zero inline static-analysis or secret-scanner suppression directives and zero hardcoded secrets.

### Local Verification Commands
```bash
# Documentation integrity checks (LF endings, header markers, RTL closures, word counts)
! grep -rn $'\r' README.md docs/i18n/README.*.md docs/tasks/MR-README-03-WAVE3/README.md
wc -w README.md docs/i18n/README.*.md

# Repository native Go 1.26.0 verification suite (for code PRs on Go 1.26.0 toolchain)
make test-unit
make test-services
make lint
make kong-validate
```

---

<div dir="rtl" lang="fa-IR">

## خلاصه فنی و تحویل تسک (فارسی)

- **شناسه تسک (`Task-UID`):** `MR-README-03-WAVE3`
- **شناسه شهروندی (`Citizen-ID`):** `HM-2000001` (`@hosseinqadiri`)
- **ایشوی والد:** `WORLD-OF-METARANG/task-hub#106`
- **زیر‌ایشوی مخزن:** `WORLD-OF-METARANG/core-microservices#247`
- **مخزن هدف:** `WORLD-OF-METARANG/core-microservices` (`REPO-019`)
- **نسخه بازرسی:** `AUDIT-v2026.12.19-R3` (کامیت پایه `0e66b3540b94a59cdce52fe5ea94067404e1f8f3` · مرحله `stage6-backend`)

### تحویل‌دادنی‌ها
1. **بازنویسی کامل `README.md` انگلیسی (`en-US`):** تدوین مستند جامع ۸ بخشی و کدبنیان برگرفته از پرونده کالبدشکافی فنی `audit-engine/catalog/backend-distributed/core-microservices/FORENSIC_DOSSIER.md` و `technical-analysis.json` شامل هدر میکرودیتای `Schema.org SoftwareSourceCode` (`version="AUDIT-v2026.12.19-R3"`)، سه نشان زنده `audit-engine`، سوییچر ۷ زبان، اصلاح صریح ادعای نادرست لایسنس `"Proprietary - metarang Platform"` به **`GNU AGPL-3.0`** (`AGPL-3.0-only`)، جدول کامل ۱۶ میکروسرویس و نقشه پورت‌های gRPC/HTTP/Metrics (`go.work` Go 1.26.0)، دو نمودار `mermaid`، جدول نمادهای صادرشده کلیدی (`3,773` نماد)، ماتریس تطابق `14/14` فایل `.proto` و `openapi/openapi.yaml` همراه با وضعیت `0%` سرویس `CanonicalAuthBridgeService` و انطباق `security-http3-api`، یافته‌های شفاف ممیزی (`SEC-CORE-01..07` و `PERF-CORE-01`)، دستورات دقیق CLI و Makefile، ماتریس متغیرهای محیطی، حاکمیت ۴ دروازه `ci-actions@v2` و پیوند به هر ۵ خزانه حاکمیتی.
2. **ترجمه کامل و هم‌عمق ۶ زبان (`docs/i18n/`):** ترجمه کامل هر ۸ بخش بدون خلاصه‌سازی یا حذف جدول، نمودار و دستورات CLI با بهره‌گیری از واژه‌نامه رسمی متارنگ در فایل‌های `README.fa.md` (`RTL`)، `README.ar.md` (`RTL`)، `README.ru.md` (`LTR`)، `README.zh.md` (`LTR`)، `README.tr.md` (`LTR`) و `README.ja.md` (`LTR`).
3. **انضباط محدوده و رعایت Zero-Override:** تحویل‌دادنی صرفاً مستندسازی بدون تغییر در کد Go یا ورک‌فلوها، با پایان خط `LF` قطعی و صفر دستور سرکوب اسکنر یا اسرار هاردکدشده.

</div>
