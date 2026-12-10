# MAS-JobScout — External Job Sources Catalog (30+ Sources Evaluated)

This catalog documents the expanded multi-source job discovery strategy for **MAS-JobScout**, extending the original `JuanFranCrater/job-scout` sources with additional **live-verified, keyless public JSON APIs**, **direct corporate ATS boards**, **public RSS/XML feeds**, and **optional keyed free-tier APIs**.

> **Compliance Law:** MAS-JobScout strictly consumes documented public APIs, RSS/XML feeds, and user-authorized read-only OAuth integrations. Sources gated by Cloudflare challenges, CAPTCHAs, or login walls are never bypassed.

---

## Tier 1 — Live-Verified Keyless Public JSON APIs (Native Bindu `rest-reactor`)

All **17 sources** below were live-probed (`HTTP 200`, `application/json`, zero authentication required) and are wired directly into [`poc_rest_reactor_config.json`](../poc_rest_reactor_config.json).

### 1A. Global & Regional Remote / Tech Job Boards (11 Reactors)

| Reactor ID | Feed Name | Endpoint | Coverage | New vs. Original? | Highlights |
| :--- | :--- | :--- | :--- | :---: | :--- |
| `jobscout-rest-himalayas` | `himalayas` | `https://himalayas.app/jobs/api?limit=20&offset={idx}` | Global Remote | **NEW** | Rich structured fields: `minSalary`, `maxSalary`, `currency`, `seniority`, `locationRestrictions`, `timezoneRestrictions`, `categories`. |
| `jobscout-rest-devitjobs-us` | `devitjobs_us` | `https://devitjobs.us/api/jobsLight` | US / Remote Tech | **NEW** | Structured salary bands, tech stack tags, and **WGS84 `latitude`/`longitude`** for Geo-Locagram. |
| `jobscout-rest-hn-algolia` | `hn_algolia` | `https://hn.algolia.com/api/v1/search_by_date?tags=job&hitsPerPage=20` | Global / YC Startups | **NEW** | Direct startup engineering roles from Hacker News Jobs / Y Combinator companies. |
| `jobscout-rest-remotive` | `remotive` | `https://remotive.com/api/remote-jobs?category={cat}&limit=20` | Global Remote | Original | Clean categorized remote feed (`software-dev`, `data`, `devops-sysadmin`, `product`, `qa`, `marketing`). |
| `jobscout-rest-jobicy` | `jobicy` | `https://jobicy.com/api/v2/remote-jobs?count=20&geo={geo}` | Global / EMEA / US | Original | Geo-filtered remote listings (`emea`, `usa`, `spain`, `uk`, `germany`, `france`, `canada`). |
| `jobscout-rest-arbeitnow` | `arbeitnow` | `https://www.arbeitnow.com/api/job-board-api` | Europe / DACH / Remote | Original | Direct ATS-backed European tech listings with `remote` boolean and visa sponsorship hints. |
| `jobscout-rest-remoteok` | `remoteok` | `https://remoteok.com/api` | Global Remote | Original | High-volume remote tech board with `salary_min`/`salary_max`, tags, and direct `apply_url` (index `0` is legal metadata; jobs start at index `1`). |
| `jobscout-rest-workingnomads` | `workingnomads` | `https://www.workingnomads.com/api/exposed_jobs/` | Global Remote | Original | Curated remote listings across engineering, data, product, and design. |
| `jobscout-rest-landingjobs` | `landingjobs` | `https://landing.jobs/api/v1/jobs?limit=20` | Europe (PT/ES/DE/NL/UK) | Original | European tech roles with `currency_code`, `relocation_paid`, and structured requirements. |
| `jobscout-rest-germantechjobs` | `germantechjobs` | `https://germantechjobs.de/api/jobsLight` | Germany / EU Remote | Original | Full salary transparency + **WGS84 `latitude`/`longitude`** + tech stack. |
| `jobscout-rest-swissdevjobs` | `swissdevjobs` | `https://swissdevjobs.ch/api/jobsLight` | Switzerland / EU Remote | Original | Swiss tech roles (CHF) + **WGS84 `latitude`/`longitude`** + tech stack. |

