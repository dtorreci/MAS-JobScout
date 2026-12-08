#!/usr/bin/env bash
# ==============================================================================
# MAS-JobScout — Career Intelligence MAS Deployment & Offline Preflight Pipeline
# Bindu Sovereign AI Fabric v0.52.520 | Zero-Mutation Dry-Run Gate + Merge
# ==============================================================================
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
STUDIO_BIN="${STUDIO_BIN:-$(command -v bindu-studio || echo "${HOME}/.local/bin/bindu-studio")}"
AUTH="${BINDU_STUDIO_AUTH:-}"
ROOT_URL="${ROOT_URL:-}"
DRY_RUN=false
RUN_REST_DRY_RUN=false
RUN_AI_DRY_RUN=false

while [[ "$#" -gt 0 ]]; do
  case "$1" in
    --auth) AUTH="$2"; shift 2 ;;
    --root-url) ROOT_URL="$2"; shift 2 ;;
    --dry-run) DRY_RUN=true; shift ;;
    --with-rest-dry-run) RUN_REST_DRY_RUN=true; shift ;;
    --with-ai-dry-run) RUN_AI_DRY_RUN=true; shift ;;
    -y|--yes) shift ;;
    -h|--help)
      cat <<EOF
Usage: $0 [options]

Options:
  --auth <user:pass>    Basic auth credentials for Bindu Root Management API
  --root-url <url>      Bindu Root base URL (optional; defaults to binduConfig.json)
  --dry-run             Execute Step 0 offline Preflight Validation Gate only (zero cluster mutation)
  --with-rest-dry-run   Also execute live HTTP dry-runs against Tier 1 keyless job & ATS REST APIs
  --with-ai-dry-run     Also execute live Ollama inference dry-run for jobscout-semantic-reviewer
  -y, --yes             Non-interactive mode
  -h, --help            Show this help message
EOF
      exit 0
      ;;
    *) echo "Unknown flag: $1"; exit 1 ;;
  esac
done

AUTH_FLAGS=()
if [[ -n "${AUTH}" ]]; then AUTH_FLAGS+=("--auth" "${AUTH}"); fi
if [[ -n "${ROOT_URL}" ]]; then AUTH_FLAGS+=("--root-url" "${ROOT_URL}"); fi

echo "================================================================="
echo "MAS-JobScout — BINDU v0.52.520 VALIDATION & DEPLOYMENT PIPELINE"
echo "================================================================="

# =================================================================
# STEP 0: MANDATORY OFFLINE PREFLIGHT VALIDATION GATE
# =================================================================
echo "[Step 0] Running Offline Preflight Validation Gate..."

echo "  • 0a. Validating Level 0 Message Types (poc_message_types.json)..."
"${STUDIO_BIN}" message-types validate \
  --config "${SCRIPT_DIR}/poc_message_types.json"

echo "  • 0b. Validating Level 2 CEL Reactors (poc_cel_reactor_config.json)..."
"${STUDIO_BIN}" cel-reactor validate \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json"

