// Profile: ai-safe
// bindu-jobscout-plugin — Integrated Bindu BPR Plugin (Go) for MAS-JobScout
//
// Runs natively inside Bindu's managed BPR plugin runtime (zero standalone binaries):
//   1. OnEvent("CandidateCVFileRequest") -> extracts plain text from a local PDF/TXT/MD file
//      or transient base64 PDF (never storing binary PDFs in the ledger) and emits
//      RawCVSubmission@1.0.0 -> triggers jobscout-cv-profiler -> CandidateProfile@1.0.0.
//   2. OnEvent("JobSweepRequest") & OnTrigger("scheduled-sweep") -> performs 1-to-N fan-out
//      across keyless JSON job boards, direct corporate ATS slugs, and public RSS/XML feeds,
//      emitting individual RawJobPosting@1.0.0 events straight onto Bindu's internal bus.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"bindunet/sdk"
	"github.com/ledongthuc/pdf"
)

var (
	multiSpaceRe = regexp.MustCompile(`[ \t]{2,}`)
	multiLineRe  = regexp.MustCompile(`\n{3,}`)
	slugCleanRe  = regexp.MustCompile(`[^a-z0-9\-]+`)
	compCleanRe  = regexp.MustCompile(`[^a-z0-9]+`)
	htmlTagRe    = regexp.MustCompile(`<[^>]+>`)
)

type JobScoutPlugin struct {
	httpClient *http.Client
}

func NewJobScoutPlugin() *JobScoutPlugin {
	return &JobScoutPlugin{
		httpClient: &http.Client{Timeout: 12 * time.Second},
	}
}

func (p *JobScoutPlugin) Handshake() sdk.HandshakeInfo {
	return sdk.HandshakeInfo{
		Inputs:  []string{"CandidateCVFileRequest", "JobSweepRequest"},
		Outputs: []string{"RawCVSubmission", "RawJobPosting"},
		Capabilities: []string{
			"timer:cron",
			"error:event",
		},
		Language: "go",
	}
}

func (p *JobScoutPlugin) OnTrigger(ctx *sdk.Context, trigger sdk.Trigger) ([]sdk.Message, error) {
	cid := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_CANDIDATE_ID"))
	if cid == "" {
		return nil, nil
	}
	sources := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_SOURCES"))
	if sources == "" {
		sources = "himalayas,remotive,arbeitnow,weworkremotely_rss"
	}
	slugs := strings.TrimSpace(os.Getenv("JOBSCOUT_DEFAULT_ATS_SLUGS"))
	return p.runSweep(ctx.Context(), cid, sources, slugs, 5)
}

func (p *JobScoutPlugin) OnEvent(ctx *sdk.Context, event sdk.Event) ([]sdk.Message, error) {
	switch event.MessageType {
	case "CandidateCVFileRequest":
		return p.handleCVFileRequest(ctx, event.Payload)
	case "JobSweepRequest":
		return p.handleJobSweepRequest(ctx, event.Payload)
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
	maxPer := int(floatField(pl, "max_per_source", 5))
	if maxPer < 1 {
		maxPer = 5
	}
	if maxPer > 50 {
		maxPer = 50
	}
	return p.runSweep(ctx.Context(), cid, sources, slugs, maxPer)
}

func (p *JobScoutPlugin) runSweep(ctx context.Context, cid, sourcesCSV, slugsCSV string, maxPer int) ([]sdk.Message, error) {
	sources := splitCSV(sourcesCSV)
	slugs := splitCSV(slugsCSV)
	var out []sdk.Message

	for _, src := range sources {
		var items []map[string]any
		switch strings.ToLower(src) {
		case "himalayas":
			items = p.fetchHimalayas(ctx, cid, maxPer)
		case "remotive":
			items = p.fetchRemotive(ctx, cid, maxPer)
		case "arbeitnow":
			items = p.fetchArbeitnow(ctx, cid, maxPer)
		case "hn_algolia":
			items = p.fetchHNAlgolia(ctx, cid, maxPer)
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

func (p *JobScoutPlugin) fetchHimalayas(ctx context.Context, cid string, limit int) []map[string]any {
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
	url := fmt.Sprintf("https://himalayas.app/jobs/api?limit=%d", limit)
	if err := p.getJSON(ctx, url, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for i, j := range body.Jobs {
		if i >= limit {
			break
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
		out = append(out, makeRawJob(cid, "himalayas-"+sanitizeSlug(j.GUID), "Himalayas", j.CompanyName, j.Title, loc, "GLOBAL", "remote", link, time.Now().UTC().Format("2006-01-02"), sal, j.EmploymentType, cleanHTML(j.Excerpt, 1400), 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchRemotive(ctx context.Context, cid string, limit int) []map[string]any {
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
	url := fmt.Sprintf("https://remotive.com/api/remote-jobs?category=software-dev&limit=%d", limit)
	if err := p.getJSON(ctx, url, &body); err != nil {
		return nil
	}
	var out []map[string]any
	for i, j := range body.Jobs {
		if i >= limit {
			break
		}
		loc := strings.TrimSpace(j.CandidateRequiredLocation)
		if loc == "" {
			loc = "Worldwide"
		}
		sal := strings.TrimSpace(j.Salary)
		if sal == "" {
			sal = "Not listed"
		}
		out = append(out, makeRawJob(cid, fmt.Sprintf("remotive-%d", j.ID), "Remotive", j.CompanyName, j.Title, loc+" (100% remote)", "GLOBAL", "remote", j.URL, j.PublicationDate, sal, j.Category, cleanHTML(j.Description, 1400), 0, 0))
	}
	return out
}

func (p *JobScoutPlugin) fetchArbeitnow(ctx context.Context, cid string, limit int) []map[string]any {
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
	for i, j := range body.Data {
		if i >= limit {
			break
		}
		loc := j.Location
		wm := "unknown"
		if j.Remote {
			loc += " (100% remote)"
			wm = "remote"
		}
		out = append(out, makeRawJob(cid, "arbeitnow-"+j.Slug, "Arbeitnow", j.CompanyName, j.Title, loc, "EU", wm, j.URL, time.Now().UTC().Format("2006-01-02"), "Not listed", "europe,ats", cleanHTML(j.Description, 1400), 0, 0))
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
