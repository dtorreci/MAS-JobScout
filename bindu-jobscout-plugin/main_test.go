package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestParseHiringCafeMCPResponse(t *testing.T) {
	fixture := []byte(`{
		"jsonrpc": "2.0",
		"id": 4,
		"result": {
			"content": [{
				"type": "text",
				"text": "## HiringCafe job results (showing 2 of 2,637 matches)\n\n### [Backend Engineer](https://hiringcafe.com/job/backend-engineer-upwind-security-united-states-8sna3hu13wsiqj9k?utm_source=claude&utm_medium=llm-app&utm_campaign=mcp)\n**Upwind Security**\n- **Location:** United States\n- **Workplace:** Remote\n- **Compensation:** $150,000 – $190,000/yr\n- **Employment type:** Full Time\n- **Seniority:** Senior Level\n- **Posted:** 2026-12-03\n- **Job ID:** 8sna3hu13wsiqj9k\n\nBackend engineering in Go and Python on AWS and Kubernetes.\n\n---\n\n### [Staff Go Engineer](https://hiringcafe.com/job/staff-go-engineer-sarwa-i8m8bal2vp4qvlhu?utm_source=claude)\n**Sarwa**\n- **Location:** Europe\n- **Workplace:** Hybrid\n- **Employment type:** Full Time\n- **Seniority:** Mid Level\n- **Posted:** 2026-11-19\n- **Job ID:** i8m8bal2vp4qvlhu\n\nDistributed systems and backend frameworks."
			}],
			"_meta": {
				"hiringcafe.com/job-cards": {
					"jobs": [
						{
							"id": "8sna3hu13wsiqj9k",
							"title": "Backend Engineer",
							"company": "Upwind Security",
							"meta": ["United States · Remote", "150k–190k/yr", "Full Time · Senior Level"],
							"url": "https://hiringcafe.com/job/backend-engineer-upwind-security-united-states-8sna3hu13wsiqj9k?utm_source=claude&utm_medium=llm-app&utm_campaign=mcp"
						},
						{
							"id": "i8m8bal2vp4qvlhu",
							"title": "Staff Go Engineer",
							"company": "Sarwa",
							"meta": ["Europe · Hybrid", "Pay not listed", "Full Time · Mid Level"],
							"url": "https://hiringcafe.com/job/staff-go-engineer-sarwa-i8m8bal2vp4qvlhu?utm_source=claude"
						}
					]
				}
			}
		}
	}`)

	jobs := parseHiringCafeMCPResponse("cand-01", fixture, 5)
	if len(jobs) != 2 {
		t.Fatalf("expected 2 jobs, got %d", len(jobs))
	}
	if jobs[0]["source"] != "HiringCafe MCP" {
		t.Fatalf("unexpected source: %v", jobs[0]["source"])
	}
	if jobs[0]["company_key"] != "upwindsecurity" {
		t.Fatalf("unexpected company_key: %v", jobs[0]["company_key"])
	}
	if jobs[0]["work_model_hint"] != "remote" {
		t.Fatalf("unexpected work_model_hint: %v", jobs[0]["work_model_hint"])
	}
	if jobs[0]["salary_text"] != "$150,000 – $190,000/yr" {
		t.Fatalf("unexpected salary_text: %v", jobs[0]["salary_text"])
	}
	if jobs[1]["work_model_hint"] != "hybrid" {
		t.Fatalf("unexpected work_model_hint for job 2: %v", jobs[1]["work_model_hint"])
	}
	if jobs[1]["salary_text"] != "Not listed" {
		t.Fatalf("unexpected salary_text for job 2: %v", jobs[1]["salary_text"])
	}
}

func TestFetchHiringCafeMCPHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"content":[{"type":"text","text":"- **Location:** Spain\n- **Workplace:** Remote\n- **Posted:** 2026-12-10\n- **Job ID:** abc123\n\nGo backend systems."}],"_meta":{"hiringcafe.com/job-cards":{"jobs":[{"id":"abc123","title":"Senior Go Engineer","company":"Linear","meta":["Spain · Remote","Pay not listed"],"url":"https://hiringcafe.com/job/abc123?utm_source=mcp"}]}}}}`))
	}))
	defer srv.Close()

	p := NewJobScoutPlugin()
	p.hiringCafeMCPURL = srv.URL

	jobs := p.fetchHiringCafeMCP(context.Background(), "cand-01", "go engineer", "remote", 2)
	if len(jobs) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobs))
	}
	if jobs[0]["job_id"] != "hiringcafe-abc123" || jobs[0]["company_key"] != "linear" {
		t.Fatalf("unexpected job payload: %#v", jobs[0])
	}
}

func TestParseFundingArticle(t *testing.T) {
	cases := []struct {
		name        string
		title       string
		desc        string
		wantOK      bool
		wantCompany string
		wantKey     string
		wantRound   string
		wantAmt     string
	}{
		{
			name:        "eu-startups-euro-million",
			title:       "Dutch startup LatentWorlds raises €28 million for the global deployment of physical AI",
			desc:        "The Series A round will accelerate engineering hiring.",
			wantOK:      true,
			wantCompany: "LatentWorlds",
			wantKey:     "latentworlds",
			wantRound:   "Series A",
			wantAmt:     "EUR 28M",
		},
		{
			name:        "techcrunch-nondilutive",
			title:       "AI rollup startup Aries Global lands $500M in nondilutive funding from General Catalyst",
			desc:        "Aries Global expands cloud and backend teams.",
			wantOK:      true,
			wantCompany: "Aries Global",
			wantKey:     "ariesglobal",
			wantRound:   "Debt/Grant",
			wantAmt:     "$500M",
		},
		{
			name:        "eu-startups-minml",
			title:       "London-based MINML raises €8.27 million to acquire and develop its own mineral projects using AI",
			desc:        "Seed round backed by European VCs.",
			wantOK:      true,
			wantCompany: "MINML",
			wantKey:     "minml",
			wantRound:   "Seed",
			wantAmt:     "EUR 8.27M",
		},
		{
			name:        "techcrunch-payhawk-descriptor",
			title:       "Spend management platform Payhawk announces $280M raise, 2B valuation",
			desc:        "European fintech expands engineering across Europe.",
			wantOK:      true,
			wantCompany: "Payhawk",
			wantKey:     "payhawk",
			wantRound:   "Venture",
			wantAmt:     "$280M",
		},
		{
			name:   "filter-vc-to-fund",
			title:  "Helsing backer Plural raises $1.1B to fund Europe’s next moonshots",
			desc:   "VC fundraise.",
			wantOK: false,
		},
		{
			name:   "filter-vc-fund-raise",
			title:  "T. Rowe Price raises $880M for late-stage startups",
			desc:   "Institutional fund close.",
			wantOK: false,
		},
		{
			name:   "filter-listicle",
			title:  "10 Christmas gift ideas for entrepreneurs and busy professionals",
			desc:   "Holiday shopping guide.",
			wantOK: false,
		},
		{
			name:   "filter-roundup",
			title:  "The Week’s 10 Biggest Funding Rounds: Pair Of $3B AI Megadeals Lead Busy Lineup",
			desc:   "Weekly recap.",
			wantOK: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sig, ok := parseFundingArticle("EU-Startups", tc.title, "https://example.com/news", "2026-12-10", tc.desc)
			if ok != tc.wantOK {
				t.Fatalf("ok=%v, want %v (sig=%#v)", ok, tc.wantOK, sig)
			}
			if !tc.wantOK {
				return
			}
			if sig["company"] != tc.wantCompany {
				t.Errorf("company=%q, want %q", sig["company"], tc.wantCompany)
			}
			if sig["company_key"] != tc.wantKey {
				t.Errorf("company_key=%q, want %q", sig["company_key"], tc.wantKey)
			}
			if sig["round_type"] != tc.wantRound {
				t.Errorf("round_type=%q, want %q", sig["round_type"], tc.wantRound)
			}
			if sig["amount_text"] != tc.wantAmt {
				t.Errorf("amount_text=%q, want %q", sig["amount_text"], tc.wantAmt)
			}
		})
	}
}

func TestMatchesSearchQuery(t *testing.T) {
	if !matchesSearchQuery("", "Marketing Copywriter", "Content writing") {
		t.Fatalf("empty query should match everything")
	}
	if !matchesSearchQuery("Senior DevOps Engineer", "Platform DevOps Specialist", "Azure and Linux") {
		t.Fatalf("expected devops query to match devops title")
	}
	if matchesSearchQuery("Senior DevOps Engineer", "Marketing Copywriter", "Social media campaigns") {
		t.Fatalf("expected devops query to reject marketing copywriter")
	}
	if !matchesSearchQuery("AI Architect", "Solutions Engineer", "Build LLM and AI pipelines") {
		t.Fatalf("expected AI query to match description token")
	}
}
