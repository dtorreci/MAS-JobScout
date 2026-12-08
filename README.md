# MAS-JobScout — Declarative Career Intelligence Multi-Agent System

**Reinventing [`JuanFranCrater/job-scout`](https://github.com/JuanFranCrater/job-scout) as a reactive, sovereign Multi-Agent System on Bindu Sovereign AI Fabric (`v0.52.520`).**

> **Status:** Architectural Draft v1.0.0 — offline-validated against `bindu-studio v0.52.520` (`message-types`, `cel-reactor`, `rest-reactor`, `semantic-ai-reactor`, `dashboard`, `plugin doctor --strict`, and `solution validate --strict`).

---

## 1. Why Reinvent Job Scout on Bindu?

The original `job-scout` executes as a local, sequential Python batch script backed by flat JSON files (`profile.json`, `tracker.json`, `seen_urls.json`, `ai_cache.json`) and a static `index.html` dashboard using browser `localStorage`.

**MAS-JobScout** re-architects the entire workflow around Bindu's **Event-Driven Horn Clause Contract ($P_1 \land P_2 \dots \rightarrow Q$)** and **Deterministic Sandwich (`CEL -> AI -> CEL`)**:

- **Zero Loose Binaries (`bindu-jobscout-plugin`, Go BPR Plugin):** Native Bindu BPR plugin (`runtime: "bpr"`) handling pure-Go PDF plain-text extraction (`CandidateCVFileRequest` with `persist: false` → `RawCVSubmission`, never storing binary PDFs in the ledger) and 1-to-N multi-source fan-out across JSON boards, corporate ATS slug watchlists, and public RSS/XML feeds (`JobSweepRequest` / cron → `N × RawJobPosting`).
- **Candidate Digital Twin (`CandidateProfile@1.0.0`):** Multi-candidate state partitioned by `$producer = candidate_id` (`retentionValue: 1`), materialized deterministically by `jobscout-profile-materializer` (CEL) after `jobscout-cv-profiler` (AI) extracts ground terms from plain CV text.
- **17 Live-Verified Keyless Tier 1 REST Pollers (`poc_rest_reactor_config.json`):** Declarative HTTP/JSON ingestion across **11 global/EU remote & tech job boards** (including newly added **Himalayas**, **DevITjobs US**, and **Hacker News Algolia Hiring**) plus **6 direct corporate ATS APIs** (Greenhouse, Ashby, Lever, Workable, SmartRecruiters, and newly added **Rippling ATS**). See [`docs/JOB_SOURCES_CATALOG.md`](./docs/JOB_SOURCES_CATALOG.md) for the full 30+ source evaluation matrix.
- **Zero-AI Noise & 3-Layer Zero-RAG Dedup Gate (`jobscout-relevance-gate`):** Compiled Google CEL + Zero-RAG SQL (`v_messages`) drops spam aggregators, rejected titles, former employers, already-applied companies (60d), already-triaged URLs (30d), and already-scored URLs (14d) in `< 300 µs` **before spending a single AI token**.
- **Strict Perceptual AI Ground-Term Extractors (`poc_semantic_reactor_config.json`):** Three constrained Semantic AI Reactors (`jobscout-cv-profiler`, `jobscout-semantic-reviewer`, `jobscout-email-classifier`) NEVER mutate master Digital Twin or Tracker state directly — every AI output passes through a post-AI deterministic CEL gate (`jobscout-profile-materializer`, `jobscout-scoring-fusion`, `jobscout-application-gate`).
- **Deterministic Fusion, Triage & Follow-Up Loop:** `jobscout-scoring-fusion` blends heuristic and AI fit scores (`0–100`) with deterministic disqualification caps; `JobDispositionEvent` replaces `localStorage` triage; applying to a job automatically opens an `ApplicationRecord` and schedules a delayed `SystemScheduledEvent -> SystemCronJob -> ApplicationFollowUpDue` reminder.
- **Native Console Observability & Spatial Mapping:** 7 live Bindu Console Dashboards including a **Geo-Locagram WGS84 Opportunity Map**.

---

## 2. End-to-End Event DAG

```mermaid
flowchart TD
    subgraph Onboarding["PDF CV Onboarding (Zero Binary Storage in Ledger)"]
        CVREQ["CandidateCVFileRequest@1.0.0<br/>(persist: false — PDF path or base64 + prefs)"]
        BPR_CV["bindu-jobscout-plugin (Go BPR)<br/>Pure-Go PDF Plain-Text Extractor"]
        RAWCV["RawCVSubmission@1.0.0"]
        AI_CV["jobscout-cv-profiler (AI)<br/>Ground-Term Extractor"]
        CVEX["CVExtractedProfile@1.0.0"]
        MAT_CV["jobscout-profile-materializer (CEL)<br/>Guaranteed $producer = candidate_id"]
        PROF["CandidateProfile@1.0.0<br/>(Digital Twin, retention=1)"]
    end

    subgraph Ingress["Discovery Ingress (17 REST Reactors + Integrated Go BPR Fan-Out)"]
        TRIG["JobFeedPollTrigger@1.0.0"]
        SWEEP["JobSweepRequest@1.0.0 / 6h Cron"]
        REST17["17 Keyless Tier 1 REST Reactors<br/>11 Remote/Tech Boards + 6 Corporate ATS APIs"]
        BPR_SWEEP["bindu-jobscout-plugin (Go BPR)<br/>1-to-N JSON/ATS Fan-Out + RSS/XML Feeds"]
        RAW["RawJobPosting@1.0.0"]
        MAIL_RAW["RawApplicationEmail@1.0.0"]
        DISP["JobDispositionEvent@1.0.0<br/>(shortlisted / applied / hidden)"]
    end

    subgraph Gate["Zero-AI Relevance & 3-Layer Zero-RAG Dedup Gate (CEL)"]
        REL["jobscout-relevance-gate<br/>Anti-Aggregator · Former Employer<br/>60d Applied · 30d Triaged · 14d Scored Dedup"]
        QUAL["QualifiedJobCandidate@1.0.0"]
    end

    subgraph AI["Perceptual AI (Constrained Ground-Term Extractors)"]
        AI_JOB["jobscout-semantic-reviewer<br/>Work-Model · Freelance · Language · AI Fit"]
        VERD["JobAISemanticVerdict@1.0.0"]
        AI_MAIL["jobscout-email-classifier<br/>Applied / Viewed / In Process / Rejected / Ignore"]
        MAIL_V["EmailClassificationVerdict@1.0.0"]
    end

    subgraph Core["Post-AI Deterministic CEL Gates, Alerts & Timers (ZERO AI)"]
        FUS["jobscout-scoring-fusion<br/>0.65 AI + 0.35 Heuristic + Hard Caps"]
        SCORED["ScoredJobOpportunity@1.0.0"]
        ALERT_R["jobscout-alert-dispatcher"]
        ALERT["JobMatchAlert@1.0.0"]
        EMAIL_R["jobscout-email-alert-bridge"]
        SMTP["SendEmailRequest (Built-in)"]
        MAIL_GATE["jobscout-application-gate<br/>Drops status=='ignore', sets $producer"]
        APP_R["jobscout-triage-to-application"]
        APP["ApplicationRecord@1.0.0<br/>($producer = company_key)"]
        SCH_R["jobscout-followup-scheduler"]
        SCH["SystemScheduledEvent"]
        CRON["SystemCronJob"]
        DUE_R["jobscout-followup-notifier"]
        DUE["ApplicationFollowUpDue@1.0.0"]
        GEO_R["jobscout-geolocagram-projector"]
        GEO["NodeGeoLocation (WGS84)"]
    end

    subgraph Views["Bindu Console"]
        DASH["7 Native Dashboards<br/>Opportunities · Funnel · Tracker · Follow-Ups · Geo Map"]
    end

    CVREQ --> BPR_CV --> RAWCV --> AI_CV --> CVEX --> MAT_CV --> PROF
    TRIG --> REST17 --> RAW
    SWEEP --> BPR_SWEEP --> RAW
    RAW --> REL
    PROF & APP & DISP & SCORED -.->|"Zero-RAG SQL"| REL
    REL --> QUAL --> AI_JOB --> VERD --> FUS --> SCORED
    MAIL_RAW --> AI_MAIL --> MAIL_V --> MAIL_GATE --> APP
    DISP --> APP_R --> APP
    SCORED --> ALERT_R --> ALERT --> EMAIL_R --> SMTP
    SCORED --> GEO_R --> GEO
    APP --> SCH_R --> SCH --> CRON --> DUE_R --> DUE
    APP -.->|"Zero-RAG Open Check"| DUE_R
    RAW & QUAL & SCORED & APP & DISP & DUE & GEO -.-> DASH
```

---

## 3. Repository Artifact Inventory

| Bindu Level | File | Description |
| :--- | :--- | :--- |
| **Docs & Guardrails** | [`AGENTS.md`](./AGENTS.md), [`docs/ENGINEERING_HANDBOOK.md`](./docs/ENGINEERING_HANDBOOK.md), [`docs/JOB_SOURCES_CATALOG.md`](./docs/JOB_SOURCES_CATALOG.md) | Complete engineering handbook (schemas, PDF Go onboarding, scoring math, queries, edge/plugin architecture) and verified 30+ external job-source evaluation matrix. |
| **Level 0 — Schemas** | [`poc_message_types.json`](./poc_message_types.json) | 16 versioned application MessageTypes (`CandidateCVFileRequest`, `JobSweepRequest`, `RawCVSubmission`, `CVExtractedProfile`, `CandidateProfile`, `JobFeedPollTrigger`, `RawJobPosting`, `QualifiedJobCandidate`, `JobAISemanticVerdict`, `ScoredJobOpportunity`, `JobMatchAlert`, `JobDispositionEvent`, `RawApplicationEmail`, `EmailClassificationVerdict`, `ApplicationRecord`, `ApplicationFollowUpDue`). |
| **Level 2 — Tier 1 REST** | [`poc_rest_reactor_config.json`](./poc_rest_reactor_config.json) | 17 declarative keyless HTTP/JSON pollers (11 public job boards + 6 direct corporate ATS APIs) with backoff, jitter, and telemetry profiling. |
| **Level 2 — CEL Kinetics** | [`poc_cel_reactor_config.json`](./poc_cel_reactor_config.json) | 10 deterministic CEL reactors: `jobscout-profile-materializer` (CV AI -> Digital Twin with guaranteed `$producer`), `jobscout-application-gate` (Email AI -> Tracker dropping `ignore`), `jobscout-relevance-gate` (Zero-AI filter + 60d/30d/14d Zero-RAG dedup), `jobscout-scoring-fusion`, `jobscout-alert-dispatcher`, `jobscout-email-alert-bridge`, `jobscout-triage-to-application`, `jobscout-followup-scheduler`, `jobscout-followup-notifier`, `jobscout-geolocagram-projector`. |
| **Level 2 — Perceptual AI** | [`poc_semantic_reactor_config.json`](./poc_semantic_reactor_config.json) | 3 constrained Semantic AI Reactors (`jobscout-cv-profiler`, `jobscout-semantic-reviewer`, and `jobscout-email-classifier`) using local Ollama by default with Gemini vault alternative. |
| **Level 2 — Integrated Go BPR Plugin** | [`bindu-jobscout-plugin/`](./bindu-jobscout-plugin/README.md) | Native Bindu BPR Plugin in Go (`runtime: "bpr"`, zero standalone binaries) handling PDF CV text extraction (`CandidateCVFileRequest -> RawCVSubmission`, binary never stored) and 1-to-N multi-source job fan-out (`JobSweepRequest` / cron -> `N x RawJobPosting`, including JSON boards, ATS slugs, and RSS/XML feeds). |
| **Level 2 — Dashboards** | [`poc_dashboards.json`](./poc_dashboards.json) | 7 native Bindu Console dashboards (Ranked Feed, Source Breakdown, Discovery Funnel, Application Tracker, Follow-Up Queue, Triage Log, Geo-Locagram Map). |
| **Level 3 — Manifest** | [`solution.json`](./solution.json) | Declarative `MASSolutionSet` manifest (`jobscout-career-intelligence-mas@1.0.0`). |
| **Level 4 — Operations** | [`deploy_mas_solution.sh`](./deploy_mas_solution.sh) | Offline Preflight Validation Gate (`--dry-run`, `--with-rest-dry-run`, `--with-ai-dry-run`) and non-destructive merge deployment pipeline. |

---

## 4. Offline Validation & Dry-Run (Zero Cluster Mutation)

```bash
# Run full offline preflight validation (16 schemas + 10 CEL + CEL dry-runs + 17 REST + 3 AI + 7 dashboards + strict BPR plugin doctor + strict solution manifest)
./deploy_mas_solution.sh --dry-run

# Also run live HTTP dry-runs against public keyless job & ATS APIs
./deploy_mas_solution.sh --dry-run --with-rest-dry-run
```
