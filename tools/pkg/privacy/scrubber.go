// Package privacy provides deterministic local CV text extraction, comprehensive
// PII/secret scrubbing, and zero-CV-text structured profile synthesis so raw resumes
// and personal identifiers never leave a candidate's machine.
package privacy

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ledongthuc/pdf"
)

// ProfilePayload is the structured, PII-free candidate profile exchanged between
// jobscout-push / browser portal and jobscout-gateway.
type ProfilePayload struct {
	Mode                   string  `json:"mode"` // "privacy_strict" (default) or "scrubbed"
	FullName               string  `json:"full_name"`
	City                   string  `json:"city"`
	Country                string  `json:"country"`
	RemoteRegionsCSV       string  `json:"remote_regions_csv"`
	AllowRemote            bool    `json:"allow_remote"`
	AllowHybrid            bool    `json:"allow_hybrid"`
	AllowOnsite            bool    `json:"allow_onsite"`
	AllowFreelance         bool    `json:"allow_freelance"`
	SpokenLanguagesCSV     string  `json:"spoken_languages_csv"`
	PrimaryCategory        string  `json:"primary_category"`
	Tier1RolesCSV          string  `json:"tier1_roles_csv"`
	Tier2RolesCSV          string  `json:"tier2_roles_csv"`
	CoreSkillsCSV          string  `json:"core_skills_csv"`
	BonusSkillsCSV         string  `json:"bonus_skills_csv"`
	RejectTitleKeywordsCSV string  `json:"reject_title_keywords_csv"`
	FormerEmployersCSV     string  `json:"former_employers_csv"`
	MinSalary              float64 `json:"min_salary"`
	Currency               string  `json:"currency"`
	AlertThreshold         float64 `json:"alert_threshold"`
	CVSummary              string  `json:"cv_summary"`
	// ScrubbedCVText is ONLY populated when Mode == "scrubbed" (explicit opt-in)
	// and is always processed transiently (RawCVSubmission persist=false).
	ScrubbedCVText string `json:"scrubbed_cv_text,omitempty"`
}

// ScrubStats summarizes PII/secret redactions performed deterministically.
type ScrubStats struct {
	Emails       int `json:"emails_redacted"`
	Phones       int `json:"phones_redacted"`
	GovIDs       int `json:"gov_ids_redacted"`
	IBANs        int `json:"ibans_redacted"`
	PersonalURLs int `json:"personal_urls_redacted"`
	Addresses    int `json:"addresses_redacted"`
	BirthDates   int `json:"birth_dates_redacted"`
	Secrets      int `json:"secrets_redacted"`
	Names        int `json:"names_redacted"`
}

func (s ScrubStats) Total() int {
	return s.Emails + s.Phones + s.GovIDs + s.IBANs + s.PersonalURLs + s.Addresses + s.BirthDates + s.Secrets + s.Names
}

