// jobscout-push — Zero-Bindu, Privacy-First Local CV Onboarding CLI for MAS-JobScout.
//
// Runs strictly on the guest's laptop (Linux / macOS / Windows):
//   - Raw PDF/TXT/MD resumes NEVER leave the guest's machine.
//   - Deterministic PII scrubber strips emails, phones, DNI/NIE/SSN, IBANs, addresses,
//     birth dates, LinkedIn/GitHub URLs, candidate name tokens, and secrets locally.
//   - --privacy-strict (DEFAULT = true) sends ZERO free-form CV text over the network —
//     only an anonymized structured profile (target roles, technical skills, languages,
//     work-model preferences, salary floor, and synthetic 2-line technical summary).
//   - --dry-run --print-json lets any guest audit 100% of the JSON payload before sending.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dtorreci/MAS-JobScout/tools/pkg/privacy"
)

var version = "1.1.0"

type cliOptions struct {
	CVPath         string
	RedactName     string
	PrivacyStrict  bool
	Mode           string
	Country        string
	City           string
	RemoteRegions  string
	AllowRemote    bool
	AllowHybrid    bool
	AllowOnsite    bool
	AllowFreelance bool
	Languages      string
	Category       string
	Tier1Roles     string
	Tier2Roles     string
	CoreSkills     string
	BonusSkills    string
	RejectTitles   string
	FormerEmps     string
	MinSalary      float64
	Currency       string
	AlertThreshold float64
	LocalOllamaURL string
	LocalModel     string
	GatewayURL     string
	Token          string
	DryRun         bool
	PrintJSON      bool
	WipeProfile    bool
	TriggerSweep   bool
	SweepSources   string
	SweepQuery     string
	ShowVersion    bool
}

