#!/usr/bin/env bash
set -euo pipefail

# Installs and starts MAS-JobScout's owner-isolated gateway as a systemd --user service
# behind Cloudflare Tunnel or reverse proxy (e.g. https://jobscout.example.com -> http://127.0.0.1:8788).
#
# Uses ONLY official Bindu mechanisms:
#   - bindu-studio access-control add-user (role: application, least privilege)
#   - GET https://127.0.0.1:8444/api/v1/ca.crt (Bindu Cluster Root CA)
#   - MQTT TLS 127.0.0.1:1885 (bindu/in) + HTTPS 127.0.0.1:8444 (/api/v1/messages/sql)

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLS_DIR="$(cd "${SCRIPT_DIR}/.." && pwd)"

PUBLIC_URL="${JOBSCOUT_PUBLIC_URL:-https://jobscout.your-domain.example}"
BINDU_SVC_USER="${JOBSCOUT_BINDU_USER:-jobscout-gw}"
OLLAMA_MODEL="${JOBSCOUT_OLLAMA_MODEL:-qwen2.5-coder:0.5b}"
CONFIG_DIR="${HOME}/.config/jobscout-gateway"
ENV_FILE="${CONFIG_DIR}/env"
OWNERS_FILE="${CONFIG_DIR}/owners.json"
CA_FILE="${CONFIG_DIR}/bindu-ca.crt"
UNIT_DIR="${HOME}/.config/systemd/user"
UNIT_FILE="${UNIT_DIR}/jobscout-gateway.service"

mkdir -p "${CONFIG_DIR}" "${UNIT_DIR}"
chmod 700 "${CONFIG_DIR}"

echo "[1/6] Testing and building jobscout-gateway and jobscout-push..."
(cd "${TOOLS_DIR}" && go test ./... && mkdir -p bin && go build -o bin/jobscout-gateway ./cmd/jobscout-gateway && go build -o bin/jobscout-push ./cmd/jobscout-push)

echo "[2/6] Fetching Bindu Cluster Root CA from official /api/v1/ca.crt..."
curl -fsSk https://127.0.0.1:8444/api/v1/ca.crt -o "${CA_FILE}"
chmod 600 "${CA_FILE}"

echo "[3/6] Ensuring least-privilege Bindu user '${BINDU_SVC_USER}' (role: application)..."
NEED_RESTART=0
if ! bindu-studio access-control list 2>/dev/null | awk '{print $1}' | grep -qx "${BINDU_SVC_USER}" || [[ ! -f "${ENV_FILE}" ]]; then
  SVC_PASS="Js9$(openssl rand -hex 12)aZ"
  bindu-studio access-control add-user \
    --username "${BINDU_SVC_USER}" \
    --password "${SVC_PASS}" \
    --role application \
    --yes
  cat > "${ENV_FILE}" <<EOF
BINDU_AUTH_USER=${BINDU_SVC_USER}
BINDU_AUTH_PASS=${SVC_PASS}
EOF
  chmod 600 "${ENV_FILE}"
  unset SVC_PASS
  NEED_RESTART=1
else
  echo "  • User '${BINDU_SVC_USER}' and ${ENV_FILE} already configured."
fi

if [[ "${NEED_RESTART}" -eq 1 ]]; then
  echo "  • Restarting bindu-root.service to load updated accessControlConfig..."
  systemctl --user restart bindu-root.service
  for _ in $(seq 1 30); do
    if curl -fsSk https://127.0.0.1:8444/api/v1/ca.crt >/dev/null 2>&1; then
      break
    fi
    sleep 0.5
  done
fi

echo "[4/6] Ensuring owners registry (${OWNERS_FILE})..."
if [[ ! -f "${OWNERS_FILE}" ]]; then
  ME_USER="$(whoami | tr '[:upper:]' '[:lower:]')"
  "${SCRIPT_DIR}/add_owner.sh" "${ME_USER}" "${ME_USER}" "${OWNERS_FILE}"
  chmod 600 "${OWNERS_FILE}"
else
  echo "  • Existing ${OWNERS_FILE} preserved."
fi

echo "[5/6] Installing systemd --user service (${UNIT_FILE})..."
cat > "${UNIT_FILE}" <<EOF
[Unit]
Description=MAS-JobScout Owner-Isolated Bindu Gateway & Private Portal (Local Ollama)
After=network-online.target bindu-root.service
Wants=bindu-root.service

[Service]
Type=simple
WorkingDirectory=${TOOLS_DIR}
EnvironmentFile=${ENV_FILE}
ExecStart=${TOOLS_DIR}/bin/jobscout-gateway \\
  --listen 127.0.0.1:8788 \\
  --owners ${OWNERS_FILE} \\
  --bindu-mqtt 127.0.0.1:1885 \\
  --bindu-sql https://127.0.0.1:8444/api/v1/messages/sql \\
  --bindu-ca ${CA_FILE} \\
  --public-url ${PUBLIC_URL} \\
  --ollama-model ${OLLAMA_MODEL} \\
  --secure-cookie=true
Restart=always
RestartSec=3

[Install]
WantedBy=default.target
EOF

systemctl --user daemon-reload
systemctl --user enable --now jobscout-gateway.service
sleep 1

echo "[6/6] Verifying local health..."
curl -fsS http://127.0.0.1:8788/healthz && echo ""
echo ""
echo "To invite a friend (hot-reloaded automatically, zero restart needed):"
echo "  ${SCRIPT_DIR}/add_owner.sh <friend_id> \"<Alias>\" ${OWNERS_FILE}"
