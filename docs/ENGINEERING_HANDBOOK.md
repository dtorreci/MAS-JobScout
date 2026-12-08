# MAS-JobScout — Engineering Handbook & Operations Reference

> **Platform:** Bindu Sovereign AI Fabric (`v0.52.520`)  
> **Solution ID:** `jobscout-career-intelligence-mas@1.0.0`  
> **Purpose:** Complete, self-contained technical reference for schemas, reactors, PDF CV onboarding in Go, scoring math, Bindu `v0.52.520` invariants, offline validation, and future Go edge/plugin architecture.

---

## 1. Core Architectural Invariants

1. **Deterministic Sandwich (`CEL -> AI -> CEL`):**
   - **Pre-AI Gate (`jobscout-relevance-gate`, CEL, ZERO AI):** Filters spam aggregators, rejected title keywords, former employers, already-applied companies (60-day Zero-RAG), already-triaged URLs (30-day Zero-RAG), already-scored URLs (14-day Zero-RAG), and location/work-model mismatches in `< 300 µs` before invoking any AI model.
   - **Perceptual AI Ground-Term Extractors (`poc_semantic_reactor_config.json`):** Three constrained Semantic AI Reactors (`jobscout-cv-profiler`, `jobscout-semantic-reviewer`, `jobscout-email-classifier`) NEVER mutate master Digital Twin or Tracker state directly — they emit intermediate ground-term verdicts (`CVExtractedProfile`, `JobAISemanticVerdict`, `EmailClassificationVerdict`).
   - **Post-AI Deterministic CEL Gates (`poc_cel_reactor_config.json`, ZERO AI):** `jobscout-profile-materializer` writes `CandidateProfile` (`$producer = candidate_id`), `jobscout-application-gate` drops `ignore` emails and writes `ApplicationRecord` (`$producer = company_key`), and `jobscout-scoring-fusion` computes final clamped scores, disqualification caps, alerts, follow-up timers, and WGS84 Geo-Locagram pins.
2. **Official Bindu Tooling Only (No Direct SQLite Access):**
   - Never read or mutate `~/.bindu/**/runtime/data/bindu_messages.db` directly. Inspect ledger state strictly via `bindu-studio query` or `POST /api/v1/messages/sql`.
3. **Zero Loose Binaries & No Binary PDFs in Ledger:**
   - Everything runs natively inside Bindu's managed runtime (zero standalone external CLI binaries).
   - `CandidateCVFileRequest@1.0.0` is marked `persist: false`, handled directly by the integrated Go BPR plugin [`bindu-jobscout-plugin`](../bindu-jobscout-plugin/main.go), which extracts plain text (`<= 6,000` chars) in pure Go and immediately discards binary PDF bytes before emitting `RawCVSubmission@1.0.0`.
4. **Zero-Plaintext Wire Guarantee:**
   - Never commit API keys, SMTP passwords, or OAuth tokens. Use `bindu-studio secrets` and `"secret:KEY_NAME"` references.
5. **Respect Platform Boundaries:**
   - Consume only documented public JSON/REST APIs, RSS/XML feeds, or user-authorized `gmail.readonly` OAuth. Never bypass Cloudflare, CAPTCHAs, or authwalls.

---

## 2. Schema Inventory & Retention Partitioning (`poc_message_types.json`)

Bindu enforces per-scope retention partitioned by `($type, $producer)`. Keeping stream types at `<= 50` and setting explicit `$producer` keys guarantees multi-candidate and multi-company isolation.

