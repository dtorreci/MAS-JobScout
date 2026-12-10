package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dtorreci/MAS-JobScout/tools/pkg/bindumqtt"
	"github.com/dtorreci/MAS-JobScout/tools/pkg/privacy"
)

// BinduBackend abstracts Bindu's official MQTT ingress (bindu/in) and read-only SQL API (/api/v1/messages/sql).
type BinduBackend interface {
	PublishBatch(envelopes []map[string]any) (int, error)
	QuerySQL(sql string) ([]map[string]any, error)
}

// LiveBinduBackend talks strictly to Bindu's official external integration channels.
type LiveBinduBackend struct {
	MQTTAddr   string
	SQLURL     string
	Username   string
	Password   string
	CAFile     string
	Insecure   bool
	HTTPClient *http.Client
}

// NewLiveBinduBackend builds a configured Bindu integration client.
func NewLiveBinduBackend(mqttAddr, sqlURL, username, password, caFile string, insecure bool) (*LiveBinduBackend, error) {
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecure, //nolint:gosec // explicit opt-in for local loopback dev
	}
	if caFile != "" {
		pemBytes, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read Bindu CA file %s: %w", caFile, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pemBytes) {
			return nil, fmt.Errorf("invalid PEM in Bindu CA file %s", caFile)
		}
		tlsCfg.RootCAs = pool
		tlsCfg.InsecureSkipVerify = false
	}
	return &LiveBinduBackend{
		MQTTAddr: mqttAddr,
		SQLURL:   strings.TrimRight(sqlURL, "/"),
		Username: username,
		Password: password,
		CAFile:   caFile,
		Insecure: insecure,
		HTTPClient: &http.Client{
			Timeout: 20 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: tlsCfg,
			},
		},
	}, nil
}

// PublishBatch connects over TLS to Bindu's mqtt_integration port and publishes SEPN envelopes to "bindu/in".
func (b *LiveBinduBackend) PublishBatch(envelopes []map[string]any) (int, error) {
	if len(envelopes) == 0 {
		return 0, nil
	}
	cli, err := bindumqtt.Dial(bindumqtt.Config{
		Addr:     b.MQTTAddr,
		Username: b.Username,
		Password: b.Password,
		CAFile:   b.CAFile,
		Insecure: b.Insecure,
		Timeout:  15 * time.Second,
	})
	if err != nil {
		return 0, err
	}
	defer cli.Close()

	published := 0
	for _, env := range envelopes {
		raw, err := json.Marshal(env)
		if err != nil {
			return published, fmt.Errorf("marshal envelope: %w", err)
		}
		if err := cli.PublishQoS1("bindu/in", raw); err != nil {
			return published, fmt.Errorf("publish envelope #%d (%v): %w", published+1, env["$type"], err)
		}
		published++
	}
	return published, nil
}

