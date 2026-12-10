// Profile: ai-safe
// bindu-jobscout-plugin — Integrated Bindu BPR Plugin (Go) for MAS-JobScout
//
// Runs natively inside Bindu's managed BPR plugin runtime (zero standalone binaries):
//   1. OnEvent("CandidateCVFileRequest") -> extracts plain text from a local PDF/TXT/MD file
//      or transient base64 PDF (never storing binary PDFs in the ledger) and emits
//      RawCVSubmission@1.0.0 -> triggers jobscout-cv-profiler -> CandidateProfile@1.0.0.
//   2. OnEvent("JobSweepRequest") & OnTrigger("scheduled-sweep") -> performs 1-to-N fan-out
//      across keyless JSON job boards, direct corporate ATS slugs, public RSS/XML feeds,
//      and HiringCafe's official keyless MCP endpoint (https://hiringcafe.com/api/mcp),
//      emitting individual RawJobPosting@1.0.0 events straight onto Bindu's internal bus.
//   3. OnEvent("FundingSweepRequest") & OnTrigger("scheduled-funding-sweep") -> sweeps open
//      keyless venture/startup funding RSS feeds (TechCrunch Venture, EU-Startups, Crunchbase
//      News, Sifted) and emits CompanyFundingSignal@1.0.0 events to power deterministic
//      hiring-intent boosts and proactive ATS slug discovery.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"bindunet/sdk"
	"github.com/ledongthuc/pdf"
)

const defaultHiringCafeMCPURL = "https://hiringcafe.com/api/mcp"

var (
	multiSpaceRe      = regexp.MustCompile(`[ \t]{2,}`)
	multiLineRe       = regexp.MustCompile(`\n{3,}`)
	slugCleanRe       = regexp.MustCompile(`[^a-z0-9\-]+`)
	compCleanRe       = regexp.MustCompile(`[^a-z0-9]+`)
	htmlTagRe         = regexp.MustCompile(`<[^>]+>`)
	fundingAmountRe   = regexp.MustCompile(`(?i)(\$|€|£|USD\s*|EUR\s*|GBP\s*)(\d+(?:\.\d+)?)\s*(billion|million|bn|m|b|k)?\b`)
	fundingVerbRe     = regexp.MustCompile(`(?i)\b(raises|raised|secures|secured|lands|landed|closes|closed|bags|nabs|nets|collects|announces|wins|gets)\b`)
	fundingPrefixRe   = regexp.MustCompile(`(?i)^(?:exclusive:\s*|breaking:\s*)?(?:(?:[a-z]+-based|[a-z]+'s|[a-z]+’s|europe's|europe’s|africa's|africa’s|uk|us|british|dutch|french|german|spanish|swedish|polish|finnish|swiss|israeli|indian|nordic|european|global|y combinator-backed|yc-backed|nvidia-backed|ai|fintech|healthtech|climate|biotech|deeptech|cybersecurity|saas|enterprise|b2b|startup|rollup|scale-up|scaleup|company|platform|brand|olive oil brand|spend management)\s+)+`)
	descriptorSplitRe = regexp.MustCompile(`(?i)^.*?\b(?:platform|startup|scale-up|scaleup|maker|provider|specialist|developer|company|brand|firm)\s+`)
	vcFundNoiseRe     = regexp.MustCompile(`(?i)\b(new fund|across [a-z0-9]+ new funds|closes [^\s]+ fund|raises [^\s]+ (?:for [a-z-]+ startups|to fund\b|to back\b)|gift ideas|biggest funding rounds|predicts:|hits all-time high|scraps|delays ipo|tax playbook|investment thesis)\b`)
)

type JobScoutPlugin struct {
	httpClient       *http.Client
	hiringCafeMCPURL string
}

func NewJobScoutPlugin() *JobScoutPlugin {
	mcpURL := strings.TrimSpace(os.Getenv("JOBSCOUT_HIRINGCAFE_MCP_URL"))
	if mcpURL == "" {
		mcpURL = defaultHiringCafeMCPURL
	}
	return &JobScoutPlugin{
		httpClient:       &http.Client{Timeout: 15 * time.Second},
		hiringCafeMCPURL: mcpURL,
	}
}

func (p *JobScoutPlugin) Handshake() sdk.HandshakeInfo {
	return sdk.HandshakeInfo{
		Inputs:  []string{"CandidateCVFileRequest", "JobSweepRequest", "FundingSweepRequest"},
		Outputs: []string{"RawCVSubmission", "RawJobPosting", "CompanyFundingSignal"},
		Capabilities: []string{
			"timer:cron",
			"error:event",
		},
		Language: "go",
	}
}

func (p *JobScoutPlugin) OnTrigger(ctx *sdk.Context, trigger sdk.Trigger) ([]sdk.Message, error) {
	if trigger.ID == "scheduled-funding-sweep" {
		feeds := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_FUNDING_FEEDS"))
		if feeds == "" {
			feeds = "techcrunch_venture_rss,eu_startups_rss,crunchbase_news_rss,sifted_rss"
		}
		return p.runFundingSweep(ctx.Context(), feeds, 10)
	}
	cid := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_CANDIDATE_ID"))
	if cid == "" {
		return nil, nil
	}
	sources := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_SOURCES"))
	if sources == "" {
		sources = "himalayas,remotive,arbeitnow,weworkremotely_rss,hiringcafe_mcp"
	}
	slugs := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_ATS_SLUGS"))
	searchQuery := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_SEARCH_QUERY"))
	locFilter := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_LOCATION_FILTER"))
	return p.runSweep(ctx.Context(), cid, sources, slugs, searchQuery, locFilter, 5)
}

