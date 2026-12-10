package main

import (
	"fmt"
	"strings"
)

// OwnerDashboardPayload is the strictly owner-scoped response rendered by the private portal.
type OwnerDashboardPayload struct {
	Owner          OwnerMeta        `json:"owner"`
	PrivacyPosture PrivacyPosture   `json:"privacy_posture"`
	GeneratedAt    string           `json:"generated_at"`
	Profile        map[string]any   `json:"profile"`
	KPIs           DashboardKPIs    `json:"kpis"`
	Funnel         PipelineFunnel   `json:"funnel"`
	Opportunities  []map[string]any `json:"opportunities"`
	Disqualified   []map[string]any `json:"disqualified"`
	Applications   []map[string]any `json:"applications"`
	FollowUps      []map[string]any `json:"followups"`
	CVTailoring    []map[string]any `json:"cv_tailoring"`
	InterviewPrep  []map[string]any `json:"interview_prep"`
	FundingSignals []map[string]any `json:"funding_signals"`
}

type PipelineFunnel struct {
	RawIngested   int `json:"raw_ingested"`
	GateQualified int `json:"gate_qualified"`
	AIVerdicts    int `json:"ai_verdicts"`
	ScoredTotal   int `json:"scored_total"`
	PendingJobs   int `json:"pending_jobs"`
	PendingTailor int `json:"pending_tailor"`
	PendingPrep   int `json:"pending_prep"`
}

type OwnerMeta struct {
	OwnerID     string `json:"owner_id"`
	DisplayName string `json:"display_name"`
	BinduGroup  string `json:"bindu_group"`
}

type PrivacyPosture struct {
	AIEngine        string `json:"ai_engine"`
	CloudForwarding bool   `json:"cloud_forwarding"`
	RawCVPersisted  bool   `json:"raw_cv_persisted"`
	OwnerIsolation  string `json:"owner_isolation"`
}

type DashboardKPIs struct {
	OpportunitiesCount int `json:"opportunities_count"`
	TopMatchesCount    int `json:"top_matches_count"`
	FundedMatchesCount int `json:"funded_matches_count"`
	ApplicationsCount  int `json:"applications_count"`
	TailoringCount     int `json:"tailoring_count"`
	InterviewPrepCount int `json:"interview_prep_count"`
	FollowUpsDueCount  int `json:"followups_due_count"`
}

func sqlInClause(ids []string) (string, error) {
	if len(ids) == 0 {
		return "", fmt.Errorf("empty identifier list")
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		if !safeGroupRe.MatchString(id) {
			return "", fmt.Errorf("unsafe identifier %q rejected", id)
		}
		parts = append(parts, "'"+id+"'")
	}
	return "(" + strings.Join(parts, ", ") + ")", nil
}

func BuildOwnerProfileSQL(owner *OwnerConfig) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`SELECT
  "$when" AS updated_at,
  json_extract(raw_json, '$.fields.candidate_id') AS candidate_id,
  json_extract(raw_json, '$.fields.full_name') AS full_name,
  COALESCE(json_extract(raw_json, '$.fields.city'), '') AS city,
  json_extract(raw_json, '$.fields.country') AS country,
  json_extract(raw_json, '$.fields.remote_regions_csv') AS remote_regions_csv,
  COALESCE(CAST(json_extract(raw_json, '$.fields.allow_remote') AS INTEGER), 1) AS allow_remote,
  COALESCE(CAST(json_extract(raw_json, '$.fields.allow_hybrid') AS INTEGER), 0) AS allow_hybrid,
  COALESCE(CAST(json_extract(raw_json, '$.fields.allow_onsite') AS INTEGER), 0) AS allow_onsite,
  COALESCE(CAST(json_extract(raw_json, '$.fields.allow_freelance') AS INTEGER), 0) AS allow_freelance,
  json_extract(raw_json, '$.fields.spoken_languages_csv') AS spoken_languages_csv,
  json_extract(raw_json, '$.fields.primary_category') AS primary_category,
  json_extract(raw_json, '$.fields.tier1_roles_csv') AS tier1_roles_csv,
  COALESCE(json_extract(raw_json, '$.fields.tier2_roles_csv'), '') AS tier2_roles_csv,
  json_extract(raw_json, '$.fields.core_skills_csv') AS core_skills_csv,
  COALESCE(json_extract(raw_json, '$.fields.bonus_skills_csv'), '') AS bonus_skills_csv,
  COALESCE(json_extract(raw_json, '$.fields.reject_title_keywords_csv'), '') AS reject_title_keywords_csv,
  COALESCE(json_extract(raw_json, '$.fields.former_employers_csv'), '') AS former_employers_csv,
  COALESCE(CAST(json_extract(raw_json, '$.fields.min_salary') AS REAL), 0.0) AS min_salary,
  COALESCE(json_extract(raw_json, '$.fields.currency'), 'EUR') AS currency,
  COALESCE(CAST(json_extract(raw_json, '$.fields.alert_threshold') AS REAL), 75.0) AS alert_threshold,
  json_extract(raw_json, '$.fields.cv_summary') AS cv_summary
FROM v_messages
WHERE "$type" = 'CandidateProfile'
  AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
ORDER BY datetime("$when") DESC
LIMIT 1`, inIDs), nil
}

