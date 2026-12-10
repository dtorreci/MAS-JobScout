#!/usr/bin/env bash
set -euo pipefail

# Inspect MAS-JobScout gateway access, auth, dashboard, profile, sweep, and triage events
# from systemd journald (never logs tokens, hashes, or CV contents).
#
# Usage:
#   ./access_log.sh
#   ./access_log.sh --since "24 hours ago"
#   ./access_log.sh --owner alice
#   ./access_log.sh --follow

SINCE="7 days ago"
OWNER_FILTER=""
FOLLOW=0
LIMIT=30

while [[ $# -gt 0 ]]; do
  case "$1" in
    --since) SINCE="${2:?missing value for --since}"; shift 2 ;;
    --owner) OWNER_FILTER="${2:?missing value for --owner}"; shift 2 ;;
    --lines|-n) LIMIT="${2:?missing value for --lines}"; shift 2 ;;
    --follow|-f) FOLLOW=1; shift ;;
    -h|--help) sed -n '3,11p' "$0"; exit 0 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

PATTERN='\[(auth|portal|dashboard|profile|sweep|triage)\]'

if [[ "${FOLLOW}" -eq 1 ]]; then
  if [[ -n "${OWNER_FILTER}" ]]; then
    exec journalctl --user -u jobscout-gateway.service -f --no-pager | grep --line-buffered -E "${PATTERN}" | grep --line-buffered "owner=${OWNER_FILTER}\b"
  else
    exec journalctl --user -u jobscout-gateway.service -f --no-pager | grep --line-buffered -E "${PATTERN}"
  fi
fi

LOGS="$(journalctl --user -u jobscout-gateway.service --since "${SINCE}" --no-pager | grep -E "${PATTERN}" || true)"
if [[ -n "${OWNER_FILTER}" ]]; then
  LOGS="$(printf '%s\n' "${LOGS}" | grep -E "owner=${OWNER_FILTER}\b" || true)"
fi

if [[ -z "${LOGS}" ]]; then
  echo "No jobscout-gateway access events found since '${SINCE}'${OWNER_FILTER:+ for owner '${OWNER_FILTER}'}."
  exit 0
fi

echo "=== Recent jobscout-gateway events (last ${LIMIT}) ==="
printf '%s\n' "${LOGS}" | tail -n "${LIMIT}"