### 1B. Direct Corporate ATS Public JSON APIs (6 Reactors, Parameterized by `company_slug`)

Querying ATS endpoints directly eliminates spam aggregators and provides authoritative company names and publication timestamps.

| Reactor ID | Feed Name | Endpoint Template | New vs. Original? | Example Slugs |
| :--- | :--- | :--- | :---: | :--- |
| `jobscout-rest-ats-rippling` | `rippling` | `https://api.rippling.com/platform/api/ats/v1/board/{slug}/jobs` | **NEW** | `rippling`, modern high-growth SaaS companies |
| `jobscout-rest-ats-greenhouse` | `greenhouse` | `https://boards-api.greenhouse.io/v1/boards/{slug}/jobs?content=true` | Original | `stripe`, `anthropic`, `cloudflare`, `datadog`, `figma`, `gitlab`, `vercel`, `wise`, `cabify`, `wallapop` |
| `jobscout-rest-ats-ashby` | `ashby` | `https://api.ashbyhq.com/posting-api/job-board/{slug}?includeCompensation=true` | Original | `linear`, `openai`, `cursor`, `perplexity`, `supabase`, `posthog`, `n8n`, `notion`, `elevenlabs`, `deel` |
| `jobscout-rest-ats-lever` | `lever` | `https://api.lever.co/v0/postings/{slug}?mode=json&limit=20` | Original | `spotify`, `palantir`, `blablacar`, `jobandtalent`, `shieldai` |
| `jobscout-rest-ats-workable` | `workable` | `https://apply.workable.com/api/v1/widget/accounts/{slug}` | Original | `codurance` and regional tech consultancies |
| `jobscout-rest-ats-smartrecruiters` | `smartrecruiters` | `https://api.smartrecruiters.com/v1/companies/{slug}/postings?limit=20` | Original | `BoschGroup`, `Visa`, `Adidas`, `IKEA`, `Ubisoft` |

---

## Tier 1.5 — Official Keyless MCP, Additional ATS & Public RSS/XML Sources (`bindu-jobscout-plugin` BPR)

These sources are open and keyless, using **official MCP Streamable HTTP**, **XML/RSS**, or **1-to-N fan-out** inside [`bindu-jobscout-plugin`](../bindu-jobscout-plugin/README.md):

| Source | Format / Pattern | Coverage | Status / Notes |
| :--- | :--- | :--- | :--- |
| **HiringCafe Official MCP** (`hiringcafe_mcp`) | `POST https://hiringcafe.com/api/mcp` (`tools/call` → `search_jobs`) | Global ATS-direct jobs (millions of employer ATS postings) | **LIVE-VERIFIED & INTEGRATED (2026-12-10):** Official keyless Streamable HTTP MCP (`HTTP 200`, CORS `*`, *"Searching needs no account"*). Returns structured job cards + markdown details with salary, workplace type, seniority, and direct links. |
| **Recruitee ATS** | `GET https://{slug}.recruitee.com/api/offers/` | European scale-ups | Keyless JSON per active tenant slug (high European adoption). |
| **Pinpoint ATS** | `GET https://{slug}.pinpointhq.com/postings.json` | UK / EU / US scale-ups | Keyless JSON per active tenant slug. |
| **Workday CXS** | `POST https://{tenant}.wd{x}.myworkdayjobs.com/wday/cxs/{tenant}/{site}/jobs` | Fortune 500 & large enterprises | Public career portal JSON endpoint (requires strict rate limiting). |
| **Personio XML** | `GET https://{slug}.jobs.personio.de/xml?language=en` | DACH & EU SMEs / scale-ups | Public XML feed — ideal for XML-to-MQTT bridge. |
| **Teamtailor RSS** (`teamtailor_rss`) | `GET https://{slug}.teamtailor.com/jobs.rss` | Spain, Nordics, Europe | **INTEGRATED:** Public RSS feed with `<tt:location>` and `<tt:remoteStatus>` tags. |
| **WeWorkRemotely RSS** (`weworkremotely_rss`) | `GET https://weworkremotely.com/categories/remote-programming-jobs.rss` | Global Remote | **INTEGRATED:** Public RSS feed (Programming, Product, DevOps, Design). |
| **RealWorkFromAnywhere RSS** (`realworkfromanywhere_rss`) | `GET https://www.realworkfromanywhere.com/rss.xml` | Global 100% Async Remote | **INTEGRATED:** Public RSS feed. |
| **Remotive / HN Who's Hiring Monthly** | Algolia comment search on monthly *"Ask HN: Who is hiring?"* threads | Global Startups | Structured parsing of monthly direct-from-founder posts. |