func (p *JobScoutPlugin) OnEvent(ctx *sdk.Context, event sdk.Event) ([]sdk.Message, error) {
	switch event.MessageType {
	case "CandidateCVFileRequest":
		return p.handleCVFileRequest(ctx, event.Payload)
	case "JobSweepRequest":
		return p.handleJobSweepRequest(ctx, event.Payload)
	case "FundingSweepRequest":
		return p.handleFundingSweepRequest(ctx, event.Payload)
	default:
		return nil, nil
	}
}

// =========================================================================
// 1. INTEGRATED PDF / TEXT CV EXTRACTOR (CandidateCVFileRequest -> RawCVSubmission)
// =========================================================================

func (p *JobScoutPlugin) handleCVFileRequest(ctx *sdk.Context, pl map[string]any) ([]sdk.Message, error) {
	cid := sanitizeSlug(strField(pl, "candidate_id"))
	if cid == "" {
		return nil, fmt.Errorf("candidate_id is required")
	}
	country := strings.TrimSpace(strField(pl, "country"))
	if country == "" {
		country = "Spain"
	}
	filePath := strings.TrimSpace(strField(pl, "cv_file_path"))
	pdfB64 := strings.TrimSpace(strField(pl, "cv_pdf_base64"))
	srcName := strings.TrimSpace(strField(pl, "source_filename"))

	var (
		cvText string
		engine string
		err    error
	)

	switch {
	case pdfB64 != "":
		rawBytes, decErr := base64.StdEncoding.DecodeString(pdfB64)
		if decErr != nil {
			return nil, fmt.Errorf("invalid cv_pdf_base64: %w", decErr)
		}
		tmpFile, tmpErr := os.CreateTemp("", "bindu-cv-*.pdf")
		if tmpErr != nil {
			return nil, fmt.Errorf("temp file create failed: %w", tmpErr)
		}
		tmpPath := tmpFile.Name()
		defer os.Remove(tmpPath)
		if _, wErr := tmpFile.Write(rawBytes); wErr != nil {
			tmpFile.Close()
			return nil, fmt.Errorf("temp file write failed: %w", wErr)
		}
		tmpFile.Close()
		cvText, engine, err = extractCVText(tmpPath, 6000)
		if srcName == "" {
			srcName = cid + ".pdf"
		}
	case filePath != "":
		cvText, engine, err = extractCVText(filePath, 6000)
		if srcName == "" {
			srcName = filepath.Base(filePath)
		}
	default:
		return nil, fmt.Errorf("either cv_file_path or cv_pdf_base64 must be provided")
	}

	if err != nil {
		_ = ctx.ReportError(sdk.ErrorReport{
			Severity: "error",
			Code:     "CV_EXTRACT_FAILED",
			Message:  err.Error(),
			Details:  map[string]any{"candidate_id": cid, "source_filename": srcName},
		})
		return nil, err
	}

	regions := strings.TrimSpace(strField(pl, "remote_regions_csv"))
	if regions == "" {
		regions = defaultRemoteRegions(country)
	}
	rejectKws := strings.TrimSpace(strField(pl, "reject_title_keywords_csv"))
	if rejectKws == "" {
		rejectKws = "intern,internship,sales manager,counsel,lawyer"
	}
	currency := strings.TrimSpace(strField(pl, "currency"))
	if currency == "" {
		currency = "EUR"
	}
	alertThreshold := floatField(pl, "alert_threshold", 75.0)

	ctx.Logger().Printf("[bindu-jobscout-plugin] extracted %d chars from %s via %s (candidate_id=%s)",
		len([]rune(cvText)), srcName, engine, cid)

	out := map[string]any{
		"candidate_id":              cid,
		"source_filename":           srcName,
		"cv_text":                   cvText,
		"full_name_hint":            strings.TrimSpace(strField(pl, "full_name_hint")),
		"email":                     strings.TrimSpace(strField(pl, "email")),
		"city":                      strings.TrimSpace(strField(pl, "city")),
		"country":                   country,
		"remote_regions_csv":        regions,
		"allow_remote":              boolField(pl, "allow_remote", true),
		"allow_hybrid":              boolField(pl, "allow_hybrid", false),
		"allow_onsite":              boolField(pl, "allow_onsite", false),
		"allow_freelance":           boolField(pl, "allow_freelance", false),
		"min_salary":                floatField(pl, "min_salary", 0.0),
		"currency":                  currency,
		"alert_threshold":           alertThreshold,
		"reject_title_keywords_csv": rejectKws,
	}

	return []sdk.Message{{
		Type:    "RawCVSubmission",
		Payload: out,
	}}, nil
}

