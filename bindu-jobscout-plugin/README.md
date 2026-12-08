# `bindu-jobscout-plugin` — Integrated Bindu BPR Plugin (Go)

Native Go BPR plugin (`runtime: "bpr"`, `bindunet/sdk` v0.52.520) running directly inside Bindu's managed runtime — **zero standalone binaries**.

## Reactive Capabilities
1. **`CandidateCVFileRequest@1.0.0` → `RawCVSubmission@1.0.0`**
   - Extracts plain text in pure Go (`github.com/ledongthuc/pdf` + `pdftotext` fallback) from either `cv_file_path` or transient `cv_pdf_base64` (`persist: false` on input so PDF binaries are never persisted to the ledger).
   - Emits `RawCVSubmission@1.0.0`, which immediately wakes `jobscout-cv-profiler` (`AISemanticReactor`) → `CVExtractedProfile@1.0.0` → `jobscout-profile-materializer` (CEL) → `CandidateProfile@1.0.0` (`$producer = candidate_id`).
2. **`JobSweepRequest@1.0.0` (and `cron: "0 0 */6 * * *"`) → N × `RawJobPosting@1.0.0`**
   - Performs 1-to-N fan-out across keyless JSON job boards (`himalayas`, `remotive`, `arbeitnow`, `hn_algolia`), direct corporate ATS slugs (`greenhouse`, `ashby`), and public RSS/XML feeds (`weworkremotely_rss`, `realworkfromanywhere_rss`, `teamtailor_rss`).

## Offline Verification (`bindu-studio plugin`)
```bash
bindu-studio plugin doctor --source ./bindu-jobscout-plugin --config ./poc_message_types.json
bindu-studio plugin dry-run --source ./bindu-jobscout-plugin --config ./poc_message_types.json \
  --event JobSweepRequest --payload '{"candidate_id":"david","sources_csv":"himalayas,weworkremotely_rss","max_per_source":2}' --json
```