func BuildOwnerOpportunitiesSQL(owner *OwnerConfig) (string, error) {
	return buildOwnerOpportunitiesByDisqSQL(owner, 0)
}

func BuildOwnerDisqualifiedOpportunitiesSQL(owner *OwnerConfig) (string, error) {
	return buildOwnerOpportunitiesByDisqSQL(owner, 1)
}

func buildOwnerOpportunitiesByDisqSQL(owner *OwnerConfig, disqFlag int) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`WITH latest AS (
  SELECT
    "$when" AS scored_at,
    json_extract(raw_json, '$.fields.job_id') AS job_id,
    json_extract(raw_json, '$.fields.company') AS company,
    json_extract(raw_json, '$.fields.company_key') AS company_key,
    json_extract(raw_json, '$.fields.title') AS title,
    json_extract(raw_json, '$.fields.location') AS location,
    json_extract(raw_json, '$.fields.source') AS source,
    json_extract(raw_json, '$.fields.url') AS url,
    COALESCE(json_extract(raw_json, '$.fields.salary_text'), 'Not listed') AS salary_text,
    json_extract(raw_json, '$.fields.work_model_truth') AS work_model_truth,
    json_extract(raw_json, '$.fields.seniority_level') AS seniority_level,
    json_extract(raw_json, '$.fields.taxonomy_tags') AS taxonomy_tags,
    CAST(json_extract(raw_json, '$.fields.final_score') AS REAL) AS final_score,
    json_extract(raw_json, '$.fields.fit_tier') AS fit_tier,
    COALESCE(CAST(json_extract(raw_json, '$.fields.is_disqualified') AS INTEGER), 0) AS is_disqualified,
    COALESCE(CAST(json_extract(raw_json, '$.fields.recently_funded') AS INTEGER), 0) AS recently_funded,
    COALESCE(json_extract(raw_json, '$.fields.funding_signal_summary'), '') AS funding_signal_summary,
    COALESCE(json_extract(raw_json, '$.fields.missing_keywords_csv'), '') AS missing_keywords_csv,
    COALESCE(json_extract(raw_json, '$.fields.ats_gap_notes'), '') AS ats_gap_notes,
    COALESCE(json_extract(raw_json, '$.fields.market_salary_context'), '') AS market_salary_context,
    json_extract(raw_json, '$.fields.fit_summary') AS fit_summary,
    ROW_NUMBER() OVER (PARTITION BY json_extract(raw_json, '$.fields.job_id') ORDER BY datetime("$when") DESC) AS rn
  FROM v_messages
  WHERE "$type" = 'ScoredJobOpportunity'
    AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
),
hidden_jobs AS (
  SELECT DISTINCT json_extract(raw_json, '$.fields.job_id') AS job_id
  FROM v_messages
  WHERE "$type" = 'JobDispositionEvent'
    AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
    AND json_extract(raw_json, '$.fields.action') = 'hidden'
)
SELECT scored_at, job_id, company, company_key, title, location, source, url, salary_text, work_model_truth, seniority_level, taxonomy_tags, final_score, fit_tier, is_disqualified, recently_funded, funding_signal_summary, missing_keywords_csv, ats_gap_notes, market_salary_context, fit_summary
FROM latest
WHERE rn = 1 AND is_disqualified = %d AND job_id NOT IN (SELECT job_id FROM hidden_jobs)
ORDER BY final_score DESC, scored_at DESC
LIMIT 100`, inIDs, inIDs, disqFlag), nil
}