func extractPDFPureGo(path string) (string, error) {
	f, r, err := pdf.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	plainReader, err := r.GetPlainText()
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if _, err := io.Copy(&buf, plainReader); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func extractPDFWithPdftotext(path string) (string, error) {
	bin, err := exec.LookPath("pdftotext")
	if err != nil {
		return "", fmt.Errorf("pdftotext not in PATH")
	}
	out, err := exec.Command(bin, "-layout", "-nopgbrk", path, "-").Output()
	if err != nil {
		return "", err
	}
	return string(out), nil
}

func extractCVText(path string, maxChars int) (string, string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		txt, err := extractPDFPureGo(path)
		cleaned := cleanText(txt, maxChars)
		if err == nil && len([]rune(cleaned)) >= 40 {
			return cleaned, "pure-go-pdf", nil
		}
		fbTxt, fbErr := extractPDFWithPdftotext(path)
		if fbErr == nil {
			fbClean := cleanText(fbTxt, maxChars)
			if len([]rune(fbClean)) > 0 {
				return fbClean, "pdftotext-fallback", nil
			}
		}
		if err != nil {
			return "", "", fmt.Errorf("PDF extract failed (%w; fallback: %v)", err, fbErr)
		}
		if cleaned == "" {
			return "", "", fmt.Errorf("PDF has no extractable text (possibly scanned image)")
		}
		return cleaned, "pure-go-pdf", nil
	case ".txt", ".md", ".markdown":
		b, err := os.ReadFile(path)
		if err != nil {
			return "", "", err
		}
		cleaned := cleanText(string(b), maxChars)
		if cleaned == "" {
			return "", "", fmt.Errorf("CV text file is empty")
		}
		return cleaned, "plain-text", nil
	default:
		return "", "", fmt.Errorf("unsupported CV extension %q (supported: .pdf, .txt, .md)", ext)
	}
}

// =========================================================================
// 2. INTEGRATED 1-TO-N MULTI-SOURCE FAN-OUT SWEEPER (JSON + ATS + RSS/XML)
// =========================================================================

func (p *JobScoutPlugin) handleJobSweepRequest(ctx *sdk.Context, pl map[string]any) ([]sdk.Message, error) {
	cid := sanitizeSlug(strField(pl, "candidate_id"))
	if cid == "" {
		return nil, fmt.Errorf("candidate_id is required")
	}
	sources := strings.TrimSpace(strField(pl, "sources_csv"))
	if sources == "" {
		sources = "himalayas,remotive"
	}
	slugs := strings.TrimSpace(strField(pl, "ats_slugs_csv"))
	searchQuery := strings.TrimSpace(strField(pl, "search_query"))
	locFilter := strings.TrimSpace(strField(pl, "location_filter"))
	maxPer := int(floatField(pl, "max_per_source", 5))
	if maxPer < 1 {
		maxPer = 5
	}
	if maxPer > 50 {
		maxPer = 50
	}
	return p.runSweep(ctx.Context(), cid, sources, slugs, searchQuery, locFilter, maxPer)
}

func (p *JobScoutPlugin) runSweep(ctx context.Context, cid, sourcesCSV, slugsCSV, searchQuery, locFilter string, maxPer int) ([]sdk.Message, error) {
	sources := splitCSV(sourcesCSV)
	slugs := splitCSV(slugsCSV)
	var out []sdk.Message

	for _, src := range sources {
		var items []map[string]any
		switch strings.ToLower(src) {
		case "himalayas":
			items = p.fetchHimalayas(ctx, cid, searchQuery, maxPer)
		case "remotive":
			items = p.fetchRemotive(ctx, cid, searchQuery, maxPer)
		case "arbeitnow":
			items = p.fetchArbeitnow(ctx, cid, searchQuery, maxPer)
		case "hn_algolia":
			items = p.fetchHNAlgolia(ctx, cid, maxPer)
		case "hiringcafe_mcp":
			items = p.fetchHiringCafeMCP(ctx, cid, searchQuery, locFilter, maxPer)
		case "weworkremotely_rss":
			items = p.fetchRSS(ctx, cid, "WeWorkRemotely", "https://weworkremotely.com/categories/remote-programming-jobs.rss", maxPer)
		case "realworkfromanywhere_rss":
			items = p.fetchRSS(ctx, cid, "RealWorkFromAnywhere", "https://www.realworkfromanywhere.com/rss.xml", maxPer)
		case "greenhouse":
			for _, slug := range slugs {
				items = append(items, p.fetchGreenhouse(ctx, cid, slug, maxPer)...)
			}
		case "ashby":
			for _, slug := range slugs {
				items = append(items, p.fetchAshby(ctx, cid, slug, maxPer)...)
			}
		case "teamtailor_rss":
			for _, slug := range slugs {
				host := slug
				if !strings.Contains(host, ".") {
					host = slug + ".teamtailor.com"
				}
				items = append(items, p.fetchRSS(ctx, cid, "Teamtailor:"+slug, "https://"+host+"/jobs.rss", maxPer)...)
			}
		}
		for _, item := range items {
			out = append(out, sdk.Message{Type: "RawJobPosting", Payload: item})
		}
	}
	return out, nil
}

func (p *JobScoutPlugin) getJSON(ctx context.Context, url string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "MAS-JobScout-Bindu-BPR/1.0")
	req.Header.Set("Accept", "application/json")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func matchesSearchQuery(query, title, desc string) bool {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return true
	}
	stop := map[string]bool{
		"and": true, "or": true, "the": true, "for": true, "of": true, "in": true, "at": true, "to": true,
		"de": true, "la": true, "el": true, "en": true, "y": true, "senior": true, "sr": true, "lead": true, "head": true,
	}
	hay := strings.ToLower(title + " " + desc)
	tokens := strings.FieldsFunc(q, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '+' || r == '#')
	})
	var meaningful []string
	for _, tok := range tokens {
		if len(tok) >= 2 && !stop[tok] {
			meaningful = append(meaningful, tok)
		}
	}
	if len(meaningful) == 0 {
		return true
	}
	for _, tok := range meaningful {
		if strings.Contains(hay, tok) {
			return true
		}
	}
	return false
}