func main() {
	var opts cliOptions
	flag.StringVar(&opts.CVPath, "cv", "", "Path to local .pdf, .txt, or .md CV (parsed locally; file is NEVER uploaded)")
	flag.StringVar(&opts.RedactName, "redact-name", "", "Your full name to strip explicitly from local CV text before extraction")
	flag.BoolVar(&opts.PrivacyStrict, "privacy-strict", envBool("JOBSCOUT_PRIVACY_STRICT", true), "Zero free-text CV mode (default: true; sends ONLY structured anonymous skills & roles)")
	flag.StringVar(&opts.Mode, "mode", "", "Override mode: 'privacy_strict' (default) or 'scrubbed' (transient persist=false text for host local Ollama)")
	flag.StringVar(&opts.Country, "country", "Spain", "Residence country for work-authorization/remote region matching")
	flag.StringVar(&opts.City, "city", "", "Optional target city for hybrid/on-site roles (omit in strict mode if remote-only)")
	flag.StringVar(&opts.RemoteRegions, "remote-regions", "", "Comma-separated allowed remote regions (auto-derived from --country if omitted)")
	flag.BoolVar(&opts.AllowRemote, "allow-remote", true, "Accept 100% remote roles")
	flag.BoolVar(&opts.AllowHybrid, "allow-hybrid", false, "Accept hybrid roles in --city")
	flag.BoolVar(&opts.AllowOnsite, "allow-onsite", false, "Accept on-site roles in --city")
	flag.BoolVar(&opts.AllowFreelance, "allow-freelance", false, "Accept B2B/freelance/contractor roles")
	flag.StringVar(&opts.Languages, "languages", "", "Override spoken languages CSV (e.g., English,Spanish)")
	flag.StringVar(&opts.Category, "category", "", "Override primary category (e.g., Backend, AI, DevOps, Full-stack)")
	flag.StringVar(&opts.Tier1Roles, "roles", "", "Override top-priority target roles CSV")
	flag.StringVar(&opts.Tier2Roles, "tier2-roles", "", "Override secondary roles CSV")
	flag.StringVar(&opts.CoreSkills, "skills", "", "Override core technical skills CSV")
	flag.StringVar(&opts.BonusSkills, "bonus-skills", "", "Override bonus skills CSV")
	flag.StringVar(&opts.RejectTitles, "reject-titles", "intern,internship,sales manager,counsel,lawyer", "Title keywords to reject immediately")
	flag.StringVar(&opts.FormerEmps, "former-employers", "", "Optional former employer keys CSV to skip (omitted by default for privacy)")
	flag.Float64Var(&opts.MinSalary, "min-salary", 0, "Optional minimum annual salary floor")
	flag.StringVar(&opts.Currency, "currency", "EUR", "Preferred currency code (EUR, USD, GBP)")
	flag.Float64Var(&opts.AlertThreshold, "alert-threshold", 75.0, "Minimum match score (0-100) for high-fit highlights")
	flag.StringVar(&opts.LocalOllamaURL, "local-ollama", "", "Optional local Ollama endpoint on YOUR machine (e.g. http://localhost:11434) for richer zero-upload summarization")
	flag.StringVar(&opts.LocalModel, "local-model", "qwen2.5-coder:0.5b", "Local Ollama model when --local-ollama is set")
	flag.StringVar(&opts.GatewayURL, "gateway", strings.TrimSpace(os.Getenv("JOBSCOUT_GATEWAY_URL")), "Host jobscout-gateway HTTPS URL (or env JOBSCOUT_GATEWAY_URL)")
	flag.StringVar(&opts.Token, "token", strings.TrimSpace(os.Getenv("JOBSCOUT_TOKEN")), "Personal guest Bearer token js_<owner>_... (or env JOBSCOUT_TOKEN)")
	flag.BoolVar(&opts.DryRun, "dry-run", false, "Audit locally without sending a single byte over the network")
	flag.BoolVar(&opts.PrintJSON, "print-json", false, "Print the exact JSON payload to stdout for transparency audit")
	flag.BoolVar(&opts.WipeProfile, "wipe-profile", false, "Overwrite your remote CandidateProfile Digital Twin with an empty anonymized record")
	flag.BoolVar(&opts.TriggerSweep, "sweep", false, "Also trigger an immediate job sweep after updating your profile")
	flag.StringVar(&opts.SweepSources, "sweep-sources", "himalayas,remotive,arbeitnow,hiringcafe_mcp", "Sources CSV when --sweep is set")
	flag.StringVar(&opts.SweepQuery, "sweep-query", "", "Search query for hiringcafe_mcp when --sweep is set (defaults to primary category + engineer)")
	flag.BoolVar(&opts.ShowVersion, "version", false, "Print version and exit")
	flag.Parse()

	if opts.ShowVersion {
		fmt.Printf("jobscout-push %s\n", version)
		return
	}

	if opts.WipeProfile {
		if err := runWipe(opts); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
		return
	}

	payload, stats, engine, err := buildProfilePayload(opts)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "[jobscout-push] mode=%s source=%s redacted_pii=%d (emails=%d phones=%d ids=%d urls=%d addrs=%d dob=%d secrets=%d names=%d)\n",
		payload.Mode, engine, stats.Total(),
		stats.Emails, stats.Phones, stats.GovIDs, stats.PersonalURLs, stats.Addresses, stats.BirthDates, stats.Secrets, stats.Names)

	if opts.PrintJSON || opts.DryRun {
		pretty, _ := json.MarshalIndent(payload, "", "  ")
		fmt.Println(string(pretty))
	}
	if opts.DryRun {
		fmt.Fprintln(os.Stderr, "[jobscout-push] --dry-run active: zero bytes sent over the network.")
		return
	}

	if opts.GatewayURL == "" || opts.Token == "" {
		fmt.Fprintln(os.Stderr, "error: --gateway and --token (or JOBSCOUT_GATEWAY_URL / JOBSCOUT_TOKEN) are required unless --dry-run is set")
		os.Exit(1)
	}

	if err := postJSON(opts.GatewayURL, "/api/v1/profile", opts.Token, payload); err != nil {
		fmt.Fprintf(os.Stderr, "error pushing profile: %v\n", err)
		os.Exit(1)
	}
	fmt.Fprintf(os.Stderr, "[jobscout-push] profile uploaded safely to %s (mode=%s, zero raw PDF uploaded).\n", opts.GatewayURL, payload.Mode)

	if opts.TriggerSweep {
		q := strings.TrimSpace(opts.SweepQuery)
		if q == "" {
			q = strings.ToLower(payload.PrimaryCategory) + " engineer"
		}
		sweepReq := map[string]any{
			"sources_csv":     opts.SweepSources,
			"search_query":    q,
			"location_filter": "remote",
			"max_per_source":  5,
		}
		if err := postJSON(opts.GatewayURL, "/api/v1/sweep", opts.Token, sweepReq); err != nil {
			fmt.Fprintf(os.Stderr, "error triggering sweep: %v\n", err)
			os.Exit(1)
		}
		fmt.Fprintf(os.Stderr, "[jobscout-push] job sweep triggered (%s, query=%q).\n", opts.SweepSources, q)
	}
}