echo "  • 0c. Running in-process CEL dry-runs (Relevance Gate, Scoring Fusion, Alert, Triage, Follow-Up, Geo-Locagram)..."
"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-relevance-gate \
  --payload '{"job_id":"himalayas-demo-001","candidate_id":"cand-01","source":"Himalayas","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","location":"Europe (100% remote)","country_code":"EU","work_model_hint":"remote","url":"https://jobs.ashbyhq.com/linear/demo-001","date_posted":"2026-12-08","salary_text":"EUR 85000-105000","tags_csv":"python,fastapi,postgresql","description":"Permanent full-time 100% remote EU role building distributed Python, FastAPI, PostgreSQL, Docker, and Kubernetes APIs.","latitude":52.52,"longitude":13.405}' \
  --db-rows '[{"candidate_id":"cand-01","full_name":"Alex Rivera","email":"alex@jobscout.local","city":"Madrid","country":"Spain","remote_regions_csv":"Spain,Europe,EU,EMEA,Worldwide,Anywhere,Global","allow_remote":1,"allow_hybrid":1,"allow_onsite":0,"allow_freelance":0,"spoken_languages_csv":"English,Spanish","primary_category":"Backend","tier1_roles_csv":"Senior Backend Engineer,Senior Python Developer,Backend Python Engineer","tier2_roles_csv":"AI Engineer,Platform Engineer","core_skills_csv":"python,fastapi,postgresql,docker,kubernetes","bonus_skills_csv":"redis,kafka,llm","reject_title_keywords_csv":"intern,internship,sales manager","former_employers_csv":"oldcorp","alert_threshold":75.0,"cv_summary":"7+ years backend engineer in Python, FastAPI, PostgreSQL, and distributed cloud systems.","applied_companies_csv":"stripe","triaged_urls_csv":""}]' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-scoring-fusion \
  --payload '{"job_id":"himalayas-demo-001","candidate_id":"cand-01","source":"Himalayas","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","location":"Europe (100% remote)","url":"https://jobs.ashbyhq.com/linear/demo-001","date_posted":"2026-12-08","salary_text":"EUR 85000-105000","taxonomy_tags":"Backend,Tech","seniority_level":"Senior","heuristic_score":92.0,"work_model_truth":"remote_eligible","is_freelance":false,"allow_freelance":false,"language_ok":true,"ai_fit_score":88.0,"ai_verdict":"100% EU remote permanent role matching core Python and distributed systems stack.","candidate_email":"alex@jobscout.local","alert_threshold":75.0,"latitude":52.52,"longitude":13.405}' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-alert-dispatcher \
  --payload '{"job_id":"himalayas-demo-001","candidate_id":"cand-01","source":"Himalayas","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","location":"Europe (100% remote)","url":"https://jobs.ashbyhq.com/linear/demo-001","taxonomy_tags":"Backend,Tech","seniority_level":"Senior","work_model_truth":"remote_eligible","heuristic_score":92.0,"ai_fit_score":88.0,"final_score":89.4,"fit_tier":"top_match","needs_manual_check":false,"is_disqualified":false,"fit_summary":"Strong EU remote match.","candidate_email":"alex@jobscout.local","alert_threshold":75.0,"latitude":52.52,"longitude":13.405}' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-triage-to-application \
  --payload '{"disposition_id":"disp-001","candidate_id":"cand-01","job_id":"himalayas-demo-001","url":"https://jobs.ashbyhq.com/linear/demo-001","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","action":"applied","notes":"Submitted tailored CV via Ashby."}' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-followup-notifier \
  --head '{"$producer":"linear"}' \
  --payload '{"action":"jobscout_application_followup","actual_time":"2026-12-15T09:00:00Z","custom_payload":"{\"company_key\":\"linear\"}"}' \
  --db-rows '[{"company_key":"linear","company_name":"Linear","role_title":"Senior Backend Python Engineer","status":"applied_pending"}]' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-geolocagram-projector \
  --payload '{"job_id":"himalayas-demo-001","candidate_id":"cand-01","source":"GermanTechJobs","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","location":"Berlin, Germany (100% remote)","url":"https://jobs.ashbyhq.com/linear/demo-001","taxonomy_tags":"Backend,Tech","seniority_level":"Senior","work_model_truth":"remote_eligible","heuristic_score":92.0,"ai_fit_score":88.0,"final_score":89.4,"fit_tier":"top_match","needs_manual_check":false,"is_disqualified":false,"fit_summary":"Strong EU remote match.","latitude":52.52,"longitude":13.405}' \
  --json >/dev/null

echo "  • 0d. Validating Level 2 REST Reactors (poc_rest_reactor_config.json — 17 sources)..."
REST_SANDBOX="$(mktemp -d /tmp/jobscout-rest-validate-XXXXXX)"
trap 'rm -rf "${REST_SANDBOX}"' EXIT
mkdir -p "${REST_SANDBOX}/runtime/config"
ln -s "${HOME}/.bindu/root/releases" "${REST_SANDBOX}/releases"
cp "${SCRIPT_DIR}/poc_message_types.json" "${REST_SANDBOX}/runtime/config/messageTypesConfiguration.json"
echo '{"role":"root"}' > "${REST_SANDBOX}/runtime/config/binduConfig.json"

"${STUDIO_BIN}" rest-reactor validate \
  --base-dir "${REST_SANDBOX}" \
  --file "${SCRIPT_DIR}/poc_rest_reactor_config.json"

