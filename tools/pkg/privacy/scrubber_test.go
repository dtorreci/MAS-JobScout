package privacy

import (
	"strings"
	"testing"
)

func TestScrubPIIRemovesSensitiveResumeData(t *testing.T) {
	rawCV := `
Juan Perez Garcia
Email: juan.perez@gmail.com
Phone: +34 612 345 678
DNI: 12345678Z
NIE: X1234567L
IBAN: ES91 2100 0418 4502 0005 1332
Dirección: Calle Mayor 42, 28013 Madrid
Fecha de nacimiento: 14/05/1991
LinkedIn: https://www.linkedin.com/in/juanperez-dev
GitHub: github.com/juanperez

Senior Backend Engineer (2020-2026) with 8+ years of experience building Go, Python, FastAPI, PostgreSQL, Docker, Kubernetes, and MQTT systems.
Spoken languages: Spanish, English.
Secret leak test: sk-proj-1234567890abcdefghijklmnop
`
	scrubbed, stats := ScrubPII(rawCV, "Juan Perez Garcia")

	forbidden := []string{
		"juan.perez@gmail.com",
		"612 345 678",
		"12345678Z",
		"X1234567L",
		"ES91 2100",
		"Calle Mayor 42",
		"14/05/1991",
		"linkedin.com/in/juanperez-dev",
		"github.com/juanperez",
		"sk-proj-1234567890",
		"Juan",
		"Perez",
		"Garcia",
	}
	for _, f := range forbidden {
		if strings.Contains(scrubbed, f) {
			t.Errorf("scrubbed CV still contains sensitive token %q:\n%s", f, scrubbed)
		}
	}
	if !strings.Contains(scrubbed, "2020-2026") {
		t.Errorf("expected employment years range 2020-2026 to remain intact")
	}
	if stats.Emails == 0 || stats.Phones == 0 || stats.GovIDs < 2 || stats.IBANs == 0 || stats.PersonalURLs < 2 || stats.Addresses == 0 || stats.BirthDates == 0 || stats.Secrets == 0 || stats.Names == 0 {
		t.Errorf("unexpected redaction stats: %+v", stats)
	}
}

func TestSynthesizeStrictProfileZeroFreeText(t *testing.T) {
	scrubbed := `Senior Backend Engineer with 9+ years of experience in Golang, Python, FastAPI, PostgreSQL, Redis, Docker, Kubernetes, Kafka, MQTT, and LLM pipelines. Fluent in English and Spanish.`
	prof := SynthesizeStrictProfile(scrubbed, ProfilePayload{
		Country:     "Spain",
		City:        "Madrid",
		AllowRemote: true,
		AllowHybrid: true,
		MinSalary:   85000,
		Currency:    "EUR",
	})

	if prof.Mode != "privacy_strict" {
		t.Fatalf("expected mode privacy_strict, got %q", prof.Mode)
	}
	if prof.FullName != "Anonymous Candidate" {
		t.Fatalf("expected anonymous name, got %q", prof.FullName)
	}
	if prof.ScrubbedCVText != "" {
		t.Fatalf("privacy_strict must never populate ScrubbedCVText")
	}
	if !strings.Contains(prof.CoreSkillsCSV, "go") || !strings.Contains(prof.CoreSkillsCSV, "python") {
		t.Fatalf("expected extracted go/python skills, got %q", prof.CoreSkillsCSV)
	}
	if !strings.Contains(prof.SpokenLanguagesCSV, "English") || !strings.Contains(prof.SpokenLanguagesCSV, "Spanish") {
		t.Fatalf("expected English,Spanish languages, got %q", prof.SpokenLanguagesCSV)
	}
	if !strings.Contains(prof.RemoteRegionsCSV, "Europe") {
		t.Fatalf("expected Europe remote regions for Spain, got %q", prof.RemoteRegionsCSV)
	}
}