func buildProfilePayload(opts cliOptions) (privacy.ProfilePayload, privacy.ScrubStats, string, error) {
	mode := strings.ToLower(strings.TrimSpace(opts.Mode))
	if mode == "" {
		if opts.PrivacyStrict {
			mode = "privacy_strict"
		} else {
			mode = "scrubbed"
		}
	}
	if mode != "privacy_strict" && mode != "scrubbed" {
		return privacy.ProfilePayload{}, privacy.ScrubStats{}, "", fmt.Errorf("invalid --mode %q (allowed: privacy_strict, scrubbed)", mode)
	}

	base := privacy.ProfilePayload{
		Mode:                   mode,
		FullName:               "Anonymous Candidate",
		City:                   strings.TrimSpace(opts.City),
		Country:                strings.TrimSpace(opts.Country),
		RemoteRegionsCSV:       strings.TrimSpace(opts.RemoteRegions),
		AllowRemote:            opts.AllowRemote,
		AllowHybrid:            opts.AllowHybrid,
		AllowOnsite:            opts.AllowOnsite,
		AllowFreelance:         opts.AllowFreelance,
		SpokenLanguagesCSV:     strings.TrimSpace(opts.Languages),
		PrimaryCategory:        strings.TrimSpace(opts.Category),
		Tier1RolesCSV:          strings.TrimSpace(opts.Tier1Roles),
		Tier2RolesCSV:          strings.TrimSpace(opts.Tier2Roles),
		CoreSkillsCSV:          strings.TrimSpace(opts.CoreSkills),
		BonusSkillsCSV:         strings.TrimSpace(opts.BonusSkills),
		RejectTitleKeywordsCSV: strings.TrimSpace(opts.RejectTitles),
		FormerEmployersCSV:     strings.TrimSpace(opts.FormerEmps),
		MinSalary:              opts.MinSalary,
		Currency:               strings.TrimSpace(opts.Currency),
		AlertThreshold:         opts.AlertThreshold,
	}

	var (
		scrubbedText string
		stats        privacy.ScrubStats
		engine       = "manual-zero-cv"
	)

	if strings.TrimSpace(opts.CVPath) != "" {
		rawText, eng, err := privacy.ExtractCVTextLocal(opts.CVPath, 6000)
		if err != nil {
			return privacy.ProfilePayload{}, privacy.ScrubStats{}, "", err
		}
		engine = eng
		scrubbedText, stats = privacy.ScrubPII(rawText, opts.RedactName)
	} else if base.CoreSkillsCSV == "" && base.Tier1RolesCSV == "" {
		return privacy.ProfilePayload{}, privacy.ScrubStats{}, "", fmt.Errorf("provide --cv <resume.pdf|txt|md> OR --roles and --skills for zero-CV onboarding")
	}

	prof := privacy.SynthesizeStrictProfile(scrubbedText, base)

	// Optional client-side Ollama refinement (still ZERO CV text leaves the laptop)
	if strings.TrimSpace(opts.LocalOllamaURL) != "" && scrubbedText != "" {
		if refined, ok := refineWithLocalOllama(opts.LocalOllamaURL, opts.LocalModel, scrubbedText); ok {
			if refined.PrimaryCategory != "" && base.PrimaryCategory == "" {
				prof.PrimaryCategory = refined.PrimaryCategory
			}
			if refined.Tier1RolesCSV != "" && base.Tier1RolesCSV == "" {
				prof.Tier1RolesCSV = refined.Tier1RolesCSV
			}
			if refined.CoreSkillsCSV != "" && base.CoreSkillsCSV == "" {
				prof.CoreSkillsCSV = strings.ToLower(refined.CoreSkillsCSV)
			}
			if refined.CVSummary != "" {
				cleanSum, _ := privacy.ScrubPII(refined.CVSummary, opts.RedactName)
				prof.CVSummary = privacy.CleanText(cleanSum, 360)
			}
			engine += "+local-ollama"
		}
	}

	if mode == "scrubbed" && scrubbedText != "" {
		prof.Mode = "scrubbed"
		prof.ScrubbedCVText = scrubbedText
	} else {
		prof.Mode = "privacy_strict"
		prof.ScrubbedCVText = ""
	}

	return prof, stats, engine, nil
}

