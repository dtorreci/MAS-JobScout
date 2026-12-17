# MAS-JobScout — Sovereign Career Intelligence Multi-Agent System

[![Bindu Fabric](https://img.shields.io/badge/Bindu%20Fabric-v0.52.520-0f766e.svg)](#)
[![Release](https://img.shields.io/badge/MAS--JobScout-v1.1.0-1d4ed8.svg)](#)
[![AI Runtime](https://img.shields.io/badge/AI-100%25%20Local%20Ollama-15803d.svg)](#5-privacy-first-multi-friend-sharing-zero-raw-cv-portal--cli)
[![Privacy](https://img.shields.io/badge/CV%20Storage-Zero%20Raw%20CVs%20Persisted-047857.svg)](#6-security--privacy-guarantees)
[![Portal UI](https://img.shields.io/badge/Web%20Portal-Auto%20ES%20%2F%20EN-6d28d9.svg)](#5-privacy-first-multi-friend-sharing-zero-raw-cv-portal--cli)

**A declarative, privacy-first Career Intelligence Multi-Agent System built on Bindu Sovereign AI Fabric (`v0.52.520`) — reinventing [`JuanFranCrater/job-scout`](https://github.com/JuanFranCrater/job-scout) with deterministic CEL gates, 100% local Ollama inference, HiringCafe official keyless MCP, open startup funding signals, a reactive Post-Match Copilot, and an owner-isolated bilingual (`ES/EN`) web portal.**

---

## 1. Key Capabilities (v1.1.0)

- **Deterministic Sandwich (`CEL/BPR -> Local AI -> CEL`):** Every job posting passes a sub-millisecond compiled Google CEL + Zero-RAG SQL filter (`jobscout-relevance-gate`) that drops spam aggregators, rejected titles, former employers, 60-day active applications, 30-day triaged URLs, and 14-day scored URLs **before spending a single LLM token**.
- **17 Live-Verified Keyless REST Pollers + HiringCafe Official Keyless MCP:** Native Bindu Tier 1 REST Reactors across **11 global/EU remote & tech boards** and **6 direct corporate ATS APIs** (Greenhouse, Ashby, Lever, Workable, SmartRecruiters, Rippling), paired with [`bindu-jobscout-plugin`](./bindu-jobscout-plugin/README.md) (`runtime: "bpr"`, Go) integrating **HiringCafe's official keyless MCP (`https://hiringcafe.com/api/mcp`)**, RSS/XML job feeds, and 1-to-N batch fan-out. See [`docs/JOB_SOURCES_CATALOG.md`](./docs/JOB_SOURCES_CATALOG.md).
- **Sovereign Startup Funding Radar & Salary Comps:** Open venture RSS sweeps (`TechCrunch Venture`, `EU-Startups`, `Crunchbase News`, `Sifted`) emit `CompanyFundingSignal@1.0.0`. `jobscout-scoring-fusion` applies a deterministic **`+5.0` hiring-intent boost** for recently funded companies (90-day window) and enriches every opportunity with Zero-RAG peer salary benchmarks (`market_salary_context`).
- **100% Local Ollama Perceptual AI + Phase 2 Post-Match Copilot:** Five constrained Semantic AI Reactors (`qwen2.5-coder:0.5b` or any local Ollama model via `secret:OLLAMA_LOCAL_KEY` — zero cloud LLM forwarding):
  - `jobscout-cv-profiler` → extracts structured ground terms (never mutates master state directly).
  - `jobscout-semantic-reviewer` → evaluates work-model truth, language/freelance fit, and **ATS keyword gaps** (`missing_keywords_csv`, `ats_gap_notes`).
  - `jobscout-email-classifier` → tracks email replies (`applied`, `viewed`, `in_process`, `rejected`, `ignore`).
  - `jobscout-cv-tailor` → automatically triggered when you click **Shortlist**, emitting `TailoredCVSuggestions@1.0.0` (headline, bullet rewrites, ATS keywords, gap mitigation).
  - `jobscout-interview-prep` → automatically triggered when an application enters `in_process` / **Interview**, emitting `InterviewPrepBrief@1.0.0` (technical & behavioral questions, gap defense, funding context, and salary negotiation anchors).
- **Privacy-First Multi-Friend Portal & Local CLI ([`tools/`](./tools/README.md)):**
  - **`jobscout-gateway`**: Private web portal (`127.0.0.1:8788`, ready for Cloudflare Tunnel) with **auto-detected browser language (`ES / EN`) + manual `🌐 ES / EN` switch**, Zero-CV web form, live discovery funnel, one-click triage (`Shortlist`, `Applied`, `Interview`, `Hide`), **Funding Radar**, **CV Tailoring**, **Interview Prep**, **Tracker & Follow-Ups**, and one-click **Right to Be Forgotten** (`Wipe / Anonymize My Profile`).
  - **`jobscout-push`**: Cross-platform local Go CLI (Linux/macOS/Windows) that parses PDFs **locally on the candidate's machine**, deterministically strips PII (name, email, phone, DNI/NIE/SSN, IBAN, address, DOB, social URLs, secrets), defaults to `--privacy-strict` (zero free-form CV text uploaded), and supports `--dry-run --print-json`.
- **10 Native Bindu Console Dashboards & Geo-Locagram Map:** Live ranked feed, score distribution, discovery funnel, application tracker, follow-up queue, triage log, WGS84 Geo-Locagram map, funding signals, CV tailoring queue, and interview prep hub.

---

## 2. End-to-End Event DAG

```mermaid
flowchart TD
    subgraph Onboarding["Privacy-First Onboarding (Zero Raw CVs Persisted)"]
        GW["jobscout-gateway (Zero-CV ES/EN Portal)<br/>or jobscout-push --privacy-strict (Local CLI)"]
        CVREQ["CandidateCVFileRequest@1.0.0<br/>(persist: false)"]
        BPR_CV["bindu-jobscout-plugin (Go BPR)<br/>Pure-Go PDF Extractor"]
        RAWCV["RawCVSubmission@1.0.0<br/>(persist: false)"]
        AI_CV["jobscout-cv-profiler (Local Ollama)"]
        CVEX["CVExtractedProfile@1.0.0<br/>(persist: false)"]
        MAT_CV["jobscout-profile-materializer (CEL)<br/>$producer = candidate_id"]
        PROF["CandidateProfile@1.0.0<br/>(Digital Twin, retention=1)"]
    end

    subgraph Ingress["Discovery Ingress (17 REST Reactors + Go BPR Plugin)"]
        TRIG["JobFeedPollTrigger@1.0.0"]
        SWEEP["JobSweepRequest / FundingSweepRequest"]
        REST17["17 Keyless Tier 1 REST Reactors<br/>11 Remote/Tech Boards + 6 Corporate ATS"]
        BPR_SWEEP["bindu-jobscout-plugin (Go BPR v1.1.0)<br/>HiringCafe MCP · JSON/ATS · RSS · Open Funding RSS"]
        RAW["RawJobPosting@1.0.0"]
        FUND["CompanyFundingSignal@1.0.0"]
        MAIL_RAW["RawApplicationEmail@1.0.0"]
        DISP["JobDispositionEvent@1.0.0<br/>(shortlisted / applied / interview_booked / hidden)"]
    end

    subgraph Gate["Zero-AI Relevance & 3-Layer Zero-RAG Dedup Gate (CEL)"]
        REL["jobscout-relevance-gate<br/>Anti-Aggregator · Former Employer · Region/Model<br/>60d Applied · 30d Triaged · 14d Scored Dedup"]
        QUAL["QualifiedJobCandidate@1.0.0<br/>(heuristic_score >= 50.0)"]
    end

    subgraph AI["Perceptual AI (100% Local Ollama Ground-Term Extractors)"]
        AI_JOB["jobscout-semantic-reviewer<br/>Work-Model · Language · ATS Skill Gaps"]
        VERD["JobAISemanticVerdict@1.0.0"]
        AI_MAIL["jobscout-email-classifier"]
        MAIL_V["EmailClassificationVerdict@1.0.0"]
    end

    subgraph Core["Post-AI Deterministic CEL Core (ZERO AI)"]
        FUS["jobscout-scoring-fusion<br/>0.65 AI + 0.35 Heuristic +5 Funded Boost + Salary Comps"]
        SCORED["ScoredJobOpportunity@1.0.0"]
        ALERT_R["jobscout-alert-dispatcher -> jobscout-email-alert-bridge"]
        APP_R["jobscout-triage-to-application / jobscout-application-gate"]
        APP["ApplicationRecord@1.0.0<br/>($producer = candidate_id:company_key)"]
        FUP["jobscout-followup-scheduler -> SystemCronJob -> ApplicationFollowUpDue"]
        GEO["jobscout-geolocagram-projector -> NodeGeoLocation (WGS84)"]
    end

    subgraph PostMatch["Phase 2 Reactive Post-Match Copilot"]
        SH_GATE["jobscout-shortlist-prep-gate (CEL) -> CVTailoringRequest"]
        AI_CVT["jobscout-cv-tailor (Local Ollama) -> TailoredCVSuggestions"]
        INT_GATE["jobscout-interview-prep-gate (CEL) -> InterviewPrepRequest"]
        AI_INT["jobscout-interview-prep (Local Ollama) -> InterviewPrepBrief"]
    end

    GW --> CVEX
    CVREQ --> BPR_CV --> RAWCV --> AI_CV --> CVEX --> MAT_CV --> PROF
    TRIG --> REST17 --> RAW
    SWEEP --> BPR_SWEEP --> RAW
    BPR_SWEEP --> FUND
    RAW --> REL
    PROF & APP & DISP & SCORED -.->|"Zero-RAG SQL"| REL
    REL --> QUAL --> AI_JOB --> VERD --> FUS --> SCORED
    FUND & SCORED -.->|"Zero-RAG Funding + Salary Comps"| FUS
    MAIL_RAW --> AI_MAIL --> MAIL_V --> APP_R --> APP
    DISP --> APP_R --> APP
    DISP -->|"shortlisted"| SH_GATE --> AI_CVT
    APP -->|"in_process"| INT_GATE --> AI_INT
    SCORED --> ALERT_R
    SCORED --> GEO
    APP --> FUP
```

---

## 3. Repository Structure

| Path | Bindu Level / Role | Description |
| :--- | :--- | :--- |
| [`poc_message_types.json`](./poc_message_types.json) | Level 0 — Schemas | 22 versioned application MessageTypes (including transient `persist: false` CV envelopes, funding signals, CV tailoring, and interview prep). |
| [`poc_cel_reactor_config.json`](./poc_cel_reactor_config.json) | Level 2 — CEL Kinetics | 12 deterministic Google CEL reactors (`relevance-gate`, `scoring-fusion`, `profile-materializer`, `application-gate`, `triage-to-application`, `alert-dispatcher`, `email-alert-bridge`, `followup-scheduler`, `followup-notifier`, `geolocagram-projector`, `shortlist-prep-gate`, `interview-prep-gate`). |
| [`poc_rest_reactor_config.json`](./poc_rest_reactor_config.json) | Level 2 — Tier 1 REST | 17 declarative keyless HTTP/JSON job pollers (11 public boards + 6 corporate ATS APIs). |
| [`poc_semantic_reactor_config.json`](./poc_semantic_reactor_config.json) | Level 2 — Perceptual AI | 5 constrained Semantic AI Reactors (`cv-profiler`, `semantic-reviewer`, `email-classifier`, `cv-tailor`, `interview-prep`) configured for 100% local Ollama via `secret:OLLAMA_LOCAL_KEY`. |
| [`poc_dashboards.json`](./poc_dashboards.json) | Level 2 — Console Views | 10 native Bindu Console dashboards. |
| [`bindu-jobscout-plugin/`](./bindu-jobscout-plugin/README.md) | Level 2 — Go BPR Plugin | Native Bindu BPR plugin (`v1.1.0`): pure-Go PDF extractor, HiringCafe official keyless MCP client, multi-source job fan-out, and open venture funding RSS sweeper. |
| [`solution.json`](./solution.json) | Level 3 — Solution Manifest | Declarative `MASSolutionSet` manifest (`jobscout-career-intelligence-mas@1.1.0`). |
| [`deploy_mas_solution.sh`](./deploy_mas_solution.sh) | Level 4 — Operations | Offline Preflight Validation Gate (`--dry-run`) + non-destructive live deployment (`* merge --yes`), vault secret bootstrap, BPR certify/apply, and solution registration. |
| [`tools/`](./tools/README.md) | Privacy Sharing Layer | Standalone Go module containing **`jobscout-gateway`** (bilingual `ES/EN` private web portal + owner-isolated Bindu proxy), **`jobscout-push`** (local PII-scrubbing CLI), and host setup scripts. |
| [`AGENTS.md`](./AGENTS.md), [`docs/`](./docs/ENGINEERING_HANDBOOK.md) | Architecture & Guardrails | Engineering handbook, mandatory Bindu architectural guardrails, and the verified 35+ external job-source evaluation catalog ([`docs/JOB_SOURCES_CATALOG.md`](./docs/JOB_SOURCES_CATALOG.md)). |

---

## 4. Quick Start (Bindu Host Operator)

### Prerequisites
- **Bindu Sovereign AI Fabric `v0.52.520`** (`bindu-root` + `bindu-studio` CLI).
- **Local Ollama** listening on `http://127.0.0.1:11434` with `qwen2.5-coder:0.5b` (or your preferred local model):
  ```bash
  ollama pull qwen2.5-coder:0.5b
  ```
- **Go 1.24+** (for building/testing `bindu-jobscout-plugin` and `tools/`).

### Step 1 — Offline Validation & Unit Tests (Zero Cluster Mutation)
```bash
# Validate all 22 schemas, 12 CEL reactors + dry-runs, 17 REST reactors, 5 AI reactors,
# 10 dashboards, BPR plugin (--strict), and solution.json (--strict)
./deploy_mas_solution.sh --dry-run

# Optional: also test live HTTP reachability of keyless REST sources
./deploy_mas_solution.sh --dry-run --with-rest-dry-run

# Run Go unit tests for the BPR plugin and privacy-first tools
(cd bindu-jobscout-plugin && go test -count=1 -v ./...)
(cd tools && go test -count=1 -v ./...)
```

### Step 2 — Non-Destructive Deployment to `bindu-root`
```bash
./deploy_mas_solution.sh --auth <console_user>:<console_password>
```
This automatically provisions `secret:OLLAMA_LOCAL_KEY`, merges all schemas/reactors/dashboards non-destructively (`* merge --yes`), certifies and applies `bindu-jobscout-plugin@1.1.0`, registers `solution.json`, and exports a sealed `solution.bundle.json`.

---

## 5. Privacy-First Multi-Friend Sharing (Zero-Raw-CV Portal & CLI)

Host a private, owner-isolated portal behind Cloudflare Tunnel (or any HTTPS reverse proxy) so friends can test **MAS-JobScout** without installing Bindu, without Bindu credentials, and **without ever uploading a raw CV**:

```bash
# 1. Install jobscout-gateway as a systemd --user service on 127.0.0.1:8788
#    (auto-fetches Bindu CA & creates a least-privilege Bindu 'application' user)
export JOBSCOUT_PUBLIC_URL="https://jobscout.your-domain.example"
./tools/scripts/install_gateway_service.sh

# 2. Provision an isolated friend token (SHA-256 hash only, mode 0600, hot-reloaded)
./tools/scripts/add_owner.sh alice "Alice" ~/.config/jobscout-gateway/owners.json

# 3. Point your Cloudflare Tunnel / HTTPS proxy to http://127.0.0.1:8788

# 4. (Optional) Cross-compile jobscout-push binaries for Linux/macOS/Windows + SHA256SUMS.txt
./tools/scripts/build_release.sh v1.1.0

# 5. Monitor gateway access logs (never prints tokens, hashes, or profile content)
./tools/scripts/access_log.sh --follow
```

### Portal Highlights
- **Automatic Bilingual UI (`ES / EN`):** Detects `navigator.languages` on load (`es*` → Spanish, all others → English) with a persistent **`🌐 ES / EN`** header toggle.
- **Zero-CV Web Form:** Structured anonymous profile (roles, skills, country/remote regions, salary floor) — no PDF upload required.
- **Local CLI Option (`jobscout-push`):** Extracts skills from a local PDF with deterministic PII scrubbing and `--dry-run --print-json` audit before sending a single byte.
- **Live Funnel & Post-Match Copilot:** Real-time ingestion/CEL/Ollama funnel, one-click `Shortlist` (triggers **CV Tailoring**), `Applied` (tracks 60-day applications + follow-ups), `Interview` (triggers **Interview Prep** + salary strategy), and `Hide`.

See [`tools/README.md`](./tools/README.md) for the full **CV Data Transparency Matrix** and friend usage guide.

---

## 6. Security & Privacy Guarantees

1. **Zero Cloud LLM Forwarding:** All 5 AI reactors target local Ollama (`http://localhost:11434/v1/chat/completions`) and reference credentials strictly via `"secret:OLLAMA_LOCAL_KEY"`.
2. **Zero Raw CVs Persisted:** `CandidateCVFileRequest`, `RawCVSubmission`, and `CVExtractedProfile` are declared with `persist: false`. Double-layer PII scrubbing (client + gateway) strips emails, phones, DNI/NIE/SSN, IBANs, addresses, DOB, social URLs, and secrets.
3. **Strict Multi-Tenant Isolation:** Every friend authenticates with an opaque Bearer token stored only as SHA-256 (`owners.json`, mode `0600`). `jobscout-gateway` stamps `candidate_id` and `$group = "jobscout-<owner>"` server-side and restricts every read-only SQL query to that owner.
4. **Official Bindu Interfaces Only:** Never accesses Bindu's internal SQLite database directly; all reads/writes use official `bindu-studio`, Bindu TLS MQTT (`bindu/in`), and `POST /api/v1/messages/sql`.
5. **Respect Platform Boundaries:** Uses only documented keyless JSON/REST APIs, HiringCafe's official keyless MCP endpoint, and public RSS/XML feeds — zero anti-bot, login-wall, or CAPTCHA bypass.

---

## License

Required Notice: Copyright (c) 2026 dtorreci (https://github.com/dtorreci)

This project is licensed under the **PolyForm Noncommercial License 1.0.0** — see [LICENSE](LICENSE) or <https://polyformproject.org/licenses/noncommercial/1.0.0>.

For commercial licenses or permissions outside the noncommercial scope, please contact **dtorreci** via GitHub (<https://github.com/dtorreci>).