---

## Tier 1.6 — Open Keyless Startup Funding Feeds (`CompanyFundingSignal@1.0.0`, Sovereign Crunchbase Alternative)

To detect imminent startup hiring intent **without** paying for Crunchbase Enterprise APIs, [`bindu-jobscout-plugin`](../bindu-jobscout-plugin/README.md) sweeps live-verified, keyless public venture RSS feeds (`FundingSweepRequest@1.0.0` + daily `07:00 UTC` cron) and emits `CompanyFundingSignal@1.0.0`. Downstream, `jobscout-scoring-fusion` applies a deterministic **`+5.0` score boost** (clamped `0–100`) to eligible roles at companies funded within the last 90 days and exposes `ats_hint_slug` leads:

| Feed Key | Source | Endpoint | Live Probe (`2026-12-10`) |
| :--- | :--- | :--- | :---: |
| `techcrunch_venture_rss` | **TechCrunch Venture** | `https://techcrunch.com/category/venture/feed/` | **HTTP 200 RSS 2.0** |
| `eu_startups_rss` | **EU-Startups** | `https://www.eu-startups.com/feed/` | **HTTP 200 RSS 2.0** |
| `crunchbase_news_rss` | **Crunchbase News (Editorial RSS)** | `https://news.crunchbase.com/feed/` | **HTTP 200 RSS 2.0** |
| `sifted_rss` | **Sifted (European Tech)** | `https://sifted.eu/feed` | **HTTP 200 RSS 2.0** |

---

## Tier 2 — Free-Tier Keyed APIs (Bindu `secrets` Vault Required)

Easily added as declarative `rest-reactor` entries using `"secret:API_KEY_NAME"` (zero plaintext credentials):

| Source | Auth Mechanism | Coverage | Why Add It |
| :--- | :--- | :--- | :--- |
| **USAJOBS API** | `Authorization-Key: secret:USAJOBS_API_KEY` + `User-Agent` | United States (Federal / GovTech) | Authoritative, high-salary public-sector roles with exact GS bands. |
| **Adzuna API** | `app_id` + `app_key` (`secret:ADZUNA_APP_KEY`) | 16+ countries (ES, UK, US, DE, FR, NL, AU, CA...) | Strong local-city coverage and salary histograms across Europe & US. |
| **Jooble API** | `POST https://jooble.org/api/{key}` (`secret:JOOBLE_API_KEY`) | 60+ countries | Wide regional coverage (filter downstream through `jobscout-relevance-gate` anti-aggregator checks). |
| **Reed UK API** | HTTP Basic (`secret:REED_API_KEY`) | United Kingdom | High-signal UK permanent & hybrid tech roles with salary bands. |
| **France Travail API** | OAuth2 Client Credentials | France / Francophone EU | Official French public employment agency API. |
| **Findwork.dev API** | Bearer Token (`secret:FINDWORK_API_KEY`) | Global Software Engineering | Aggregates HN, Reddit, and direct startup boards into clean JSON. |

---

## Tier 3 — User-Authorized & Specialized MQTT Bridges