var (
	emailRe       = regexp.MustCompile(`(?i)\b[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}\b`)
	phoneRe       = regexp.MustCompile(`(?i)(?:(?:\+|00)\d{1,3}[\s.\-]?)?(?:\(?\d{2,4}\)?[\s.\-]?){2,4}\d{2,4}\b`)
	dniNieRe      = regexp.MustCompile(`(?i)\b(?:[XYZ]\d{7}[A-Z]|\d{8}[A-HJ-NP-TV-Z])\b`)
	ssnRe         = regexp.MustCompile(`\b\d{3}-\d{2}-\d{4}\b`)
	ibanRe        = regexp.MustCompile(`(?i)\b[A-Z]{2}\d{2}(?:[\s\-]?\d{4}){3,6}\b`)
	personalURLRe = regexp.MustCompile(`(?i)(?:https?://)?(?:www\.)?(?:linkedin\.com/in/[^\s,;)]+|github\.com/[^\s,;)]+|gitlab\.com/[^\s,;)]+|twitter\.com/[^\s,;)]+|x\.com/[^\s,;)]+|t\.me/[^\s,;)]+)`)
	addressLineRe = regexp.MustCompile(`(?im)^\s*(?:address|direcci[oó]n|domicilio|calle|c/|avda\.?|avenida|paseo|plaza|street|apt\.?|postal|c\.?p\.?)[:\s].*$`)
	dobLineRe     = regexp.MustCompile(`(?im)(?:date of birth|born|dob|fecha de nacimiento|nacimiento)[:\s]*[^\n,;|]{3,40}`)
	secretRe      = regexp.MustCompile(`(?i)(?:-----BEGIN [A-Z ]+ PRIVATE KEY-----[\s\S]*?-----END [A-Z ]+ PRIVATE KEY-----|sk-[a-z0-9_\-]{16,}|gh[pousr]_[a-z0-9]{20,}|AKIA[0-9A-Z]{16}|ASIA[0-9A-Z]{16}|AIza[0-9A-Za-z\-_]{30,}|xox[baprs]-[0-9a-zA-Z\-]{10,}|js_[a-z0-9_\-]{16,}|qb_[a-z0-9_\-]{16,}|eyJ[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,}\.[A-Za-z0-9_\-]{10,})`)
	multiSpaceRe  = regexp.MustCompile(`[ \t]{2,}`)
	multiLineRe   = regexp.MustCompile(`\n{3,}`)
	slugCleanRe   = regexp.MustCompile(`[^a-z0-9\-]+`)
	compCleanRe   = regexp.MustCompile(`[^a-z0-9]+`)
	yearsExpRe    = regexp.MustCompile(`(?i)\b(\d{1,2})\+?\s*(?:years?|a[nñ]os)\s*(?:of\s+)?(?:experience|experiencia|building|developing|working)?`)
)

// ScrubPII deterministically removes personal identifiers and secrets from raw CV text.
// optionalNames can include the candidate's full name / surname tokens to strip explicitly.
func ScrubPII(raw string, optionalNames ...string) (string, ScrubStats) {
	var stats ScrubStats
	out := raw

	replaceCount := func(re *regexp.Regexp, repl string, counter *int) {
		out = re.ReplaceAllStringFunc(out, func(m string) string {
			// Guard phone regex against matching short years like "2020-2024" or pure 4-digit numbers.
			if re == phoneRe {
				digits := countDigits(m)
				if digits < 9 || digits > 15 {
					return m
				}
				if strings.Contains(m, "-") && digits == 8 {
					return m
				}
			}
			*counter++
			return repl
		})
	}

	replaceCount(secretRe, "[redacted-secret]", &stats.Secrets)
	replaceCount(emailRe, "[redacted-email]", &stats.Emails)
	replaceCount(personalURLRe, "[redacted-profile-url]", &stats.PersonalURLs)
	replaceCount(ibanRe, "[redacted-iban]", &stats.IBANs)
	replaceCount(ssnRe, "[redacted-id]", &stats.GovIDs)
	replaceCount(dniNieRe, "[redacted-id]", &stats.GovIDs)
	replaceCount(dobLineRe, "[redacted-dob]", &stats.BirthDates)
	replaceCount(addressLineRe, "[redacted-address]", &stats.Addresses)
	replaceCount(phoneRe, "[redacted-phone]", &stats.Phones)

	for _, name := range optionalNames {
		for _, tok := range strings.Fields(strings.TrimSpace(name)) {
			if len([]rune(tok)) < 3 {
				continue
			}
			re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(tok) + `\b`)
			replaceCount(re, "[redacted-name]", &stats.Names)
		}
	}

	return CleanText(out, 5500), stats
}

func countDigits(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n++
		}
	}
	return n
}