func BuildOwnerApplicationsSQL(owner *OwnerConfig) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`WITH latest_apps AS (
  SELECT
    json_extract(raw_json, '$.fields.company_name') AS company_name,
    json_extract(raw_json, '$.fields.company_key') AS company_key,
    json_extract(raw_json, '$.fields.role_title') AS role_title,
    json_extract(raw_json, '$.fields.status') AS status,
    json_extract(raw_json, '$.fields.source_portal') AS source_portal,
    json_extract(raw_json, '$.fields.date_applied') AS date_applied,
    json_extract(raw_json, '$.fields.last_update_date') AS last_update_date,
    COALESCE(json_extract(raw_json, '$.fields.reason'), '') AS reason,
    ROW_NUMBER() OVER (PARTITION BY LOWER(json_extract(raw_json, '$.fields.company_key')) ORDER BY datetime("$when") DESC) AS rn
  FROM v_messages
  WHERE "$type" = 'ApplicationRecord'
    AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
    AND json_extract(raw_json, '$.fields.status') != 'ignore'
)
SELECT company_name, company_key, role_title, status, source_portal, date_applied, last_update_date, reason
FROM latest_apps
WHERE rn = 1
ORDER BY last_update_date DESC
LIMIT 100`, inIDs), nil
}

func BuildOwnerFollowUpsSQL(owner *OwnerConfig) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`SELECT
  "$when" AS triggered_at,
  json_extract(raw_json, '$.fields.company_name') AS company_name,
  json_extract(raw_json, '$.fields.role_title') AS role_title,
  json_extract(raw_json, '$.fields.current_status') AS current_status,
  json_extract(raw_json, '$.fields.due_since') AS due_since,
  json_extract(raw_json, '$.fields.summary') AS summary
FROM v_messages
WHERE "$type" = 'ApplicationFollowUpDue'
  AND LOWER(COALESCE(json_extract(raw_json, '$.fields.candidate_id'), '')) IN %s
ORDER BY "$when" DESC
LIMIT 50`, inIDs), nil
}

func BuildOwnerTailoringSQL(owner *OwnerConfig) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`WITH latest_tailor AS (
  SELECT
    "$when" AS generated_at,
    json_extract(raw_json, '$.fields.job_id') AS job_id,
    json_extract(raw_json, '$.fields.company') AS company,
    json_extract(raw_json, '$.fields.title') AS title,
    json_extract(raw_json, '$.fields.url') AS url,
    json_extract(raw_json, '$.fields.ats_keywords_to_add_csv') AS ats_keywords_to_add_csv,
    json_extract(raw_json, '$.fields.summary_headline') AS summary_headline,
    json_extract(raw_json, '$.fields.bullet_rewrites') AS bullet_rewrites,
    json_extract(raw_json, '$.fields.gap_mitigation_plan') AS gap_mitigation_plan,
    json_extract(raw_json, '$.fields.cover_note_hook') AS cover_note_hook,
    ROW_NUMBER() OVER (PARTITION BY json_extract(raw_json, '$.fields.job_id') ORDER BY datetime("$when") DESC) AS rn
  FROM v_messages
  WHERE "$type" = 'TailoredCVSuggestions'
    AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
)
SELECT generated_at, job_id, company, title, url, ats_keywords_to_add_csv, summary_headline, bullet_rewrites, gap_mitigation_plan, cover_note_hook
FROM latest_tailor
WHERE rn = 1
ORDER BY datetime(generated_at) DESC
LIMIT 50`, inIDs), nil
}