| Source | Mechanism | Output MessageType | Notes |
| :--- | :--- | :--- | :--- |
| **Gmail Read-Only Sync** | OAuth `gmail.readonly` (read-only scope, token stored outside Git) | `RawApplicationEmail@1.0.0` + `RawJobPosting@1.0.0` (from job alert emails) | Feeds `jobscout-email-classifier` to keep `ApplicationRecord` synced over 60 days. |
| **EURES European Portal** | Official EU search engine payload bridge | `RawJobPosting@1.0.0` | Cross-border EU/EEA mobility and public-sector roles. |
| **LinkedIn Public Guest Endpoints** | Rate-limited HTTP bridge with circuit-breaker | `RawJobPosting@1.0.0` | Must respect strict pacing and halt on HTTP 429/999; never bypass authwalls. |

---

## Live Probe Exclusions & Career Platform Evaluation (`2026-12-08` – `2026-12-10`)

During live endpoint verification and ecosystem evaluation:
- **HiringCafe (`hiring.cafe`)**: **INTEGRATED** via its official keyless MCP endpoint (`https://hiringcafe.com/api/mcp`) inside `bindu-jobscout-plugin` (`hiringcafe_mcp`). Internal web scraping endpoints are never used.
- **Levels.fyi (`levels.fyi`)**: No free public JSON API (internal frontend payloads are obfuscated/encrypted; official API/MCP is commercial/enterprise). Replaced sovereignly via Zero-RAG peer salary benchmarking in `jobscout-scoring-fusion` (`market_salary_context`) + `jobscout-interview-prep-gate` (`market_salary_benchmarks`), with optional Tier 2 Adzuna/commercial API support via Bindu `secrets`.
- **Wellfound (`wellfound.com`)**: Legacy `api.angel.co` deprecated; no public RSS; `/graphql` aggressively protected by Cloudflare challenges (`HTTP 403`). Never bypassed — ingest via user-configured **Gmail Read-Only Sync** job alerts alongside open startup sources (`hn_algolia`, Ashby, Greenhouse, Lever).
- **Crunchbase (`crunchbase.com`)**: Free API tier eliminated; Crunchbase Pro web seats exclude API access; funding endpoints require Enterprise licensing. Replaced sovereignly by `FundingSweepRequest` → `CompanyFundingSignal` using live-verified open RSS feeds (`TechCrunch Venture`, `EU-Startups`, `Crunchbase News`, `Sifted`).
- **Finsmes (`finsmes.com/feed`)**: Returned `HTTP 403` Cloudflare challenge on `2026-12-10` — excluded cleanly per compliance guardrails.
- **Teal (`tealhq.com`) & Hiremate (`hiremate.io`)**: Consumer SaaS / desktop apps with no open developer API. Their highest-value career-intelligence features are implemented natively and sovereignly inside MAS-JobScout v1.1.0: ATS skill-gap extraction (`missing_keywords_csv`, `ats_gap_notes`), reactive CV tailoring on `shortlisted` (`jobscout-shortlist-prep-gate` → `jobscout-cv-tailor` → `TailoredCVSuggestions`), and automated interview + salary negotiation prep on `in_process` (`jobscout-interview-prep-gate` → `jobscout-interview-prep` → `InterviewPrepBrief`).
- **The Muse (`themuse.com/api/public/jobs`)**: Returned `HTTP 404` HTML on public endpoint without updated route/key — deferred pending API v2 verification.
- **Bundesagentur für Arbeit (`rest.arbeitsagentur.de`)**: Returned `HTTP 403` with legacy public key — requires current portal credential headers (classified as Tier 2).
- **DevITjobs UK (`devitjobs.uk/api/jobsLight`)**: Returned HTML rather than JSON on probe; **`devitjobs.us`** and **`devitjobs.com`** returned `HTTP 200` JSON (`1,784` live jobs) and are enabled in Tier 1.
- **Tecnoempleo / InfoJobs**: Protected by Cloudflare/bot challenges or closed OAuth partner APIs — never bypassed; ingest via Gmail job alert emails instead.
