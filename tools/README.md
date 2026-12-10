# MAS-JobScout Standalone Tools — Privacy-First Multi-Friend Sharing

Following the exact security pattern of **MAS-Quirebook**, this standalone Go module lets friends test **MAS-JobScout** on your hosted `bindu-root` (**100% Local Ollama**, zero cloud LLM forwarding) **without installing Bindu**, **without sharing Bindu credentials**, and **without ever uploading raw PDF resumes or personal identity data**:

1. **`jobscout-push`** (cross-platform Go CLI for your friend's laptop — Linux, macOS, Windows):
   - **Raw PDF/TXT/MD resumes NEVER leave the friend's machine.**
   - Runs a deterministic **local PII Scrubber** stripping emails, phone numbers (`+34`, mobile, international), DNI/NIE/SSN, IBANs, street addresses/postal codes, dates of birth, LinkedIn/GitHub/social URLs, candidate name tokens (`--redact-name`), and API keys/secrets.
   - **`--privacy-strict` is ON by default:** sends **zero free-form CV text** over the network — only structured anonymous skills, target roles, spoken languages, work-model preferences, salary floor, and a 2-line synthetic technical summary.
   - Optional `--local-ollama http://localhost:11434` lets friends summarize their own CV on their own laptop before sending.
   - `--dry-run --print-json` prints 100% of the exact JSON payload with zero network traffic so anyone can audit every byte before uploading.
   - `--wipe-profile` overwrites the remote `CandidateProfile` Digital Twin (`retentionValue=1`) immediately.

2. **`jobscout-gateway`** (runs beside your `bindu-root` on `127.0.0.1:8788`, exposed via Cloudflare Tunnel or HTTPS reverse proxy):
   - Guests **never** receive Bindu credentials or direct SQL access.
   - Authenticates each guest via a personal Bearer token (`js_<friend>_...`) stored **only as SHA-256** in `owners.json` (mode `0600`, hot-reloaded automatically).
   - Provides a **built-in bilingual (`ES / EN`) Zero-CV Web Portal** (auto-detects browser language via `navigator.languages` with a manual `🌐 ES / EN` toggle) so friends don't even need to download the CLI or touch their PDF resume.
   - Runs a **second-layer server-side PII scrubber** on every profile/triage request, forcibly stamps `candidate_id = owner_id` and `$group = "jobscout-<owner>"`, and publishes transient (`persist: false`) profile envelopes (`CVExtractedProfile` / `RawCVSubmission`) via Bindu's official TLS `mqtt_integration` (`bindu/in`).
   - Executes strictly server-side `candidate_id`-filtered read-only SQL queries against Bindu's official `POST /api/v1/messages/sql` endpoint using a least-privilege Bindu `application`-role account.

---

## CV Data Transparency Matrix

| CV / Personal Data Category | Browser Zero-CV Form / `jobscout-push --privacy-strict` *(Default)* | `jobscout-push --mode scrubbed` *(Explicit Opt-In)* |
| :--- | :--- | :--- |
| **Original PDF / Resume file** | **Never uploaded** | **Never uploaded** |
| **Full name, email, phone, DNI/NIE/SSN, IBAN, address, DOB, LinkedIn/GitHub** | **Never uploaded** (stripped locally + double-checked in gateway) | **Redacted locally + double-checked in gateway** |
| **Free-form CV text** | **Zero free-form CV text uploaded** | Only PII-scrubbed text, sent as **`RawCVSubmission` (`persist: false`)** — never stored in SQLite |
| **External Cloud LLMs (OpenAI / Gemini / Anthropic)** | **Never used** — host runs **100% Local Ollama** | **Never used** — host runs **100% Local Ollama** |
| **Outbound SMTP email alerts** | **Disabled (`email: ""`)** — all results stay inside the private portal | **Disabled (`email: ""`)** |
| **Former employers (`former_employers_csv`)** | **Omitted by default** (explicit opt-in only) | **Omitted by default** |
| **Pre-upload audit** | `--dry-run --print-json` (0 bytes sent) | `--dry-run --print-json` (0 bytes sent) |
| **Right to be forgotten** | One-click **"Borrar / Anonimizar mi Perfil"** in portal or `--wipe-profile` | Same |

---

## Host Setup (Bindu Operator)

```bash
# 1. Install gateway as systemd --user service on 127.0.0.1:8788 (auto-fetches Bindu CA & creates 'application' user)
export JOBSCOUT_PUBLIC_URL="https://jobscout.your-domain.example"
./tools/scripts/install_gateway_service.sh

# 2. Invite a friend (hot-reloaded immediately, zero restart needed)
./tools/scripts/add_owner.sh alice "Alice" ~/.config/jobscout-gateway/owners.json

# 3. Cross-compile jobscout-push binaries (Linux/macOS/Windows amd64+arm64 + SHA256SUMS.txt)
./tools/scripts/build_release.sh v1.1.0

# 4. Monitor access logs (never logs tokens, hashes, or CV content)
./tools/scripts/access_log.sh --follow
```

Expose `http://127.0.0.1:8788` behind a single Cloudflare Tunnel HTTPS route (`https://jobscout.your-domain.example`).

---

## Friend Quick Start (Two Privacy-First Options)

### Option A — Browser Only (Zero-CV, Zero Install)
1. Open `https://jobscout.your-domain.example`.
2. Sign in with your personal `js_<name>_...` token.
3. Open **Mi Perfil (Zero-CV)**, fill only your target roles, skills, languages, remote rules, and salary floor (zero personal identity data), click **Guardar Perfil Anónimo**, and click **Buscar nuevas ofertas**.

### Option B — Local PDF Extraction via `jobscout-push` (PDF Never Leaves Your Laptop)
```bash
# 1. Inspect 100% of the anonymized JSON locally (zero network traffic)
./jobscout-push --cv ~/Downloads/resume.pdf --redact-name "Your Full Name" --privacy-strict --dry-run --print-json

# 2. Push anonymous structured profile & trigger initial sweep (incl. HiringCafe MCP)
./jobscout-push --cv ~/Downloads/resume.pdf --redact-name "Your Full Name" --privacy-strict --sweep \
  --gateway https://jobscout.your-domain.example \
  --token 'js_alice_...'
```
