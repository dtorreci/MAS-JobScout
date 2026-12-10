package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildProfilePayloadStrictFromLocalTXT(t *testing.T) {
	tmp := t.TempDir()
	cvFile := filepath.Join(tmp, "resume.txt")
	content := `
Elena Navarro
Email: elena.navarro@example.com
Phone: +34 699 111 222
DNI: 87654321X
Address: Calle Serrano 100, Madrid
LinkedIn: https://linkedin.com/in/elenanavarro

Staff AI & Backend Engineer with 8+ years experience in Python, Go, FastAPI, PostgreSQL, Docker, Kubernetes, and LLM systems.
Languages: English, Spanish.
`
	if err := os.WriteFile(cvFile, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp cv: %v", err)
	}

	payload, stats, engine, err := buildProfilePayload(cliOptions{
		CVPath:        cvFile,
		RedactName:    "Elena Navarro",
		PrivacyStrict: true,
		Country:       "Spain",
		AllowRemote:   true,
		Currency:      "EUR",
	})
	if err != nil {
		t.Fatalf("buildProfilePayload failed: %v", err)
	}
	if engine != "plain-text" {
		t.Errorf("expected plain-text engine, got %q", engine)
	}
	if stats.Emails == 0 || stats.Phones == 0 || stats.GovIDs == 0 || stats.Names == 0 {
		t.Errorf("expected PII redactions, got %+v", stats)
	}
	if payload.Mode != "privacy_strict" {
		t.Errorf("expected privacy_strict, got %q", payload.Mode)
	}
	if payload.ScrubbedCVText != "" {
		t.Errorf("privacy_strict must never include ScrubbedCVText")
	}
	for _, secret := range []string{"Elena", "Navarro", "elena.navarro", "699", "87654321X", "Serrano"} {
		if strings.Contains(payload.CVSummary, secret) {
			t.Errorf("CVSummary leaked %q: %s", secret, payload.CVSummary)
		}
	}
}

func TestBuildProfilePayloadManualZeroCV(t *testing.T) {
	payload, _, engine, err := buildProfilePayload(cliOptions{
		PrivacyStrict: true,
		Country:       "Spain",
		City:          "Madrid",
		AllowRemote:   true,
		AllowHybrid:   true,
		Category:      "Backend",
		Tier1Roles:    "Senior Backend Engineer,Staff Go Engineer",
		CoreSkills:    "go,postgresql,kubernetes,mqtt",
		Languages:     "English,Spanish",
		MinSalary:     90000,
		Currency:      "EUR",
	})
	if err != nil {
		t.Fatalf("manual zero-CV failed: %v", err)
	}
	if engine != "manual-zero-cv" {
		t.Errorf("expected manual-zero-cv, got %q", engine)
	}
	if payload.FullName != "Anonymous Candidate" || payload.ScrubbedCVText != "" {
		t.Errorf("unexpected payload: %+v", payload)
	}
}
