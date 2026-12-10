#!/usr/bin/env bash
set -euo pipefail

# Provision or rotate a private candidate token in owners.json (stores ONLY SHA-256 hash).
# Usage: ./add_owner.sh <owner_id> [display_name] [owners_json_path]

OWNER_ID="${1:-}"
DISPLAY_NAME="${2:-$OWNER_ID}"
OWNERS_FILE="${3:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)/owners.json}"

if [[ -z "${OWNER_ID}" ]]; then
  echo "Usage: $0 <owner_id> [display_name] [owners_json_path]" >&2
  echo "Example: $0 alice \"Alice\" ~/.config/jobscout-gateway/owners.json" >&2
  exit 1
fi

if [[ ! "${OWNER_ID}" =~ ^[a-z0-9][a-z0-9_-]{1,31}$ ]]; then
  echo "Error: owner_id must match ^[a-z0-9][a-z0-9_-]{1,31}$" >&2
  exit 1
fi

RAND_HEX="$(openssl rand -hex 20)"
TOKEN="js_${OWNER_ID}_${RAND_HEX}"
SHA256="$(printf '%s' "${TOKEN}" | sha256sum | awk '{print $1}')"

python3 - "${OWNERS_FILE}" "${OWNER_ID}" "${DISPLAY_NAME}" "${SHA256}" <<'PY'
import json, os, sys
path, owner_id, display_name, digest = sys.argv[1:5]
data = {"owners": []}
if os.path.exists(path):
    with open(path, "r", encoding="utf-8") as f:
        data = json.load(f)
owners = [o for o in data.get("owners", []) if o.get("owner_id") != owner_id]
owners.append({
    "owner_id": owner_id,
    "display_name": display_name,
    "token_sha256": digest,
    "alias_candidate_ids": [],
})
data["owners"] = owners
os.makedirs(os.path.dirname(os.path.abspath(path)), exist_ok=True)
with open(path, "w", encoding="utf-8") as f:
    json.dump(data, f, indent=2)
    f.write("\n")
os.chmod(path, 0o600)
PY

echo "==================================================================="
echo "Candidate provisioned in ${OWNERS_FILE} (SHA-256 hash stored, mode 0600)"
echo "==================================================================="
echo "  Owner ID:     ${OWNER_ID}"
echo "  Display Name: ${DISPLAY_NAME}"
echo "  Bindu Group:  jobscout-${OWNER_ID}"
echo "  Token (share privately ONCE — never stored in plaintext):"
echo ""
echo "    ${TOKEN}"
echo ""
PUBLIC_URL="${JOBSCOUT_PUBLIC_URL:-https://jobscout.your-domain.example}"
echo "  Option A — Browser Zero-CV Portal (no CLI, no PDF upload):"
echo "    Open ${PUBLIC_URL} and sign in with the token."
echo ""
echo "  Option B — Local CLI from PDF (PDF NEVER leaves friend's laptop):"
echo "    ./jobscout-push --cv ~/cv.pdf --redact-name \"Full Name\" --privacy-strict --dry-run --print-json"
echo "    ./jobscout-push --cv ~/cv.pdf --redact-name \"Full Name\" --privacy-strict --sweep \\"
echo "      --gateway ${PUBLIC_URL} --token '${TOKEN}'"