type ollamaSummaryResp struct {
	PrimaryCategory string `json:"primary_category"`
	Tier1RolesCSV   string `json:"tier1_roles_csv"`
	CoreSkillsCSV   string `json:"core_skills_csv"`
	CVSummary       string `json:"cv_summary"`
}

func refineWithLocalOllama(baseURL, model, scrubbedCV string) (ollamaSummaryResp, bool) {
	endpoint := strings.TrimRight(baseURL, "/") + "/v1/chat/completions"
	reqBody := map[string]any{
		"model": model,
		"messages": []map[string]string{
			{
				"role":    "system",
				"content": "Return ONLY raw JSON with 4 string keys: primary_category, tier1_roles_csv, core_skills_csv, cv_summary (anonymous 2-sentence technical summary with zero personal names, emails, or locations).",
			},
			{
				"role":    "user",
				"content": "Extract anonymous technical profile from this PII-scrubbed resume:\n" + scrubbedCV,
			},
		},
		"temperature": 0.1,
	}
	raw, _ := json.Marshal(reqBody)
	cli := &http.Client{Timeout: 45 * time.Second}
	resp, err := cli.Post(endpoint, "application/json", bytes.NewReader(raw))
	if err != nil {
		return ollamaSummaryResp{}, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ollamaSummaryResp{}, false
	}
	var completion struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&completion); err != nil || len(completion.Choices) == 0 {
		return ollamaSummaryResp{}, false
	}
	content := strings.TrimSpace(completion.Choices[0].Message.Content)
	if start := strings.Index(content, "{"); start >= 0 {
		if end := strings.LastIndex(content, "}"); end > start {
			content = content[start : end+1]
		}
	}
	var parsed ollamaSummaryResp
	if err := json.Unmarshal([]byte(content), &parsed); err != nil {
		return ollamaSummaryResp{}, false
	}
	return parsed, true
}

func runWipe(opts cliOptions) error {
	if opts.DryRun {
		fmt.Println(`{"action":"wipe_profile","dry_run":true}`)
		return nil
	}
	if opts.GatewayURL == "" || opts.Token == "" {
		return fmt.Errorf("--gateway and --token are required for --wipe-profile")
	}
	if err := postJSON(opts.GatewayURL, "/api/v1/profile/wipe", opts.Token, map[string]any{"confirm": true}); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "[jobscout-push] remote CandidateProfile wiped/anonymized at %s.\n", opts.GatewayURL)
	return nil
}

func postJSON(gatewayURL, path, token string, body any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := strings.TrimRight(gatewayURL, "/") + path
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	cli := &http.Client{Timeout: 25 * time.Second}
	resp, err := cli.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(respBody)))
	}
	return nil
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if v == "" {
		return def
	}
	return v == "1" || v == "true" || v == "yes"
}
