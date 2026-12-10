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

echo "  • 0c. Running in-process CEL dry-runs (Relevance Gate, Scoring Fusion + Funding Boost + Salary Comps, Alert, Triage, Follow-Up, Geo-Locagram, Shortlist CV Tailor Gate, Interview Prep Gate)..."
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
  --payload '{"job_id":"himalayas-demo-001","candidate_id":"cand-01","source":"HiringCafe MCP","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","location":"Europe (100% remote)","url":"https://jobs.ashbyhq.com/linear/demo-001","date_posted":"2026-12-08","salary_text":"EUR 85000-105000","taxonomy_tags":"Backend,Tech","seniority_level":"Senior","heuristic_score":92.0,"work_model_truth":"remote_eligible","is_freelance":false,"allow_freelance":false,"language_ok":true,"ai_fit_score":88.0,"ai_verdict":"100% EU remote permanent role matching core Python and distributed systems stack.","missing_keywords_csv":"graphql,terraform","ats_gap_notes":"Strong Python/Kubernetes alignment; highlight IaC exposure.","candidate_email":"alex@jobscout.local","alert_threshold":75.0,"latitude":52.52,"longitude":13.405}' \
  --db-rows '[{"row_kind":"funding","company_key":"linear","round_type":"Series B","amount_text":"$35M","funding_source":"TechCrunch Venture","announced_at":"2026-12-01","seniority_level":"","comp_count":0,"sample_salaries":""},{"row_kind":"salary","company_key":"","round_type":"","amount_text":"","funding_source":"","announced_at":"","seniority_level":"Senior","comp_count":8,"sample_salaries":"EUR 85000-105000, $150,000-$190,000"}]' \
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
  --head '{"$producer":"cand-01:linear"}' \
  --payload '{"action":"jobscout_application_followup","actual_time":"2026-12-15T09:00:00Z","custom_payload":"{\"candidate_id\":\"cand-01\",\"company_key\":\"linear\"}"}' \
  --db-rows '[{"app_key":"cand-01:linear","candidate_id":"cand-01","company_key":"linear","company_name":"Linear","role_title":"Senior Backend Python Engineer","status":"applied_pending"}]' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-geolocagram-projector \
  --payload '{"job_id":"himalayas-demo-001","candidate_id":"cand-01","source":"GermanTechJobs","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","location":"Berlin, Germany (100% remote)","url":"https://jobs.ashbyhq.com/linear/demo-001","taxonomy_tags":"Backend,Tech","seniority_level":"Senior","work_model_truth":"remote_eligible","heuristic_score":92.0,"ai_fit_score":88.0,"final_score":94.4,"fit_tier":"top_match","needs_manual_check":false,"is_disqualified":false,"fit_summary":"[RECENTLY FUNDED +5] Strong EU remote match.","latitude":52.52,"longitude":13.405}' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-shortlist-prep-gate \
  --payload '{"disposition_id":"disp-002","candidate_id":"cand-01","job_id":"himalayas-demo-001","url":"https://jobs.ashbyhq.com/linear/demo-001","company":"Linear","company_key":"linear","title":"Senior Backend Python Engineer","action":"shortlisted","notes":"Top priority EU remote match."}' \
  --db-rows '[{"row_kind":"profile","candidate_id":"cand-01","job_id":"","full_name":"Alex Rivera","primary_category":"Backend","tier1_roles_csv":"Senior Backend Engineer,Staff Python Engineer","core_skills_csv":"python,fastapi,postgresql,docker,kubernetes","bonus_skills_csv":"kafka,llm","cv_summary":"7+ years backend engineer building distributed Python/Go platforms.","salary_text":"","missing_keywords_csv":"","ats_gap_notes":"","funding_signal_summary":"","fit_summary":"","job_description":""},{"row_kind":"scored","candidate_id":"cand-01","job_id":"himalayas-demo-001","full_name":"","primary_category":"","tier1_roles_csv":"","core_skills_csv":"","bonus_skills_csv":"","cv_summary":"","salary_text":"EUR 85000-105000","missing_keywords_csv":"graphql,terraform","ats_gap_notes":"Highlight IaC experience.","funding_signal_summary":"Series B ($35M via TechCrunch Venture, 2026-12-01)","fit_summary":"Strong EU remote match.","job_description":""},{"row_kind":"raw","candidate_id":"cand-01","job_id":"himalayas-demo-001","full_name":"","primary_category":"","tier1_roles_csv":"","core_skills_csv":"","bonus_skills_csv":"","cv_summary":"","salary_text":"","missing_keywords_csv":"","ats_gap_notes":"","funding_signal_summary":"","fit_summary":"","job_description":"Build distributed Python, GraphQL, PostgreSQL, and Terraform-managed Kubernetes services."}]' \
  --json >/dev/null

