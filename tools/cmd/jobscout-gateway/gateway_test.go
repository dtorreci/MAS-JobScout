package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mockBackend struct {
	published []map[string]any
	queries   []string
}

func (m *mockBackend) PublishBatch(envelopes []map[string]any) (int, error) {
	m.published = append(m.published, envelopes...)
	return len(envelopes), nil
}

func (m *mockBackend) QuerySQL(sql string) ([]map[string]any, error) {
	m.queries = append(m.queries, sql)
	return []map[string]any{}, nil
}

func newTestGateway(t *testing.T) (*GatewayServer, *mockBackend, string, string) {
	t.Helper()
	aliceTok := "js_alice_1234567890abcdef1234567890"
	bobTok := "js_bob_fedcba0987654321fedcba098765"

	tmp := t.TempDir()
	ownersPath := filepath.Join(tmp, "owners.json")
	doc := ownersFile{
		Owners: []OwnerConfig{
			{OwnerID: "alice", DisplayName: "Alice", TokenSHA256: HashToken(aliceTok)},
			{OwnerID: "bob", DisplayName: "Bob", TokenSHA256: HashToken(bobTok)},
		},
	}
	raw, _ := json.Marshal(doc)
	if err := os.WriteFile(ownersPath, raw, 0o600); err != nil {
		t.Fatalf("write owners: %v", err)
	}
	store, err := LoadOwnerStore(ownersPath)
	if err != nil {
		t.Fatalf("load owners: %v", err)
	}
	mb := &mockBackend{}
	gw := &GatewayServer{
		Store:        store,
		Backend:      mb,
		BinduUser:    "jobscout-gw",
		PublicURL:    "https://jobscout.example.com",
		SecureCookie: true,
		OllamaModel:  "qwen2.5-coder:0.5b",
	}
	return gw, mb, aliceTok, bobTok
}

func TestGatewayRejectsUnauthorized(t *testing.T) {
	gw, _, _, _ := newTestGateway(t)
	h := gw.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", rec.Code)
	}
}

func TestGatewayForcesOwnerStampingAndScrubsPII(t *testing.T) {
	gw, mb, aliceTok, _ := newTestGateway(t)
	h := gw.Handler()

	// Malicious client tries to inject PII + spoof another owner
	body := `{
		"mode": "privacy_strict",
		"country": "Spain",
		"primary_category": "Backend",
		"tier1_roles_csv": "Senior Go Engineer",
		"core_skills_csv": "go,kubernetes,postgresql",
		"cv_summary": "Contact alice@gmail.com or +34 611 222 333 DNI 12345678Z linkedin.com/in/alice-dev"
	}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile", bytes.NewBufferString(body))
	req.Header.Set("Authorization", "Bearer "+aliceTok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if len(mb.published) != 1 {
		t.Fatalf("expected 1 published envelope, got %d", len(mb.published))
	}
	env := mb.published[0]
	if env["$type"] != "CVExtractedProfile" {
		t.Errorf("expected CVExtractedProfile, got %v", env["$type"])
	}
	if env["$group"] != "jobscout-alice" || env["$producer"] != "alice" {
		t.Errorf("expected forced alice stamping, got group=%v producer=%v", env["$group"], env["$producer"])
	}
	fields := env["fields"].(map[string]any)
	if fields["candidate_id"] != "alice" || fields["email"] != "" || fields["full_name"] != "Anonymous Candidate" {
		t.Errorf("unexpected stamped fields: %#v", fields)
	}
	summary := fields["cv_summary"].(string)
	for _, leaked := range []string{"alice@gmail.com", "611 222 333", "12345678Z", "linkedin.com/in/alice-dev"} {
		if strings.Contains(summary, leaked) {
			t.Errorf("server-side PII scrubber missed %q in %q", leaked, summary)
		}
	}
}

func TestGatewayDashboardSQLStrictlyOwnerScoped(t *testing.T) {
	gw, mb, _, bobTok := newTestGateway(t)
	h := gw.Handler()

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+bobTok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	// First 6 queries must strictly filter by ('bob') and NEVER mention 'alice'
	if len(mb.queries) < 6 {
		t.Fatalf("expected at least 6 SQL queries, got %d", len(mb.queries))
	}
	for i := 0; i < 6; i++ {
		q := mb.queries[i]
		if !strings.Contains(q, "('bob')") {
			t.Errorf("query %d missing strict ('bob') filter:\n%s", i, q)
		}
		if strings.Contains(q, "alice") {
			t.Errorf("query %d leaked alice:\n%s", i, q)
		}
	}
}

func TestGatewayProfileWipe(t *testing.T) {
	gw, mb, aliceTok, _ := newTestGateway(t)
	h := gw.Handler()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/profile/wipe", bytes.NewBufferString(`{"confirm":true}`))
	req.Header.Set("Authorization", "Bearer "+aliceTok)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if len(mb.published) != 1 {
		t.Fatalf("expected 1 wipe envelope")
	}
	fields := mb.published[0]["fields"].(map[string]any)
	if fields["candidate_id"] != "alice" || fields["full_name"] != "Wiped Profile" || fields["allow_remote"] != false {
		t.Errorf("unexpected wipe envelope fields: %#v", fields)
	}
}