func (p *JobScoutPlugin) fetchHimalayas(ctx context.Context, cid, searchQuery string, limit int) []map[string]any {
	var body struct {
		Jobs []struct {
			GUID                 string   `json:"guid"`
			Title                string   `json:"title"`
			CompanyName          string   `json:"companyName"`
			Excerpt              string   `json:"excerpt"`
			ApplicationLink      string   `json:"applicationLink"`
			EmploymentType       string   `json:"employmentType"`
			LocationRestrictions []string `json:"locationRestrictions"`
			MinSalary            *float64 `json:"minSalary"`
			MaxSalary            *float64 `json:"maxSalary"`
			Currency             string   `json:"currency"`
		} `json:"jobs"`
	}
	fetchLimit := limit
	if strings.TrimSpace(searchQuery) != "" {
		fetchLimit = limit * 4
		if fetchLimit > 60 {
			fetchLimit = 60
		}
	}
	u := fmt.Sprintf("https://himalayas.app/jobs/api?limit=%d", fetchLimit)
	if err := p.getJSON(ctx, u, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for _, j := range body.Jobs {
		if len(out) >= limit {
			break
		}
		desc := cleanHTML(j.Excerpt, 1400)
		if !matchesSearchQuery(searchQuery, j.Title, desc) {
			continue
		}
		loc := "Worldwide (100% remote)"
		if len(j.LocationRestrictions) > 0 {
			loc = strings.Join(j.LocationRestrictions, ", ") + " (100% remote)"
		}
		sal := "Not listed"
		if j.MaxSalary != nil && *j.MaxSalary > 0 {
			if j.MinSalary != nil && *j.MinSalary > 0 {
				sal = fmt.Sprintf("%s %.0f-%.0f", j.Currency, *j.MinSalary, *j.MaxSalary)
			} else {
				sal = fmt.Sprintf("%s %.0f", j.Currency, *j.MaxSalary)
			}
		}
		link := j.ApplicationLink
		if link == "" {
			link = j.GUID
		}
		out = append(out, makeRawJob(cid, "himalayas-"+sanitizeSlug(j.GUID), "Himalayas", j.CompanyName, j.Title, loc, "GLOBAL", "remote", link, time.Now().UTC().Format("2006-01-02"), sal, j.EmploymentType, desc, 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchRemotive(ctx context.Context, cid, searchQuery string, limit int) []map[string]any {
	var body struct {
		Jobs []struct {
			ID                        int64  `json:"id"`
			URL                       string `json:"url"`
			Title                     string `json:"title"`
			CompanyName               string `json:"company_name"`
			Category                  string `json:"category"`
			PublicationDate           string `json:"publication_date"`
			CandidateRequiredLocation string `json:"candidate_required_location"`
			Salary                    string `json:"salary"`
			Description               string `json:"description"`
		} `json:"jobs"`
	}
	q := strings.TrimSpace(searchQuery)
	u := fmt.Sprintf("https://remotive.com/api/remote-jobs?category=software-dev&limit=%d", limit)
	if q != "" {
		u = fmt.Sprintf("https://remotive.com/api/remote-jobs?search=%s&limit=%d", url.QueryEscape(q), limit)
	}
	if err := p.getJSON(ctx, u, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for _, j := range body.Jobs {
		if len(out) >= limit {
			break
		}
		desc := cleanHTML(j.Description, 1400)
		if !matchesSearchQuery(q, j.Title, desc) {
			continue
		}
		loc := strings.TrimSpace(j.CandidateRequiredLocation)
		if loc == "" {
			loc = "Worldwide"
		}
		sal := strings.TrimSpace(j.Salary)
		if sal == "" {
			sal = "Not listed"
		}
		out = append(out, makeRawJob(cid, fmt.Sprintf("remotive-%d", j.ID), "Remotive", j.CompanyName, j.Title, loc+" (100% remote)", "GLOBAL", "remote", j.URL, j.PublicationDate, sal, j.Category, desc, 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchArbeitnow(ctx context.Context, cid, searchQuery string, limit int) []map[string]any {
	var body struct {
		Data []struct {
			Slug        string `json:"slug"`
			CompanyName string `json:"company_name"`
			Title       string `json:"title"`
			Description string `json:"description"`
			Remote      bool   `json:"remote"`
			URL         string `json:"url"`
			Location    string `json:"location"`
		} `json:"data"`
	}
	if err := p.getJSON(ctx, "https://www.arbeitnow.com/api/job-board-api", &body); err != nil {
		return nil
	}
	var out []map[string]any
	for _, j := range body.Data {
		if len(out) >= limit {
			break
		}
		desc := cleanHTML(j.Description, 1400)
		if !matchesSearchQuery(searchQuery, j.Title, desc) {
			continue
		}
		loc := j.Location
		wm := "unknown"
		if j.Remote {
			loc += " (100% remote)"
			wm = "remote"
		}
		out = append(out, makeRawJob(cid, "arbeitnow-"+j.Slug, "Arbeitnow", j.CompanyName, j.Title, loc, "EU", wm, j.URL, time.Now().UTC().Format("2006-01-02"), "Not listed", "europe,ats", desc, 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchHNAlgolia(ctx context.Context, cid string, limit int) []map[string]any {
	var body struct {
		Hits []struct {
			ObjectID  string `json:"objectID"`
			Title     string `json:"title"`
			URL       string `json:"url"`
			CreatedAt string `json:"created_at"`
		} `json:"hits"`
	}
	url := fmt.Sprintf("https://hn.algolia.com/api/v1/search_by_date?tags=job&hitsPerPage=%d", limit)
	if err := p.getJSON(ctx, url, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for i, h := range body.Hits {
		if i >= limit {
			break
		}
		parts := strings.Fields(h.Title)
		comp := "YC Startup"
		if len(parts) > 0 {
			comp = parts[0]
		}
		link := h.URL
		if link == "" {
			link = "https://news.ycombinator.com/item?id=" + h.ObjectID
		}
		out = append(out, makeRawJob(cid, "hn-"+h.ObjectID, "Hacker News Jobs", comp, h.Title, "Worldwide / Startup", "GLOBAL", "unknown", link, h.CreatedAt, "Not listed", "startup,yc,hn", h.Title, 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchGreenhouse(ctx context.Context, cid, slug string, limit int) []map[string]any {
	var body struct {
		Jobs []struct {
			ID          int64  `json:"id"`
			Title       string `json:"title"`
			CompanyName string `json:"company_name"`
			AbsoluteURL string `json:"absolute_url"`
			UpdatedAt   string `json:"updated_at"`
			Content     string `json:"content"`
			Location    struct {
				Name string `json:"name"`
			} `json:"location"`
		} `json:"jobs"`
	}
	url := fmt.Sprintf("https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true", slug)
	if err := p.getJSON(ctx, url, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for i, j := range body.Jobs {
		if i >= limit {
			break
		}
		comp := j.CompanyName
		if comp == "" {
			comp = slug
		}
		out = append(out, makeRawJob(cid, fmt.Sprintf("gh-%s-%d", slug, j.ID), "Greenhouse", comp, j.Title, j.Location.Name, "GLOBAL", "unknown", j.AbsoluteURL, j.UpdatedAt, "Not listed", "ats,greenhouse", cleanHTML(j.Content, 1400), 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchAshby(ctx context.Context, cid, slug string, limit int) []map[string]any {
	var body struct {
		Jobs []struct {
			ID               string `json:"id"`
			Title            string `json:"title"`
			Location         string `json:"location"`
			IsRemote         bool   `json:"isRemote"`
			JobURL           string `json:"jobUrl"`
			PublishedAt      string `json:"publishedAt"`
			DescriptionPlain string `json:"descriptionPlain"`
		} `json:"jobs"`
	}
	url := fmt.Sprintf("https://api.ashbyhq.com/posting-api/job-board/%s", slug)
	if err := p.getJSON(ctx, url, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for i, j := range body.Jobs {
		if i >= limit {
			break
		}
		loc := j.Location
		wm := "unknown"
		if j.IsRemote {
			loc += " (100% remote)"
			wm = "remote"
		}
		out = append(out, makeRawJob(cid, fmt.Sprintf("ashby-%s-%s", slug, j.ID), "Ashby", slug, j.Title, loc, "GLOBAL", wm, j.JobURL, j.PublishedAt, "Not listed", "ats,ashby", cleanText(j.DescriptionPlain, 1400), 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchRSS(ctx context.Context, cid, sourceName, feedURL string, limit int) []map[string]any {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "MAS-JobScout-Bindu-BPR/1.0")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var rss struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			GUID        string `xml:"guid"`
			PubDate     string `xml:"pubDate"`
			Region      string `xml:"region"`
			Description string `xml:"description"`
		} `xml:"channel>item"`
	}
	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		return nil
	}
	var out []map[string]any
	for i, it := range rss.Items {
		if i >= limit {
			break
		}
		comp := sourceName
		title := strings.TrimSpace(it.Title)
		if idx := strings.Index(title, ": "); idx > 0 {
			comp = strings.TrimSpace(title[:idx])
			title = strings.TrimSpace(title[idx+2:])
		}
		loc := strings.TrimSpace(it.Region)
		if loc == "" {
			loc = "Worldwide"
		}
		link := strings.TrimSpace(it.Link)
		if link == "" {
			link = strings.TrimSpace(it.GUID)
		}
		out = append(out, makeRawJob(cid, fmt.Sprintf("rss-%s-%d", sanitizeSlug(sourceName), i), sourceName, comp, title, loc+" (100% remote)", "GLOBAL", "remote", link, it.PubDate, "Not listed", "rss,remote", cleanHTML(it.Description, 1400), 0, 0))
	}
	return out
}

// fetchHiringCafeMCP queries HiringCafe's official keyless Streamable HTTP MCP server
// (https://hiringcafe.com/api/mcp) using standard JSON-RPC 2.0 `tools/call` on `search_jobs`.
func (p *JobScoutPlugin) fetchHiringCafeMCP(ctx context.Context, cid, searchQuery, locFilter string, limit int) []map[string]any {
	if strings.TrimSpace(searchQuery) == "" {
		searchQuery = "software engineer"
	}
	args := map[string]any{
		"search": searchQuery,
		"limit":  limit,
	}
	lf := strings.TrimSpace(locFilter)
	if lf == "" || strings.EqualFold(lf, "remote") {
		args["workplace_types"] = []string{"Remote"}
	} else {
		args["location"] = lf
	}

	rpcBody := map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params": map[string]any{
			"name":      "search_jobs",
			"arguments": args,
		},
	}
	rawReq, err := json.Marshal(rpcBody)
	if err != nil {
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.hiringCafeMCPURL, bytes.NewReader(rawReq))
	if err != nil {
		return nil
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("User-Agent", "MAS-JobScout-Bindu-BPR/1.1")

	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil
	}
	return parseHiringCafeMCPResponse(cid, bodyBytes, limit)
}

type hiringCafeDetail struct {
	Location       string
	Workplace      string
	Compensation   string
	EmploymentType string
	Seniority      string
	Posted         string
	Description    string
}

func parseHiringCafeMCPResponse(cid string, body []byte, limit int) []map[string]any {
	var rpc struct {
		Result struct {
			Content []struct {
				Type string `json:"type"`
				Text string `json:"text"`
			} `json:"content"`
			Meta struct {
				JobCards struct {
					Jobs []struct {
						ID      string   `json:"id"`
						Title   string   `json:"title"`
						Company string   `json:"company"`
						Meta    []string `json:"meta"`
						URL     string   `json:"url"`
					} `json:"jobs"`
				} `json:"hiringcafe.com/job-cards"`
			} `json:"_meta"`
		} `json:"result"`
	}
	if err := json.Unmarshal(body, &rpc); err != nil {
		return nil
	}

	detailsByID := map[string]hiringCafeDetail{}
	for _, c := range rpc.Result.Content {
		if c.Type == "text" && strings.TrimSpace(c.Text) != "" {
			for k, v := range parseHiringCafeMarkdown(c.Text) {
				detailsByID[k] = v
			}
		}
	}

	var out []map[string]any
	for i, j := range rpc.Result.Meta.JobCards.Jobs {
		if limit > 0 && i >= limit {
			break
		}
		det := detailsByID[j.ID]
		loc := strings.TrimSpace(det.Location)
		wm := normalizeWorkModel(det.Workplace)
		sal := strings.TrimSpace(det.Compensation)
		if loc == "" && len(j.Meta) > 0 {
			loc = strings.TrimSpace(j.Meta[0])
		}
		if wm == "unknown" && len(j.Meta) > 0 {
			wm = normalizeWorkModel(j.Meta[0])
		}
		if sal == "" && len(j.Meta) > 1 && !strings.EqualFold(strings.TrimSpace(j.Meta[1]), "Pay not listed") {
			sal = strings.TrimSpace(j.Meta[1])
		}
		if sal == "" {
			sal = "Not listed"
		}
		if wm == "remote" && !strings.Contains(strings.ToLower(loc), "remote") {
			if loc == "" {
				loc = "Worldwide (100% remote)"
			} else {
				loc = loc + " (100% remote)"
			}
		}
		posted := strings.TrimSpace(det.Posted)
		if posted == "" {
			posted = time.Now().UTC().Format("2006-01-02")
		}
		tags := []string{"ats", "hiringcafe"}
		if det.EmploymentType != "" {
			tags = append(tags, strings.ToLower(det.EmploymentType))
		}
		if det.Seniority != "" {
			tags = append(tags, strings.ToLower(det.Seniority))
		}
		desc := strings.TrimSpace(det.Description)
		if desc == "" && len(j.Meta) > 0 {
			desc = strings.Join(j.Meta, " | ")
		}
		out = append(out, makeRawJob(
			cid,
			"hiringcafe-"+sanitizeSlug(j.ID),
			"HiringCafe MCP",
			j.Company,
			j.Title,
			loc,
			"GLOBAL",
			wm,
			j.URL,
			posted,
			sal,
			strings.Join(tags, ","),
			cleanText(desc, 1400),
			0,
			0,
		))
	}
	return out
}

func parseHiringCafeMarkdown(md string) map[string]hiringCafeDetail {
	res := map[string]hiringCafeDetail{}
	sections := strings.Split(md, "\n---")
	for _, sec := range sections {
		lines := strings.Split(sec, "\n")
		var (
			jobID   string
			det     hiringCafeDetail
			descBuf []string
			seenID  bool
		)
		for _, rawLn := range lines {
			ln := strings.TrimSpace(rawLn)
			switch {
			case strings.HasPrefix(ln, "- **Location:**"):
				det.Location = strings.TrimSpace(strings.TrimPrefix(ln, "- **Location:**"))
			case strings.HasPrefix(ln, "- **Workplace:**"):
				det.Workplace = strings.TrimSpace(strings.TrimPrefix(ln, "- **Workplace:**"))
			case strings.HasPrefix(ln, "- **Compensation:**"):
				det.Compensation = strings.TrimSpace(strings.TrimPrefix(ln, "- **Compensation:**"))
			case strings.HasPrefix(ln, "- **Employment type:**"):
				det.EmploymentType = strings.TrimSpace(strings.TrimPrefix(ln, "- **Employment type:**"))
			case strings.HasPrefix(ln, "- **Seniority:**"):
				det.Seniority = strings.TrimSpace(strings.TrimPrefix(ln, "- **Seniority:**"))
			case strings.HasPrefix(ln, "- **Posted:**"):
				det.Posted = strings.TrimSpace(strings.TrimPrefix(ln, "- **Posted:**"))
			case strings.HasPrefix(ln, "- **Job ID:**"):
				jobID = strings.TrimSpace(strings.TrimPrefix(ln, "- **Job ID:**"))
				seenID = true
			default:
				if seenID && ln != "" && !strings.HasPrefix(ln, "### ") && !strings.HasPrefix(ln, "## ") && !strings.HasPrefix(ln, "**") {
					descBuf = append(descBuf, ln)
				}
			}
		}
		if jobID != "" {
			det.Description = strings.Join(descBuf, " ")
			res[jobID] = det
		}
	}
	return res
}

func normalizeWorkModel(raw string) string {
	low := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.Contains(low, "remote"):
		return "remote"
	case strings.Contains(low, "hybrid"):
		return "hybrid"
	case strings.Contains(low, "onsite") || strings.Contains(low, "on-site"):
		return "onsite"
	default:
		return "unknown"
	}
}

// =========================================================================
// 3. OPEN KEYLESS FUNDING SIGNALS SWEEPER (FundingSweepRequest -> CompanyFundingSignal)
// =========================================================================

func (p *JobScoutPlugin) handleFundingSweepRequest(ctx *sdk.Context, pl map[string]any) ([]sdk.Message, error) {
	feeds := strings.TrimSpace(strField(pl, "feeds_csv"))
	if feeds == "" {
		feeds = "techcrunch_venture_rss,eu_startups_rss,crunchbase_news_rss,sifted_rss"
	}
	maxPer := int(floatField(pl, "max_per_feed", 10))
	if maxPer < 1 {
		maxPer = 10
	}
	if maxPer > 50 {
		maxPer = 50
	}
	return p.runFundingSweep(ctx.Context(), feeds, maxPer)
}

func (p *JobScoutPlugin) runFundingSweep(ctx context.Context, feedsCSV string, maxPer int) ([]sdk.Message, error) {
	feedURLs := map[string]struct {
		Name string
		URL  string
	}{
		"techcrunch_venture_rss": {Name: "TechCrunch Venture", URL: "https://techcrunch.com/category/venture/feed/"},
		"eu_startups_rss":        {Name: "EU-Startups", URL: "https://www.eu-startups.com/feed/"},
		"crunchbase_news_rss":    {Name: "Crunchbase News", URL: "https://news.crunchbase.com/feed/"},
		"sifted_rss":             {Name: "Sifted", URL: "https://sifted.eu/feed"},
	}

	var out []sdk.Message
	seen := map[string]bool{}
	for _, feedKey := range splitCSV(feedsCSV) {
		meta, ok := feedURLs[strings.ToLower(feedKey)]
		if !ok {
			continue
		}
		signals := p.fetchFundingRSS(ctx, meta.Name, meta.URL, maxPer)
		for _, sig := range signals {
			ck := strField(sig, "company_key")
			if ck == "" || seen[ck] {
				continue
			}
			seen[ck] = true
			out = append(out, sdk.Message{Type: "CompanyFundingSignal", Payload: sig})
		}
	}
	return out, nil
}

func (p *JobScoutPlugin) fetchFundingRSS(ctx context.Context, sourceName, feedURL string, limit int) []map[string]any {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil
	}
	req.Header.Set("User-Agent", "MAS-JobScout-Bindu-BPR/1.1")
	resp, err := p.httpClient.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil
	}
	var rss struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			GUID        string `xml:"guid"`
			PubDate     string `xml:"pubDate"`
			Description string `xml:"description"`
		} `xml:"channel>item"`
	}
	if err := xml.NewDecoder(resp.Body).Decode(&rss); err != nil {
		return nil
	}
	var out []map[string]any
	for _, it := range rss.Items {
		if len(out) >= limit {
			break
		}
		link := strings.TrimSpace(it.Link)
		if link == "" {
			link = strings.TrimSpace(it.GUID)
		}
		if sig, ok := parseFundingArticle(sourceName, it.Title, link, it.PubDate, it.Description); ok {
			out = append(out, sig)
		}
	}
	return out
}

func parseFundingArticle(sourceName, rawTitle, link, pubDate, rawDesc string) (map[string]any, bool) {
	title := strings.TrimSpace(html.UnescapeString(rawTitle))
	desc := cleanHTML(html.UnescapeString(rawDesc), 500)
	if title == "" || vcFundNoiseRe.MatchString(title) {
		return nil, false
	}

	verbLoc := fundingVerbRe.FindStringIndex(title)
	if verbLoc == nil {
		return nil, false
	}

	comb := title + " " + desc
	amtText, amtUSD := extractFundingAmount(comb)
	roundType := extractFundingRound(comb)
	if amtText == "Undisclosed" && roundType == "Unknown" {
		return nil, false
	}

	subject := strings.TrimSpace(title[:verbLoc[0]])
	company := extractFundedCompanyName(subject)
	if company == "" || len([]rune(company)) < 2 || len([]rune(company)) > 64 {
		return nil, false
	}
	companyKey := normalizeCompanyKey(company)
	if companyKey == "" || companyKey == "unknown" {
		return nil, false
	}

	announced := strings.TrimSpace(pubDate)
	if announced == "" {
		announced = time.Now().UTC().Format("2006-01-02")
	}
	sigID := fmt.Sprintf("fund-%s-%s", sanitizeSlug(sourceName), sanitizeSlug(company))

	return map[string]any{
		"signal_id":      sigID,
		"company":        company,
		"company_key":    companyKey,
		"round_type":     roundType,
		"amount_text":    amtText,
		"amount_usd_est": amtUSD,
		"announced_at":   announced,
		"source":         sourceName,
		"article_title":  title,
		"article_url":    strings.TrimSpace(link),
		"ats_hint_slug":  sanitizeSlug(company),
	}, true
}

func extractFundedCompanyName(subject string) string {
	s := strings.TrimSpace(subject)
	if idx := strings.LastIndex(s, ":"); idx >= 0 && idx < len(s)-2 {
		s = strings.TrimSpace(s[idx+1:])
	}
	s = strings.TrimSpace(fundingPrefixRe.ReplaceAllString(s, ""))
	if stripped := strings.TrimSpace(descriptorSplitRe.ReplaceAllString(s, "")); stripped != "" {
		s = stripped
	}
	s = strings.Trim(s, `"'“”‘’,.;- `)
	words := strings.Fields(s)
	if len(words) > 4 {
		words = words[len(words)-3:]
	}
	return strings.TrimSpace(strings.Join(words, " "))
}

func extractFundingAmount(text string) (string, float64) {
	m := fundingAmountRe.FindStringSubmatch(text)
	if len(m) < 4 {
		return "Undisclosed", 0
	}
	cur := strings.TrimSpace(strings.ToUpper(m[1]))
	val, err := strconv.ParseFloat(m[2], 64)
	if err != nil || val <= 0 {
		return "Undisclosed", 0
	}
	unit := strings.ToLower(strings.TrimSpace(m[3]))
	mult := 1.0
	unitLabel := ""
	switch unit {
	case "b", "bn", "billion":
		mult = 1e9
		unitLabel = "B"
	case "m", "million":
		mult = 1e6
		unitLabel = "M"
	case "k":
		mult = 1e3
		unitLabel = "K"
	default:
		if val < 1000 {
			return "Undisclosed", 0
		}
	}
	fx := 1.0
	curSym := "$"
	switch cur {
	case "€", "EUR":
		fx = 1.08
		curSym = "EUR "
	case "£", "GBP":
		fx = 1.27
		curSym = "GBP "
	default:
		curSym = "$"
	}
	return fmt.Sprintf("%s%s%s", curSym, m[2], unitLabel), float64(int64(val * mult * fx))
}

func extractFundingRound(text string) string {
	low := strings.ToLower(text)
	switch {
	case strings.Contains(low, "pre-seed") || strings.Contains(low, "preseed"):
		return "Pre-Seed"
	case strings.Contains(low, "series a"):
		return "Series A"
	case strings.Contains(low, "series b"):
		return "Series B"
	case strings.Contains(low, "series c") || strings.Contains(low, "series d") || strings.Contains(low, "series e") || strings.Contains(low, "late-stage"):
		return "Series C+"
	case strings.Contains(low, "seed"):
		return "Seed"
	case strings.Contains(low, "debt") || strings.Contains(low, "grant") || strings.Contains(low, "nondilutive") || strings.Contains(low, "non-dilutive"):
		return "Debt/Grant"
	case fundingAmountRe.MatchString(text):
		return "Venture"
	default:
		return "Unknown"
	}
}

func makeRawJob(cid, jobID, source, company, title, loc, cc, wm, url, datePosted, salary, tags, desc string, lat, lon float64) map[string]any {
	if company == "" {
		company = "Unknown"
	}
	return map[string]any{
		"job_id":          jobID,
		"candidate_id":    cid,
		"source":          source,
		"company":         company,
		"company_key":     normalizeCompanyKey(company),
		"title":           strings.TrimSpace(title),
		"location":        strings.TrimSpace(loc),
		"country_code":    cc,
		"work_model_hint": wm,
		"url":             strings.TrimSpace(url),
		"date_posted":     strings.TrimSpace(datePosted),
		"salary_text":     salary,
		"tags_csv":        tags,
		"description":     desc,
		"latitude":        lat,
		"longitude":       lon,
	}
}

// =========================================================================
// HELPERS
// =========================================================================

func strField(m map[string]any, key string) string {
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
}

func boolField(m map[string]any, key string, def bool) bool {
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return def
}

func floatField(m map[string]any, key string, def float64) float64 {
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch n := v.(type) {
	case float64:
		return n
	case int:
		return float64(n)
	case int64:
		return float64(n)
	default:
		return def
	}
}

func sanitizeSlug(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.ReplaceAll(s, " ", "-")
	s = slugCleanRe.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	if len(s) > 48 {
		s = s[:48]
	}
	return s
}

func normalizeCompanyKey(raw string) string {
	s := compCleanRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(raw)), "")
	if s == "" {
		return "unknown"
	}
	return s
}

func cleanText(raw string, maxChars int) string {
	s := strings.ReplaceAll(raw, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	lines := strings.Split(s, "\n")
	cleaned := make([]string, 0, len(lines))
	for _, ln := range lines {
		cleaned = append(cleaned, multiSpaceRe.ReplaceAllString(strings.TrimSpace(ln), " "))
	}
	s = strings.TrimSpace(multiLineRe.ReplaceAllString(strings.Join(cleaned, "\n"), "\n\n"))
	runes := []rune(s)
	if maxChars > 0 && len(runes) > maxChars {
		s = string(runes[:maxChars])
	}
	return s
}

func cleanHTML(raw string, maxChars int) string {
	return cleanText(htmlTagRe.ReplaceAllString(raw, " "), maxChars)
}

func splitCSV(csv string) []string {
	var out []string
	for _, part := range strings.Split(csv, ",") {
		if t := strings.TrimSpace(part); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func defaultRemoteRegions(country string) string {
	c := strings.TrimSpace(country)
	switch strings.ToLower(c) {
	case "spain", "españa", "espana", "germany", "france", "portugal", "italy", "netherlands", "poland", "ireland", "sweden", "belgium", "austria":
		return fmt.Sprintf("%s,Europe,EU,EMEA,Worldwide,Anywhere,Global", c)
	case "united states", "usa", "us":
		return "United States,USA,US,North America,Worldwide,Anywhere,Global"
	case "united kingdom", "uk":
		return "United Kingdom,UK,Europe,EMEA,Worldwide,Anywhere,Global"
	default:
		if c != "" {
			return fmt.Sprintf("%s,Worldwide,Anywhere,Global", c)
		}
		return "Worldwide,Anywhere,Global"
	}
}

func main() {
	plugin := NewJobScoutPlugin()
	if err := sdk.Run(plugin); err != nil {
		log.Fatalf("bindu-jobscout-plugin runtime failed: %v", err)
	}
}