"${STUDIO_BIN}" cel-reactor dry-run \
  --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" \
  --message-types "${SCRIPT_DIR}/poc_message_types.json" \
  --reactor-id jobscout-interview-prep-gate \
  --payload '{"candidate_id":"cand-01","company_name":"Linear","company_key":"linear","role_title":"Senior Backend Python Engineer","status":"in_process","source_portal":"Gmail AI Sync","date_applied":"2026-12-08","last_update_date":"2026-12-10","follow_up_days":3,"reason":"Invited to technical architecture round."}' \
  --db-rows '[{"row_kind":"profile","candidate_id":"cand-01","company_key":"","full_name":"Alex Rivera","primary_category":"Backend","core_skills_csv":"python,fastapi,postgresql,docker,kubernetes","min_salary":90000,"currency":"EUR","cv_summary":"7+ years backend engineer building distributed systems.","salary_text":"","missing_keywords_csv":"","fit_summary":"","market_salary_context":"","funding_context":""},{"row_kind":"scored","candidate_id":"cand-01","company_key":"linear","full_name":"","primary_category":"","core_skills_csv":"","min_salary":0,"currency":"","cv_summary":"","salary_text":"EUR 85000-105000","missing_keywords_csv":"graphql,terraform","fit_summary":"[RECENTLY FUNDED +5] Strong EU remote match.","market_salary_context":"Senior peer comps (8 postings): EUR 85000-105000, $150,000-$190,000","funding_context":""},{"row_kind":"funding","candidate_id":"","company_key":"linear","full_name":"","primary_category":"","core_skills_csv":"","min_salary":0,"currency":"","cv_summary":"","salary_text":"","missing_keywords_csv":"","fit_summary":"","market_salary_context":"","funding_context":"Series B ($35M via TechCrunch Venture, 2026-12-01)"}]' \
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

echo "  • 0f. Validating Level 2 Dashboards (poc_dashboards.json — 10 views)..."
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

wait_bindu_ready() {
  sleep 4
  for _ in $(seq 1 30); do
    if (exec 3<>/dev/tcp/127.0.0.1/9444) 2>/dev/null; then
      exec 3>&-
      return 0
    fi
    sleep 0.5
  done
}

# =================================================================
# STEP 1-3: NON-DESTRUCTIVE MERGE ROLLOUT
# =================================================================
echo "[Step 1] Merging Level 0 Message Types..."
"${STUDIO_BIN}" message-types merge --in-path "${SCRIPT_DIR}/poc_message_types.json" --all --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready

echo "[Step 2] Merging CEL, REST, Semantic AI Reactors, Dashboards & BPR Plugin..."
if ! "${STUDIO_BIN}" secrets list 2>/dev/null | awk '{print $1}' | grep -qx "OLLAMA_LOCAL_KEY"; then
  echo "  • Provisioning OLLAMA_LOCAL_KEY in Bindu encrypted secrets vault..."
  "${STUDIO_BIN}" secrets set OLLAMA_LOCAL_KEY ollama-local --yes
fi
"${STUDIO_BIN}" cel-reactor merge --file "${SCRIPT_DIR}/poc_cel_reactor_config.json" --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready
"${STUDIO_BIN}" rest-reactor merge --file "${SCRIPT_DIR}/poc_rest_reactor_config.json" --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready
"${STUDIO_BIN}" semantic-ai-reactor merge --file "${SCRIPT_DIR}/poc_semantic_reactor_config.json" --all --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready
"${STUDIO_BIN}" dashboard merge --file "${SCRIPT_DIR}/poc_dashboards.json" --yes "${AUTH_FLAGS[@]}"
wait_bindu_ready
"${STUDIO_BIN}" plugin certify --source "${SCRIPT_DIR}/bindu-jobscout-plugin" --out "${SCRIPT_DIR}/bindu-jobscout-plugin-1.1.0.tar.gz"
"${STUDIO_BIN}" plugin apply --bundle "${SCRIPT_DIR}/bindu-jobscout-plugin-1.1.0.tar.gz" --target root "${AUTH_FLAGS[@]}"
wait_bindu_ready

echo "[Step 3] Registering solution manifest & exporting sealed bundle..."
"${STUDIO_BIN}" solution register --file "${SCRIPT_DIR}/solution.json" --yes "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" solution export --file "${SCRIPT_DIR}/solution.json" --out "${SCRIPT_DIR}/solution.bundle.json" "${AUTH_FLAGS[@]}"
"${STUDIO_BIN}" solution validate --file "${SCRIPT_DIR}/solution.bundle.json" --strict

echo "================================================================="
echo "DEPLOYMENT COMPLETED: jobscout-career-intelligence-mas v1.1.0"
echo "================================================================="