if [[ "${RUN_REST_DRY_RUN}" == "true" ]]; then
  echo "  • 0d-bis. Running live Tier 1 REST dry-runs (Himalayas, Remotive, Jobicy, Arbeitnow, HN Algolia, Greenhouse, Ashby, Rippling)..."
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-himalayas --payload '{"feed_name":"himalayas","candidate_id":"cand-01","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-remotive --payload '{"feed_name":"remotive","candidate_id":"cand-01","category":"software-dev","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-jobicy --payload '{"feed_name":"jobicy","candidate_id":"cand-01","geo":"emea","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-arbeitnow --payload '{"feed_name":"arbeitnow","candidate_id":"cand-01","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-hn-algolia --payload '{"feed_name":"hn_algolia","candidate_id":"cand-01","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-ats-greenhouse --payload '{"feed_name":"greenhouse","candidate_id":"cand-01","company_slug":"stripe","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-ats-ashby --payload '{"feed_name":"ashby","candidate_id":"cand-01","company_slug":"linear","item_index":0}' --json >/dev/null
  "${STUDIO_BIN}" rest-reactor dry-run --base-dir "${REST_SANDBOX}" --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --reactor-id jobscout-rest-ats-rippling --payload '{"feed_name":"rippling","candidate_id":"cand-01","company_slug":"rippling","item_index":0}' --json >/dev/null
fi

echo "  • 0e. Validating Level 2 Semantic AI Reactors (poc_semantic_reactor_config.json)..."
"${STUDIO_BIN}" semantic-ai-reactor validate \
  --file "${SCRIPT_DIR}/poc_semantic_reactor_config.json" \
  --config "${SCRIPT_DIR}/poc_message_types.json"

echo "  • 0f. Validating Level 2 Dashboards (poc_dashboards.json — 7 views)..."
"${STUDIO_BIN}" dashboard validate \
  --file "${SCRIPT_DIR}/poc_dashboards.json"

echo "  • 0f-bis. Validating Integrated Go BPR Plugin (bindu-jobscout-plugin --strict)..."
"${STUDIO_BIN}" plugin doctor \
  --source "${SCRIPT_DIR}/bindu-jobscout-plugin" \
  --config "${SCRIPT_DIR}/poc_message_types.json" \
  --strict

echo "  • 0g. Validating Level 3 Solution Manifest (solution.json --strict)..."
"${STUDIO_BIN}" solution validate \
  --file "${SCRIPT_DIR}/solution.json" \
  --strict

echo "Step 0 Preflight Validation Gate PASSED (exit code 0)."

if [[ "${DRY_RUN}" == "true" ]]; then
  echo "Dry-run mode completed. Zero changes deployed to Bindu Root."
  exit 0
fi

if [[ -z "${AUTH}" ]]; then
  echo "Credentials required for live deployment: ./deploy_mas_solution.sh --auth <user:pass> --yes"
  exit 1
fi

# =================================================================
# STEP 1-3: NON-DESTRUCTIVE MERGE ROLLOUT
# =================================================================
echo "[Step 1] Merging Level 0 Message Types..."
"${STUDIO_BIN}" message-types merge --in-path "${SCRIPT_DIR}/poc_message_types.json" --all --yes "${AUTH_FLAGS[@]}"

echo "[Step 2] Merging CEL, REST, Semantic AI Reactors, Dashboards & BPR Plugin..."
"${STUDIO_BIN}" cel-reactor merge --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" --yes "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" rest-reactor merge --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --yes "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" semantic-ai-reactor merge --file "${SCRIPT_DIR}/poc_semantic_reactor_config.json" --all --yes "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" dashboard merge --file "${SCRIPT_DIR}/poc_dashboards.json" --yes "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" plugin certify --source "${SCRIPT_DIR}/bindu-jobscout-plugin" --out "${SCRIPT_DIR}/bindu-jobscout-plugin-1.0.0.tar.gz"
"${STUDIO_BIN}" plugin apply --bundle "${SCRIPT_DIR}/bindu-jobscout-plugin-1.0.0.tar.gz" --target root "${AUTH_FLAGS[@]}"

echo "[Step 3] Registering solution manifest & exporting sealed bundle..."
"${STUDIO_BIN}" solution register "${SCRIPT_DIR}/solution.json" --yes "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" solution export --file "${SCRIPT_DIR}/solution.json" --out "${SCRIPT_DIR}/solution.bundle.json" "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" solution validate --file "${SCRIPT_DIR}/solution.bundle.json" --strict

echo "================================================================="
echo "DEPLOYMENT COMPLETED: jobscout-career-intelligence-mas v1.0.0"
echo "================================================================="
