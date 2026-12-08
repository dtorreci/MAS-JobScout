# AGENTS.md — MAS-JobScout Career Intelligence MAS

Canonical AI agent adapter for **MAS-JobScout** (`jobscout-career-intelligence-mas`) built declaratively on **Bindu Sovereign AI Fabric (`v0.52.520`)**.

Refer to [`README.md`](./README.md), [`docs/ENGINEERING_HANDBOOK.md`](./docs/ENGINEERING_HANDBOOK.md), and [`docs/JOB_SOURCES_CATALOG.md`](./docs/JOB_SOURCES_CATALOG.md) for the complete architecture, event DAG, and verified external job-source catalog.

## Mandatory Architectural Guardrails

1. **Official Bindu Tooling Only (No Direct DB Access):** NEVER inspect or mutate `~/.bindu/**/runtime/data/bindu_messages.db` directly with `sqlite3` or custom scripts. Always use `bindu-studio query` or `POST /api/v1/messages/sql`.
2. **Zero-Plaintext Wire Guarantee:** Never commit API keys, OAuth tokens, or SMTP credentials. Reference secrets strictly via `"secret:KEY_NAME"` or CEL `secret('KEY_NAME')` managed by `bindu-studio secrets`.
3. **Horn Clause Contract & Deterministic Sandwich (`CEL/BPR -> AI -> CEL`):**
   - `jobscout-relevance-gate` (CEL, ZERO AI) filters spam aggregators, rejected titles, former employers, 60-day active applications, 30-day triaged URLs, 14-day scored URLs, and region/work-model mismatches **before** any LLM/SLM token is spent.
   - `jobscout-cv-profiler`, `jobscout-semantic-reviewer`, and `jobscout-email-classifier` (Semantic AI Reactors) act strictly as **Ground Term Extractors** emitting intermediate verdicts (`CVExtractedProfile`, `JobAISemanticVerdict`, `EmailClassificationVerdict`) — NEVER mutating master Digital Twin or Tracker state directly.
   - Post-AI deterministic CEL gates (`jobscout-profile-materializer`, `jobscout-scoring-fusion`, `jobscout-application-gate`), disqualification caps, alert thresholds, follow-up scheduling, and Geo-Locagram projections execute deterministically in compiled Google CEL (`ai.clamp(..., 0.0, 100.0)`).
4. **Zero Loose Binaries & Native BPR Integration:** Non-declarative capabilities (pure-Go PDF text extraction with `persist: false` input, RSS/XML feeds, and 1-to-N batch fan-out) live inside the integrated Bindu BPR plugin [`bindu-jobscout-plugin`](./bindu-jobscout-plugin/README.md) managed by `bindu-studio plugin`.
5. **MQTT-Only Ingress (`bindu/in`):** All transient CV requests (`CandidateCVFileRequest`), triage actions (`JobDispositionEvent`), poll/sweep triggers (`JobFeedPollTrigger`, `JobSweepRequest`), and external events (`RawJobPosting`, `RawApplicationEmail`) enter via MQTT (`bindu/in`), native Bindu Tier 1 REST Reactors, or the integrated BPR plugin.
6. **Respect Platform Boundaries (No Anti-Bot Bypass):** Never bypass Cloudflare, CAPTCHAs, or login walls. Use documented public JSON/REST APIs, official RSS/XML feeds, or user-authorized read-only OAuth bridges.
7. **Validation-First & Non-Destructive Rollout:** Every artifact must pass `./deploy_mas_solution.sh --dry-run` (offline `bindu-studio ... validate`, `plugin doctor --strict`, `solution validate --strict`, and CEL dry-runs with exit code `0`) before deployment. Always deploy with `* merge --yes`, never destructive `import`.