| Layer | MessageType (`@1.0.0`) | Retention | `$producer` Key | Purpose |
| :--- | :--- | :---: | :--- | :--- |
| **Plugin Input (PDF)** | `CandidateCVFileRequest` | `persist: false` | `candidate_id` | Transient trigger (`cv_file_path` or `cv_pdf_base64` + preferences) handled by `bindu-jobscout-plugin`; binary PDF never stored in ledger. |
| **Plugin Input (Fan-Out)** | `JobSweepRequest` | `count: 50` | `candidate_id` | On-demand 1-to-N fan-out sweep across JSON boards, ATS slugs, and RSS/XML feeds inside `bindu-jobscout-plugin`. |
| **Onboarding** | `RawCVSubmission` | `count: 5` | `candidate_id` | Plain text extracted in pure Go from a `.pdf`/`.txt`/`.md` CV + explicit job-search preferences. |
| **Perceptual AI (CV)** | `CVExtractedProfile` | `count: 10` | `candidate_id` | Intermediate AI ground terms from `jobscout-cv-profiler` before CEL normalization. |
| **Digital Twin** | `CandidateProfile` | `count: 1` | `candidate_id` | Active candidate profile written by CEL `jobscout-profile-materializer` (`$producer = candidate_id`). Multi-candidate safe. |
| **Polling** | `JobFeedPollTrigger` | `count: 50` | `candidate_id` | Triggers declarative Tier 1 REST reactors (`feed_name`, `company_slug`, `category`, `geo`, `item_index`). |
| **Ingress** | `RawJobPosting` | `count: 50` | source / `ats-slug` | Canonical raw job posting from any Tier 1 REST poller or external MQTT bridge. |
| **Zero-AI Gate** | `QualifiedJobCandidate` | `count: 50` | `candidate_id` | Deduplicated, relevant candidate enriched with taxonomy tags, seniority, heuristic score (`0-100`), and hydrated `candidate_context`. |
| **Perceptual AI** | `JobAISemanticVerdict` | `count: 50` | `candidate_id` | Structured AI ground terms (`work_model_truth`, `is_freelance`, `language_ok`, `ai_fit_score`, `ai_verdict`). |
| **Fusion** | `ScoredJobOpportunity` | `count: 50` | `candidate_id` | Final blended score (`0-100`), `fit_tier`, disqualifier flags, and auditable `fit_summary`. |
| **Alerting** | `JobMatchAlert` | `count: 50` | `candidate_id` | Emitted when `!is_disqualified && final_score >= alert_threshold`; triggers `SendEmailRequest`. |
| **Triage** | `JobDispositionEvent` | `count: 50` | `candidate_id` | Immutable triage ledger (`shortlisted`, `applied`, `hidden`, `interview_booked`, `offer_received`). Replaces browser `localStorage`. |
| **Email Sync** | `RawApplicationEmail` | `count: 50` | `candidate_id` | Inbound application email excerpt for `jobscout-email-classifier`. |
| **Perceptual AI (Email)** | `EmailClassificationVerdict` | `count: 50` | `candidate_id` | Intermediate AI email verdict before CEL `jobscout-application-gate` drops `ignore` noise. |
| **Tracker** | `ApplicationRecord` | `count: 50` | `company_key` | 60-day application pipeline state written by CEL (`$producer = company_key`). |
| **Follow-Up** | `ApplicationFollowUpDue` | `count: 50` | `company_key` | Proactive reminder emitted when `SystemCronJob` fires and the application is still open. |
| **System Built-Ins** | `NodeGeoLocation`, `SendEmailRequest`, `SystemScheduledEvent`, `SystemCronJob` | Bindu built-in | `job_id` / `company_key` | WGS84 Geo-Locagram pins, SMTP alerts, and delayed follow-up timers. |

---

## 3. Candidate Onboarding from PDF CVs (100% Integrated Bindu BPR Plugin)

### 3.1 Pipeline Flow (Zero Standalone Binaries)
```
CandidateCVFileRequest@1.0.0 (persist: false — cv_file_path or cv_pdf_base64 + prefs)
  └─▶ bindu-jobscout-plugin (Native Bindu Go BPR Plugin, runtime: "bpr")
        ├─ Extracts plain text in pure Go (github.com/ledongthuc/pdf + pdftotext fallback)
        ├─ Discards PDF binary immediately (never persisted to SQLite ledger)
        └─▶ RawCVSubmission@1.0.0 -> Bindu internal bus
              └─▶ jobscout-cv-profiler (AISemanticReactor)
                    ├─ Extracts: full_name, spoken_languages_csv, primary_category,
                    │            tier1_roles_csv, tier2_roles_csv, core_skills_csv,
                    │            bonus_skills_csv, former_employers_csv, cv_summary
                    ├─ Passes through deterministically from payload:
                    │            city, country, remote_regions_csv, allow_remote/hybrid/onsite/freelance,
                    │            min_salary, currency, alert_threshold, email, reject_title_keywords_csv
                    └─▶ CVExtractedProfile@1.0.0
                          └─▶ jobscout-profile-materializer (CEL — ZERO AI)
                                └─▶ CandidateProfile@1.0.0 ($producer = candidate_id, retention=1)
```

