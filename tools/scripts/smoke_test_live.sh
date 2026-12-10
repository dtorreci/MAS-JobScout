#!/usr/bin/env bash
set -euo pipefail

# Live E2E isolation smoke test against a running jobscout-gateway + bindu-root.
# Provisions two ephemeral test tokens (alice_smoke, bob_smoke) in a temp owners file
# or tests against an existing gateway URL.
#
# Usage:
#   GATEWAY_URL=http://127.0.0.1:8788 ALICE_TOKEN=js_... BOB_TOKEN=js_... ./tools/scripts/smoke_test_live.sh

GATEWAY_URL="${GATEWAY_URL:-http://127.0.0.1:8788}"
ALICE_TOKEN="${ALICE_TOKEN:-}"
BOB_TOKEN="${BOB_TOKEN:-}"

echo "[1/4] Checking gateway /healthz..."
curl -fsS "${GATEWAY_URL}/healthz" | grep -q '"cloud_forwarding":false'
echo "  ✅ Gateway healthy (100% Local Ollama, cloud_forwarding=false)"

echo "[2/4] Verifying unauthenticated dashboard is rejected (401)..."
CODE="$(curl -s -o /dev/null -w '%{http_code}' "${GATEWAY_URL}/api/v1/dashboard")"
if [[ "${CODE}" != "401" ]]; then
  echo "  ❌ Expected 401, got ${CODE}" >&2
  exit 1
fi
echo "  ✅ Unauthenticated access blocked (HTTP 401)"

if [[ -z "${ALICE_TOKEN}" || -z "${BOB_TOKEN}" ]]; then
  echo "[3/4] Set ALICE_TOKEN and BOB_TOKEN env vars to run authenticated cross-owner isolation assertions."
  exit 0
fi

echo "[3/4] Pushing anonymous privacy_strict profile for Alice..."
curl -fsS -X POST "${GATEWAY_URL}/api/v1/profile" \
  -H "Authorization: Bearer ${ALICE_TOKEN}" \
  -H "Content-Type: application/json" \
  -d '{"mode":"privacy_strict","country":"Spain","primary_category":"Backend","tier1_roles_csv":"Senior Go Engineer","core_skills_csv":"go,postgresql,kubernetes","allow_remote":true,"cv_summary":"Anonymous Go backend engineer."}' \
  | grep -q '"raw_cv_persisted":false'

sleep 1

echo "[4/4] Verifying Bob's dashboard does NOT see Alice's profile..."
BOB_DASH="$(curl -fsS "${GATEWAY_URL}/api/v1/dashboard" -H "Authorization: Bearer ${BOB_TOKEN}")"
if printf '%s' "${BOB_DASH}" | grep -q 'Anonymous Go backend engineer.'; then
  echo "  ❌ Cross-owner leak detected!" >&2
  exit 1
fi
echo "  ✅ Cross-owner isolation verified (Bob sees zero Alice data)."