// QuerySQL executes a strictly read-only SQL query via Bindu's official POST /api/v1/messages/sql endpoint.
func (b *LiveBinduBackend) QuerySQL(sqlQuery string) ([]map[string]any, error) {
	bodyBytes, err := json.Marshal(map[string]string{"sql": sqlQuery})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, b.SQLURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.Username != "" {
		req.SetBasicAuth(b.Username, b.Password)
	}

	resp, err := b.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query Bindu SQL API: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Bindu SQL API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Status  string `json:"status"`
		Error   string `json:"error"`
		Details struct {
			Columns []string `json:"columns"`
			Rows    []any    `json:"rows"`
		} `json:"details"`
		Columns []string `json:"columns"`
		Rows    []any    `json:"rows"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode Bindu SQL response: %w", err)
	}
	if parsed.Error != "" {
		return nil, fmt.Errorf("Bindu SQL error: %s", parsed.Error)
	}

	cols := parsed.Details.Columns
	rows := parsed.Details.Rows
	if len(rows) == 0 && len(parsed.Rows) > 0 {
		cols = parsed.Columns
		rows = parsed.Rows
	}

	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		switch tv := r.(type) {
		case map[string]any:
			out = append(out, tv)
		case []any:
			m := make(map[string]any, len(cols))
			for i, col := range cols {
				if i < len(tv) {
					m[col] = tv[i]
				}
			}
			out = append(out, m)
		}
	}
	return out, nil
}

// StampProfileEnvelope enforces server-side owner identity AND runs a second-layer
// deterministic PII scrubber before publishing a transient (persist: false) envelope.
func StampProfileEnvelope(owner *OwnerConfig, binduUser string, req privacy.ProfilePayload) (map[string]any, privacy.ScrubStats, error) {
	if owner == nil {
		return nil, privacy.ScrubStats{}, fmt.Errorf("owner is nil")
	}
	now := time.Now().UTC().Format(time.RFC3339)
	group := owner.BinduGroup()

	country := strings.TrimSpace(req.Country)
	if country == "" {
		country = "Spain"
	}
	regions := strings.TrimSpace(req.RemoteRegionsCSV)
	if regions == "" {
		regions = privacy.DefaultRemoteRegions(country)
	}
	currency := strings.TrimSpace(strings.ToUpper(req.Currency))
	if currency == "" {
		currency = "EUR"
	}
	threshold := req.AlertThreshold
	if threshold <= 0 || threshold > 100 {
		threshold = 75.0
	}
	minSal := req.MinSalary
	if minSal < 0 {
		minSal = 0
	}
	rejectKws := strings.TrimSpace(strings.ToLower(req.RejectTitleKeywordsCSV))
	if rejectKws == "" {
		rejectKws = "intern,internship,sales manager,counsel,lawyer"
	}

	// Defense-in-depth server-side PII scrubbing
	var totalStats privacy.ScrubStats
	scrubField := func(val string, maxLen int) string {
		s, st := privacy.ScrubPII(val)
		totalStats.Emails += st.Emails
		totalStats.Phones += st.Phones
		totalStats.GovIDs += st.GovIDs
		totalStats.IBANs += st.IBANs
		totalStats.PersonalURLs += st.PersonalURLs
		totalStats.Addresses += st.Addresses
		totalStats.BirthDates += st.BirthDates
		totalStats.Secrets += st.Secrets
		return privacy.CleanText(s, maxLen)
	}

	// Mode "scrubbed" (opt-in): transient RawCVSubmission (persist: false) -> host local Ollama
	if strings.EqualFold(strings.TrimSpace(req.Mode), "scrubbed") && strings.TrimSpace(req.ScrubbedCVText) != "" {
		cleanCV := scrubField(req.ScrubbedCVText, 5000)
		return map[string]any{
			"$type":     "RawCVSubmission",
			"$group":    group,
			"$producer": owner.OwnerID,
			"$user":     binduUser,
			"$when":     now,
			"$where":    map[string]any{"locagram": "/"},
			"fields": map[string]any{
				"candidate_id":              owner.OwnerID, // FORCIBLY STAMPED
				"source_filename":           "scrubbed-local-cli",
				"cv_text":                   cleanCV,
				"full_name_hint":            "Anonymous Candidate",
				"email":                     "", // Never leak SMTP email in shared mode
				"city":                      scrubField(req.City, 60),
				"country":                   country,
				"remote_regions_csv":        regions,
				"allow_remote":              req.AllowRemote,
				"allow_hybrid":              req.AllowHybrid,
				"allow_onsite":              req.AllowOnsite,
				"allow_freelance":           req.AllowFreelance,
				"min_salary":                minSal,
				"currency":                  currency,
				"alert_threshold":           threshold,
				"reject_title_keywords_csv": rejectKws,
			},
		}, totalStats, nil
	}

	// Default: "privacy_strict" / Zero-CV web form -> transient CVExtractedProfile (persist: false)
	// directly materialized by deterministic CEL jobscout-profile-materializer into CandidateProfile.
	langs := scrubField(req.SpokenLanguagesCSV, 120)
	if langs == "" {
		langs = "English"
	}
	cat := scrubField(req.PrimaryCategory, 48)
	if cat == "" {
		cat = "Backend"
	}
	tier1 := scrubField(req.Tier1RolesCSV, 220)
	if tier1 == "" {
		tier1 = "Software Engineer"
	}
	tier2 := scrubField(req.Tier2RolesCSV, 220)
	coreSkills := strings.ToLower(scrubField(req.CoreSkillsCSV, 260))
	if coreSkills == "" {
		coreSkills = "software,engineering"
	}
	bonusSkills := strings.ToLower(scrubField(req.BonusSkillsCSV, 220))
	formerEmps := strings.ToLower(strings.ReplaceAll(scrubField(req.FormerEmployersCSV, 200), " ", ""))
	summary := scrubField(req.CVSummary, 380)
	if summary == "" {
		summary = fmt.Sprintf("Anonymous %s profile targeting %s. Core skills: %s.", cat, tier1, coreSkills)
	}

	return map[string]any{
		"$type":     "CVExtractedProfile",
		"$group":    group,
		"$producer": owner.OwnerID,
		"$user":     binduUser,
		"$when":     now,
		"$where":    map[string]any{"locagram": "/"},
		"fields": map[string]any{
			"candidate_id":              owner.OwnerID, // FORCIBLY STAMPED
			"full_name":                 "Anonymous Candidate",
			"email":                     "", // Zero SMTP PII in shared portal
			"city":                      scrubField(req.City, 60),
			"country":                   country,
			"remote_regions_csv":        regions,
			"allow_remote":              req.AllowRemote,
			"allow_hybrid":              req.AllowHybrid,
			"allow_onsite":              req.AllowOnsite,
			"allow_freelance":           req.AllowFreelance,
			"spoken_languages_csv":      langs,
			"primary_category":          cat,
			"tier1_roles_csv":           tier1,
			"tier2_roles_csv":           tier2,
			"core_skills_csv":           coreSkills,
			"bonus_skills_csv":          bonusSkills,
			"reject_title_keywords_csv": rejectKws,
			"former_employers_csv":      formerEmps,
			"min_salary":                minSal,
			"currency":                  currency,
			"alert_threshold":           threshold,
			"cv_summary":                summary,
		},
	}, totalStats, nil
}

// StampWipeProfileEnvelope overwrites the candidate's retention=1 CandidateProfile Digital Twin
// with an inactive, fully anonymized placeholder (Right to be Forgotten).
func StampWipeProfileEnvelope(owner *OwnerConfig, binduUser string) map[string]any {
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]any{
		"$type":     "CVExtractedProfile",
		"$group":    owner.BinduGroup(),
		"$producer": owner.OwnerID,
		"$user":     binduUser,
		"$when":     now,
		"$where":    map[string]any{"locagram": "/"},
		"fields": map[string]any{
			"candidate_id":              owner.OwnerID,
			"full_name":                 "Wiped Profile",
			"email":                     "",
			"city":                      "",
			"country":                   "None",
			"remote_regions_csv":        "none",
			"allow_remote":              false,
			"allow_hybrid":              false,
			"allow_onsite":              false,
			"allow_freelance":           false,
			"spoken_languages_csv":      "none",
			"primary_category":          "Wiped",
			"tier1_roles_csv":           "wiped",
			"tier2_roles_csv":           "",
			"core_skills_csv":           "wiped",
			"bonus_skills_csv":          "",
			"reject_title_keywords_csv": "",
			"former_employers_csv":      "",
			"min_salary":                0.0,
			"currency":                  "EUR",
			"alert_threshold":           100.0,
			"cv_summary":                "Profile wiped and anonymized by owner.",
		},
	}
}

type SweepRequestBody struct {
	SourcesCSV     string `json:"sources_csv"`
	ATSSlugsCSV    string `json:"ats_slugs_csv"`
	SearchQuery    string `json:"search_query"`
	LocationFilter string `json:"location_filter"`
	MaxPerSource   int    `json:"max_per_source"`
}

var allowedSweepSources = map[string]bool{
	"himalayas":                true,
	"remotive":                 true,
	"arbeitnow":                true,
	"hn_algolia":               true,
	"hiringcafe_mcp":           true,
	"weworkremotely_rss":       true,
	"realworkfromanywhere_rss": true,
	"greenhouse":               true,
	"ashby":                    true,
	"teamtailor_rss":           true,
}

// StampSweepEnvelope builds a rate-capped, owner-stamped JobSweepRequest envelope.
func StampSweepEnvelope(owner *OwnerConfig, binduUser string, req SweepRequestBody) (map[string]any, error) {
	var cleanSources []string
	for _, raw := range strings.Split(req.SourcesCSV, ",") {
		s := strings.ToLower(strings.TrimSpace(raw))
		if allowedSweepSources[s] {
			cleanSources = append(cleanSources, s)
		}
	}
	if len(cleanSources) == 0 {
		cleanSources = []string{"himalayas", "remotive", "arbeitnow", "hiringcafe_mcp"}
	}
	maxPer := req.MaxPerSource
	if maxPer < 1 {
		maxPer = 5
	}
	if maxPer > 15 {
		maxPer = 15
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]any{
		"$type":     "JobSweepRequest",
		"$group":    owner.BinduGroup(),
		"$producer": owner.OwnerID,
		"$user":     binduUser,
		"$when":     now,
		"$where":    map[string]any{"locagram": "/"},
		"fields": map[string]any{
			"candidate_id":    owner.OwnerID,
			"sources_csv":     strings.Join(cleanSources, ","),
			"ats_slugs_csv":   privacy.CleanText(req.ATSSlugsCSV, 200),
			"search_query":    privacy.CleanText(req.SearchQuery, 120),
			"location_filter": privacy.CleanText(req.LocationFilter, 60),
			"max_per_source":  maxPer,
		},
	}, nil
}

type TriageRequestBody struct {
	JobID   string `json:"job_id"`
	URL     string `json:"url"`
	Company string `json:"company"`
	Title   string `json:"title"`
	Action  string `json:"action"`
	Notes   string `json:"notes"`
}

var allowedTriageActions = map[string]bool{
	"shortlisted":      true,
	"applied":          true,
	"hidden":           true,
	"interview_booked": true,
	"offer_received":   true,
}

// StampTriageEnvelope builds a strictly owner-stamped JobDispositionEvent envelope.
func StampTriageEnvelope(owner *OwnerConfig, binduUser string, req TriageRequestBody) (map[string]any, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))
	if !allowedTriageActions[action] {
		return nil, fmt.Errorf("invalid triage action %q", req.Action)
	}
	jobID := strings.TrimSpace(req.JobID)
	url := strings.TrimSpace(req.URL)
	company := strings.TrimSpace(req.Company)
	title := strings.TrimSpace(req.Title)
	if jobID == "" || company == "" || title == "" {
		return nil, fmt.Errorf("job_id, company, and title are required")
	}
	if url == "" {
		url = "https://jobscout.local/job/" + privacy.SanitizeSlug(jobID)
	}
	cleanNotes, _ := privacy.ScrubPII(req.Notes)
	now := time.Now().UTC().Format(time.RFC3339)
	dispID := fmt.Sprintf("disp-%s-%s-%d", owner.OwnerID, privacy.SanitizeSlug(jobID), time.Now().Unix())
	return map[string]any{
		"$type":     "JobDispositionEvent",
		"$group":    owner.BinduGroup(),
		"$producer": owner.OwnerID,
		"$user":     binduUser,
		"$when":     now,
		"$where":    map[string]any{"locagram": "/"},
		"fields": map[string]any{
			"disposition_id": dispID,
			"candidate_id":   owner.OwnerID, // FORCIBLY STAMPED
			"job_id":         jobID,
			"url":            url,
			"company":        company,
			"company_key":    privacy.NormalizeCompanyKey(company),
			"title":          title,
			"action":         action,
			"notes":          privacy.CleanText(cleanNotes, 240),
		},
	}, nil
}