### 3.2 Triggering PDF Ingestion via Bindu (Console / MQTT / `message-samples import`)

Send a `CandidateCVFileRequest@1.0.0` event via Bindu Console, MQTT `bindu/in`, or `bindu-studio message-samples import`:

```json
[
  {
    "$id": "cv-req-david-01",
    "$type": "CandidateCVFileRequest",
    "$when": "2026-12-08T22:50:00Z",
    "$producer": "david",
    "$user": "admin",
    "$group": "mesh",
    "fields": {
      "candidate_id": "david",
      "cv_file_path": "/path/to/david_cv.pdf",
      "city": "Madrid",
      "country": "Spain",
      "allow_remote": true,
      "allow_hybrid": true,
      "allow_onsite": false,
      "allow_freelance": false,
      "min_salary": 65000,
      "currency": "EUR",
      "email": "david@example.com"
    }
  }
]
```

*(You can also supply `cv_pdf_base64` instead of `cv_file_path` when submitting from a remote UI/form; because `CandidateCVFileRequest` has `persist: false`, Bindu never stores the PDF bytes in `v_messages`.)*

### 3.3 Certifying & Deploying the Integrated BPR Plugin
```bash
# Offline preflight check (zero warnings)
bindu-studio plugin doctor --source ./bindu-jobscout-plugin --config ./poc_message_types.json --strict

# Certify into a deployable Bindu BPR bundle (.tar.gz)
bindu-studio plugin certify --source ./bindu-jobscout-plugin --out ./bindu-jobscout-plugin-1.0.0.tar.gz

# Deploy directly into Bindu Root
bindu-studio plugin apply --bundle ./bindu-jobscout-plugin-1.0.0.tar.gz --target root --auth <user:pass>
```

---

## 4. Deterministic Scoring & Disqualification Mathematics

### 4.1 Heuristic Pre-Score (`jobscout-relevance-gate`, 0–100)
- **Base Tier Score:**
  - `72.0` if title hits `tier1_roles_csv` or `primary_category`
  - `64.0` if title hits `tier2_roles_csv`
  - `54.0` for core-skill title matches
- **Skill Boosts:**
  - `+4.0` per matched skill in `core_skills_csv` (capped at `+20.0`)
  - `+2.0` per matched skill in `bonus_skills_csv` (capped at `+8.0`)
- Clamped via `ai.clamp(..., 0.0, 100.0)`.

### 4.2 Composite Fusion & Hard Caps (`jobscout-scoring-fusion`, 0–100)
$$\text{blended} = 0.65 \cdot S_{\text{AI}} + 0.35 \cdot S_{\text{heuristic}}$$

| Condition | Deterministic Cap / Override | `fit_tier` | `is_disqualified` |
| :--- | :--- | :--- | :---: |
| `is_freelance && !allow_freelance` | `final_score = 0.0` | `disqualified` | `true` |
| `work_model_truth in ['remote_other_region', 'hybrid_outside_city', 'onsite_outside_city']` | `final_score <= 25.0` | `disqualified` | `true` |
| `!language_ok` | `final_score <= 28.0` | `disqualified` | `true` |
| Eligible & `final_score >= 80.0` | `blended` clamped `[0, 100]` | `top_match` | `false` |
| Eligible & `65.0 <= final_score < 80.0` | `blended` clamped `[0, 100]` | `strong_match` | `false` |
| Eligible & `final_score < 65.0` | `blended` clamped `[0, 100]` | `borderline` | `false` |

---

## 5. Declarative Tier 1 REST Reactors (`poc_rest_reactor_config.json`)

17 live-verified keyless HTTP/JSON pollers (all passed live `bindu-studio rest-reactor dry-run` with `HTTP 200`):
- **11 Remote & Tech Job Boards:** `himalayas`, `remotive`, `jobicy`, `arbeitnow`, `remoteok`, `workingnomads`, `landingjobs`, `germantechjobs` (WGS84), `swissdevjobs` (WGS84), `devitjobs_us` (WGS84), `hn_algolia`.
- **6 Corporate ATS APIs (parameterized by `company_slug`):** `greenhouse`, `ashby`, `lever`, `workable`, `smartrecruiters`, `rippling`.