// ExtractCVTextLocal extracts plain text strictly on the local machine from .pdf, .txt, or .md.
func ExtractCVTextLocal(path string, maxChars int) (string, string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".pdf":
		txt, err := extractPDFPureGo(path)
		cleaned := CleanText(txt, maxChars)
		if err == nil && len([]rune(cleaned)) >= 40 {
			return cleaned, "pure-go-pdf", nil
		}
		fbTxt, fbErr := extractPDFWithPdftotext(path)
		if fbErr == nil {
			fbClean := CleanText(fbTxt, maxChars)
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
		cleaned := CleanText(string(b), maxChars)
		if cleaned == "" {
			return "", "", fmt.Errorf("CV text file is empty")
		}
		return cleaned, "plain-text", nil
	default:
		return "", "", fmt.Errorf("unsupported CV extension %q (supported: .pdf, .txt, .md)", ext)
	}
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

// Tech skill vocabulary for deterministic zero-text extraction (--privacy-strict).
var knownSkills = []struct {
	Canonical string
	Patterns  []string
	Category  string
}{
	{"go", []string{"golang", " go ", "go,", "go/", "go."}, "Backend"},
	{"python", []string{"python"}, "Backend"},
	{"fastapi", []string{"fastapi"}, "Backend"},
	{"django", []string{"django"}, "Backend"},
	{"java", []string{"java ", "java,", "java/", "spring boot", "springboot"}, "Backend"},
	{"rust", []string{"rust"}, "Backend"},
	{"node.js", []string{"node.js", "nodejs", "express", "nestjs"}, "Backend"},
	{"typescript", []string{"typescript"}, "Full-stack"},
	{"javascript", []string{"javascript"}, "Full-stack"},
	{"react", []string{"react", "next.js", "nextjs"}, "Full-stack"},
	{"vue", []string{"vue.js", "vuejs", "nuxt"}, "Full-stack"},
	{"angular", []string{"angular"}, "Full-stack"},
	{"kotlin", []string{"kotlin"}, "Android"},
	{"android", []string{"android", "jetpack compose"}, "Android"},
	{"swift", []string{"swift", "swiftui"}, "iOS"},
	{"ios", []string{"ios"}, "iOS"},
	{"postgresql", []string{"postgresql", "postgres"}, "Backend"},
	{"mysql", []string{"mysql", "mariadb"}, "Backend"},
	{"mongodb", []string{"mongodb", "mongo"}, "Backend"},
	{"redis", []string{"redis"}, "Backend"},
	{"kafka", []string{"kafka"}, "Backend"},
	{"mqtt", []string{"mqtt"}, "Backend"},
	{"graphql", []string{"graphql"}, "Backend"},
	{"rest", []string{"rest api", "restful", "openapi"}, "Backend"},
	{"grpc", []string{"grpc", "protobuf"}, "Backend"},
	{"docker", []string{"docker"}, "DevOps"},
	{"kubernetes", []string{"kubernetes", "k8s", "helm"}, "DevOps"},
	{"terraform", []string{"terraform", "opentofu"}, "DevOps"},
	{"aws", []string{"aws", "amazon web services"}, "DevOps"},
	{"gcp", []string{"gcp", "google cloud"}, "DevOps"},
	{"azure", []string{"azure"}, "DevOps"},
	{"linux", []string{"linux"}, "DevOps"},
	{"ci/cd", []string{"ci/cd", "github actions", "gitlab ci", "jenkins"}, "DevOps"},
	{"llm", []string{"llm", "langchain", "rag", "genai", "generative ai", "ollama"}, "AI"},
	{"pytorch", []string{"pytorch"}, "AI"},
	{"tensorflow", []string{"tensorflow"}, "AI"},
	{"machine learning", []string{"machine learning", "mlops", "scikit-learn"}, "AI"},
	{"sql", []string{"sql", "bigquery", "snowflake", "dbt", "spark"}, "Data"},
	{"playwright", []string{"playwright", "cypress", "selenium"}, "QA"},
}

var knownLanguages = []struct {
	Name     string
	Patterns []string
}{
	{"English", []string{"english", "inglés", "ingles"}},
	{"Spanish", []string{"spanish", "español", "espanol", "castellano"}},
	{"German", []string{"german", "deutsch", "alemán", "aleman"}},
	{"French", []string{"french", "français", "francés", "frances"}},
	{"Portuguese", []string{"portuguese", "português", "portugués"}},
	{"Italian", []string{"italian", "italiano"}},
	{"Dutch", []string{"dutch", "nederlands"}},
	{"Catalan", []string{"catalan", "català", "catalán"}},
}

// SynthesizeStrictProfile extracts ONLY structured technical signals from a scrubbed CV
// on the client machine so ZERO free-form resume text ever leaves the laptop.
func SynthesizeStrictProfile(scrubbedText string, base ProfilePayload) ProfilePayload {
	low := " " + strings.ToLower(scrubbedText) + " "

	var foundSkills []string
	catScore := map[string]int{}
	for _, sk := range knownSkills {
		matched := false
		for _, pat := range sk.Patterns {
			if strings.Contains(low, pat) {
				matched = true
				break
			}
		}
		if matched {
			foundSkills = append(foundSkills, sk.Canonical)
			catScore[sk.Category]++
		}
	}

	// Detect spoken languages
	var foundLangs []string
	for _, lang := range knownLanguages {
		for _, pat := range lang.Patterns {
			if strings.Contains(low, pat) {
				foundLangs = append(foundLangs, lang.Name)
				break
			}
		}
	}
	if len(foundLangs) == 0 {
		foundLangs = []string{"English"}
	}

	// Determine primary category
	primaryCat := strings.TrimSpace(base.PrimaryCategory)
	if primaryCat == "" {
		bestCat := "Backend"
		bestCount := 0
		for cat, cnt := range catScore {
			if cnt > bestCount || (cnt == bestCount && cat < bestCat) {
				bestCat = cat
				bestCount = cnt
			}
		}
		primaryCat = bestCat
	}

	// Detect approximate seniority / years of experience
	years := 0
	for _, m := range yearsExpRe.FindAllStringSubmatch(scrubbedText, -1) {
		if len(m) >= 2 {
			if n, err := strconv.Atoi(m[1]); err == nil && n > years && n <= 35 {
				years = n
			}
		}
	}
	seniorityPrefix := ""
	switch {
	case years >= 7 || strings.Contains(low, "staff ") || strings.Contains(low, "principal ") || strings.Contains(low, "architect"):
		seniorityPrefix = "Senior "
	case years >= 3 || strings.Contains(low, "senior "):
		seniorityPrefix = "Senior "
	case years > 0 && years < 3:
		seniorityPrefix = "Mid-Level "
	}

	coreSkills := strings.TrimSpace(base.CoreSkillsCSV)
	bonusSkills := strings.TrimSpace(base.BonusSkillsCSV)
	if coreSkills == "" {
		if len(foundSkills) > 8 {
			coreSkills = strings.Join(foundSkills[:8], ",")
			if bonusSkills == "" {
				bonusSkills = strings.Join(foundSkills[8:], ",")
			}
		} else if len(foundSkills) > 0 {
			coreSkills = strings.Join(foundSkills, ",")
		} else {
			coreSkills = "software,engineering"
		}
	}

	tier1 := strings.TrimSpace(base.Tier1RolesCSV)
	if tier1 == "" {
		tier1 = defaultTier1Roles(primaryCat, seniorityPrefix)
	}
	tier2 := strings.TrimSpace(base.Tier2RolesCSV)
	if tier2 == "" {
		tier2 = defaultTier2Roles(primaryCat)
	}

	langs := strings.TrimSpace(base.SpokenLanguagesCSV)
	if langs == "" {
		sort.Strings(foundLangs)
		langs = strings.Join(foundLangs, ",")
	}

	country := strings.TrimSpace(base.Country)
	if country == "" {
		country = "Spain"
	}
	regions := strings.TrimSpace(base.RemoteRegionsCSV)
	if regions == "" {
		regions = DefaultRemoteRegions(country)
	}
	rejectKws := strings.TrimSpace(base.RejectTitleKeywordsCSV)
	if rejectKws == "" {
		rejectKws = "intern,internship,sales manager,counsel,lawyer"
	}
	currency := strings.TrimSpace(strings.ToUpper(base.Currency))
	if currency == "" {
		currency = "EUR"
	}
	threshold := base.AlertThreshold
	if threshold <= 0 || threshold > 100 {
		threshold = 75.0
	}

	expPhrase := ""
	if years > 0 {
		expPhrase = fmt.Sprintf(" with ~%d+ years experience", years)
	}
	summary := strings.TrimSpace(base.CVSummary)
	if summary == "" {
		summary = fmt.Sprintf("Anonymous %s%s specialist%s. Target roles: %s. Core stack: %s. Languages: %s.",
			seniorityPrefix, primaryCat, expPhrase, tier1, coreSkills, langs)
	}
	if len(summary) > 360 {
		summary = summary[:357] + "..."
	}

	out := base
	out.Mode = "privacy_strict"
	out.FullName = "Anonymous Candidate"
	out.Country = country
	out.RemoteRegionsCSV = regions
	out.SpokenLanguagesCSV = langs
	out.PrimaryCategory = primaryCat
	out.Tier1RolesCSV = tier1
	out.Tier2RolesCSV = tier2
	out.CoreSkillsCSV = strings.ToLower(coreSkills)
	out.BonusSkillsCSV = strings.ToLower(bonusSkills)
	out.RejectTitleKeywordsCSV = strings.ToLower(rejectKws)
	out.Currency = currency
	out.AlertThreshold = threshold
	out.CVSummary = summary
	out.ScrubbedCVText = "" // GUARANTEED ZERO FREE-TEXT CV UPLOADED
	return out
}

func defaultTier1Roles(cat, prefix string) string {
	switch cat {
	case "AI":
		return prefix + "AI Engineer," + prefix + "Machine Learning Engineer,LLM Systems Engineer"
	case "DevOps":
		return prefix + "DevOps Engineer," + prefix + "Platform Engineer," + prefix + "Site Reliability Engineer"
	case "Full-stack":
		return prefix + "Full-Stack Engineer," + prefix + "Software Engineer,TypeScript Engineer"
	case "Android":
		return prefix + "Android Engineer," + prefix + "Kotlin Engineer,Mobile Engineer"
	case "iOS":
		return prefix + "iOS Engineer," + prefix + "Swift Engineer,Mobile Engineer"
	case "Data":
		return prefix + "Data Engineer," + prefix + "Analytics Engineer,Data Platform Engineer"
	case "QA":
		return prefix + "QA Automation Engineer," + prefix + "SDET,Quality Engineer"
	default:
		return prefix + "Backend Engineer," + prefix + "Software Engineer,Distributed Systems Engineer"
	}
}

func defaultTier2Roles(cat string) string {
	switch cat {
	case "AI":
		return "Backend Engineer,Data Engineer,Applied Scientist"
	case "DevOps":
		return "Cloud Engineer,Infrastructure Engineer,Backend Engineer"
	case "Full-stack":
		return "Backend Engineer,Frontend Engineer,Product Engineer"
	default:
		return "Platform Engineer,Full-Stack Engineer,AI Systems Engineer"
	}
}

// DefaultRemoteRegions derives allowed remote geographic tokens from a residence country.
func DefaultRemoteRegions(country string) string {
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

// CleanText normalizes whitespace and truncates cleanly to maxChars runes.
func CleanText(raw string, maxChars int) string {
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

// SanitizeSlug normalizes an arbitrary string into a safe lowercase slug.
func SanitizeSlug(raw string) string {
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

// NormalizeCompanyKey produces the canonical alphanumeric deduplication key.
func NormalizeCompanyKey(raw string) string {
	s := compCleanRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(raw)), "")
	if s == "" {
		return "unknown"
	}
	return s
}