func BuildOwnerInterviewPrepSQL(owner *OwnerConfig) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`WITH latest_prep AS (
  SELECT
    "$when" AS prepared_at,
    json_extract(raw_json, '$.fields.company_name') AS company_name,
    json_extract(raw_json, '$.fields.role_title') AS role_title,
    json_extract(raw_json, '$.fields.technical_questions') AS technical_questions,
    json_extract(raw_json, '$.fields.behavioral_questions') AS behavioral_questions,
    json_extract(raw_json, '$.fields.gap_defense_strategy') AS gap_defense_strategy,
    json_extract(raw_json, '$.fields.salary_negotiation_strategy') AS salary_negotiation_strategy,
    json_extract(raw_json, '$.fields.company_research_notes') AS company_research_notes,
    ROW_NUMBER() OVER (PARTITION BY LOWER(json_extract(raw_json, '$.fields.company_name')), LOWER(json_extract(raw_json, '$.fields.role_title')) ORDER BY datetime("$when") DESC) AS rn
  FROM v_messages
  WHERE "$type" = 'InterviewPrepBrief'
    AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
)
SELECT prepared_at, company_name, role_title, technical_questions, behavioral_questions, gap_defense_strategy, salary_negotiation_strategy, company_research_notes
FROM latest_prep
WHERE rn = 1
ORDER BY datetime(prepared_at) DESC
LIMIT 50`, inIDs), nil
}

// BuildOwnerFunnelSQL returns stage counts strictly for this candidate so the portal
// shows how many postings were ingested, qualified by the Zero-AI CEL gate, and scored by Ollama.
func BuildOwnerFunnelSQL(owner *OwnerConfig) (string, error) {
	inIDs, err := sqlInClause(owner.AllowedCandidateIDs())
	if err != nil {
		return "", err
	}
	return fmt.Sprintf(`SELECT
  "$type" AS stage,
  COUNT(*) AS cnt,
  SUM(CASE WHEN datetime("$when") >= datetime('now', '-10 minutes') THEN 1 ELSE 0 END) AS recent_cnt
FROM v_messages
WHERE (
    "$type" IN ('RawJobPosting', 'JobAISemanticVerdict', 'ScoredJobOpportunity', 'CVTailoringRequest', 'TailoredCVSuggestions', 'InterviewPrepRequest', 'InterviewPrepBrief')
    OR ("$type" = 'QualifiedJobCandidate' AND COALESCE(CAST(json_extract(raw_json, '$.fields.heuristic_score') AS REAL), 0.0) >= 50.0)
  )
  AND LOWER(json_extract(raw_json, '$.fields.candidate_id')) IN %s
GROUP BY "$type"`, inIDs), nil
}

// BuildRecentAIFailuresSQL counts recent failed/timed-out jobscout AI executions (last 10 min)
// so timed-out or concurrency-dropped items do not leave the live portal spinner stuck.
func BuildRecentAIFailuresSQL() string {
	return `SELECT
  reactor_id,
  COUNT(*) AS fail_cnt
FROM (
  SELECT json_extract(raw_json, '$.fields.reactor_id') AS reactor_id
  FROM v_messages
  WHERE "$type" = 'AICognitiveProfile'
    AND datetime("$when") >= datetime('now', '-10 minutes')
    AND json_extract(raw_json, '$.fields.reactor_id') IN ('jobscout-semantic-reviewer', 'jobscout-cv-tailor', 'jobscout-interview-prep')
    AND COALESCE(json_extract(raw_json, '$.fields.execution_status'), '') != 'success'
  UNION ALL
  SELECT json_extract(raw_json, '$.fields.source') AS reactor_id
  FROM v_messages
  WHERE "$type" = 'ErrorEvent'
    AND datetime("$when") >= datetime('now', '-10 minutes')
    AND json_extract(raw_json, '$.fields.source') IN ('jobscout-semantic-reviewer', 'jobscout-cv-tailor', 'jobscout-interview-prep')
    AND COALESCE(json_extract(raw_json, '$.fields.code'), '') != 'LLM_CALL_FAILED'
)
GROUP BY reactor_id`
}

// BuildPublicFundingSignalsSQL queries open public RSS funding announcements (zero candidate PII).
func BuildPublicFundingSignalsSQL() string {
	return `SELECT
  "$when" AS detected_at,
  json_extract(raw_json, '$.fields.company') AS company,
  json_extract(raw_json, '$.fields.round_type') AS round_type,
  json_extract(raw_json, '$.fields.amount_text') AS amount_text,
  json_extract(raw_json, '$.fields.source') AS source,
  json_extract(raw_json, '$.fields.ats_hint_slug') AS ats_hint_slug,
  json_extract(raw_json, '$.fields.article_title') AS article_title,
  json_extract(raw_json, '$.fields.article_url') AS article_url
FROM v_messages
WHERE "$type" = 'CompanyFundingSignal'
ORDER BY "$when" DESC
LIMIT 60`
}