See [`JOB_SOURCES_CATALOG.md`](./JOB_SOURCES_CATALOG.md) for endpoint details, Tier 1.5 RSS/XML sources, Tier 2 keyed APIs, and exclusions.

---

## 6. Offline Validation, Deployment & Official Verification Queries

### 6.1 Offline Preflight Validation Gate (Zero Cluster Mutation)
```bash
# Fast offline validation (12 schemas, 8 CEL + 6 CEL dry-runs, 17 REST syntax, 3 AI syntax, 7 dashboards, strict solution manifest)
./deploy_mas_solution.sh --dry-run

# Include live HTTP dry-runs against public keyless job & ATS APIs
./deploy_mas_solution.sh --dry-run --with-rest-dry-run
```

### 6.2 Safe Non-Destructive Rollout (When Ready)
```bash
./deploy_mas_solution.sh --auth <user:pass> --yes
```

### 6.3 Official Post-Deployment Verification (`bindu-studio query` Only)
```bash
# List active CandidateProfile Digital Twins
bindu-studio query \
  --sql "SELECT \"\$producer\" AS candidate_id, json_extract(raw_json, '$.fields.full_name') AS name, json_extract(raw_json, '$.fields.primary_category') AS category, json_extract(raw_json, '$.fields.tier1_roles_csv') AS tier1, json_extract(raw_json, '$.fields.former_employers_csv') AS former FROM v_messages WHERE \"\$type\" = 'CandidateProfile' ORDER BY \"\$when\" DESC LIMIT 20" \
  --auth <user:pass>

# Inspect Zero-AI noise-filtering funnel
bindu-studio query \
  --sql "SELECT \"\$type\" AS stage, COUNT(*) AS total FROM v_messages WHERE \"\$type\" IN ('RawCVSubmission','CandidateProfile','RawJobPosting','QualifiedJobCandidate','JobAISemanticVerdict','ScoredJobOpportunity','JobMatchAlert','ApplicationRecord') GROUP BY \"\$type\"" \
  --auth <user:pass>
```

---

## 7. Bindu `v0.52.520` Gotchas & Edge-Binary Strategy

### 7.1 Verified Bindu `v0.52.520` Rules
- Always wrap `db.rows` in `dyn(db.rows)` before `.filter(...)` or `.exists(...)` in CEL.
- Use `('$producer' in head)` instead of `has(head['$producer'])`.
- `rest-reactor` natively parses both JSON objects (`resp.body.jobs[idx]`) and top-level JSON arrays (`resp.body[idx]`).
- `rest-reactor validate/dry-run` resolves custom schemas from `--base-dir` (automated via ephemeral `/tmp` sandbox in `deploy_mas_solution.sh`).
- Every `DashboardDefinition` requires `$producer == $id == fields.id`.

### 7.2 Why Everything Lives Inside Bindu (Zero Standalone Binaries)
- **Declarative Reactors (`rest-reactor`, `cel-reactor`, `semantic-ai-reactor`, `dashboard`):** Handle 1-to-1 HTTP polling, Zero-AI noise filtering, Zero-RAG deduplication, AI ground-term extraction, composite score fusion, alerting, follow-up timers, and live Console dashboards.
- **Native Go BPR Plugin (`bindu-jobscout-plugin`):** Runs natively inside Bindu's managed BPR runtime (certified via `bindu-studio plugin certify` and declared in `solution.json -> artifacts.plugins`), cleanly encapsulating the two capabilities that declarative 1-to-1 reactors cannot express alone:
  1. Pure-Go PDF plain-text extraction (`CandidateCVFileRequest -> RawCVSubmission`, zero binary storage).
  2. 1-to-N multi-source fan-out across JSON boards, corporate ATS slug lists, and public RSS/XML feeds (`JobSweepRequest` / `cron` -> `N x RawJobPosting`).
- **Optional Future Extension (Same Plugin):** Gmail `gmail.readonly` OAuth polling can be added as another handler inside `bindu-jobscout-plugin` using Bindu's encrypted `secrets` vault (`RawApplicationEmail@1.0.0`), still keeping **zero standalone binaries**.
