// jobscout-gateway — Owner-Isolated Multi-Tenant Gateway & Private Career Portal
// for MAS-JobScout on Bindu Sovereign AI Fabric (100% Local Ollama · Zero Raw CVs).
//
// Security & Privacy boundaries:
//   1. External guests NEVER receive Bindu credentials or direct access to /api/v1/messages/sql.
//   2. Guests authenticate via personal Bearer token stored ONLY as SHA-256 in owners.json (0600).
//   3. Server forcibly stamps candidate_id=owner_id and $group="jobscout-<owner>", runs a
//      second-layer PII scrubber, and publishes transient (persist: false) profile envelopes to
//      Bindu's official mqtt_integration TLS listener (bindu/in).
//   4. GET /api/v1/dashboard executes strictly server-side candidate_id-filtered read-only SQL
//      against Bindu's official POST /api/v1/messages/sql — zero cross-owner leaks.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/dtorreci/MAS-JobScout/tools/pkg/privacy"
)

const sessionCookieName = "js_owner_digest"

type GatewayServer struct {
	Store        *OwnerStore
	Backend      BinduBackend
	BinduUser    string
	PublicURL    string
	SecureCookie bool
	OllamaModel  string
}

func (g *GatewayServer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", g.handleHealth)
	mux.HandleFunc("/api/v1/auth/login", g.handleLogin)
	mux.HandleFunc("/api/v1/auth/logout", g.handleLogout)
	mux.HandleFunc("/api/v1/dashboard", g.handleDashboard)
	mux.HandleFunc("/api/v1/profile", g.handleProfile)
	mux.HandleFunc("/api/v1/profile/wipe", g.handleProfileWipe)
	mux.HandleFunc("/api/v1/sweep", g.handleSweep)
	mux.HandleFunc("/api/v1/funding/sweep", g.handleFundingSweep)
	mux.HandleFunc("/api/v1/triage", g.handleTriage)
	mux.HandleFunc("/", g.handlePortal)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'unsafe-inline'; script-src 'unsafe-inline'")
		next.ServeHTTP(w, r)
	})
}

func (g *GatewayServer) resolveOwner(r *http.Request) (*OwnerConfig, bool) {
	if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(auth), "bearer ") {
		return g.Store.Authenticate(strings.TrimSpace(auth[7:]))
	}
	if tok := strings.TrimSpace(r.Header.Get("X-JobScout-Token")); tok != "" {
		return g.Store.Authenticate(tok)
	}
	if c, err := r.Cookie(sessionCookieName); err == nil && c != nil {
		return g.Store.AuthenticateDigest(c.Value)
	}
	return nil, false
}

func (g *GatewayServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":               true,
		"service":          "jobscout-gateway",
		"ai_engine":        "Local Ollama (" + g.ollamaLabel() + ")",
		"cloud_forwarding": false,
		"time":             time.Now().UTC().Format(time.RFC3339),
	})
}

func (g *GatewayServer) ollamaLabel() string {
	if strings.TrimSpace(g.OllamaModel) != "" {
		return g.OllamaModel
	}
	return "qwen2.5:3b"
}

func (g *GatewayServer) handlePortal(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	ownerID := "-"
	if owner, ok := g.resolveOwner(r); ok {
		ownerID = owner.OwnerID
	}
	log.Printf("[portal] visit owner=%s ip=%s country=%s ua=%q", ownerID, clientIP(r), clientCountry(r), clientUA(r))
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = io.WriteString(w, portalHTML)
}

func (g *GatewayServer) handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	var req struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&req); err != nil {
		log.Printf("[auth] login bad_request ip=%s country=%s", clientIP(r), clientCountry(r))
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid JSON body"})
		return
	}
	owner, ok := g.Store.Authenticate(req.Token)
	if !ok {
		log.Printf("[auth] login failed ip=%s country=%s", clientIP(r), clientCountry(r))
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "invalid token"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    HashToken(req.Token),
		Path:     "/",
		HttpOnly: true,
		Secure:   g.SecureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   86400 * 7,
	})
	log.Printf("[auth] login ok owner=%s ip=%s country=%s", owner.OwnerID, clientIP(r), clientCountry(r))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":           true,
		"owner_id":     owner.OwnerID,
		"display_name": owner.DisplayName,
	})
}

func (g *GatewayServer) handleLogout(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   g.SecureCookie,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (g *GatewayServer) handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	owner, ok := g.resolveOwner(r)
	if !ok {
		log.Printf("[dashboard] unauthorized ip=%s country=%s", clientIP(r), clientCountry(r))
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "authentication required"})
		return
	}

	queryOrEmpty := func(sql string) []map[string]any {
		rows, err := g.Backend.QuerySQL(sql)
		if err != nil || rows == nil {
			return []map[string]any{}
		}
		return rows
	}

	profSQL, err := BuildOwnerProfileSQL(owner)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	oppsSQL, _ := BuildOwnerOpportunitiesSQL(owner)
	disqSQL, _ := BuildOwnerDisqualifiedOpportunitiesSQL(owner)
	appsSQL, _ := BuildOwnerApplicationsSQL(owner)
	fupSQL, _ := BuildOwnerFollowUpsSQL(owner)
	tailSQL, _ := BuildOwnerTailoringSQL(owner)
	prepSQL, _ := BuildOwnerInterviewPrepSQL(owner)
	funnelSQL, _ := BuildOwnerFunnelSQL(owner)

	profRows := queryOrEmpty(profSQL)
	var profile map[string]any
	if len(profRows) > 0 {
		profile = profRows[0]
	}
	opps := queryOrEmpty(oppsSQL)
	disq := queryOrEmpty(disqSQL)
	apps := queryOrEmpty(appsSQL)
	fups := queryOrEmpty(fupSQL)
	tailoring := queryOrEmpty(tailSQL)
	prep := queryOrEmpty(prepSQL)
	funding := queryOrEmpty(BuildPublicFundingSignalsSQL())

	var funnel PipelineFunnel
	var recQual, recScored, recTailReq, recTailDone, recPrepReq, recPrepDone int
	for _, r := range queryOrEmpty(funnelSQL) {
		cnt := asIntVal(r["cnt"])
		rec := asIntVal(r["recent_cnt"])
		switch fmt.Sprint(r["stage"]) {
		case "RawJobPosting":
			funnel.RawIngested = cnt
		case "QualifiedJobCandidate":
			funnel.GateQualified = cnt
			recQual = rec
		case "JobAISemanticVerdict":
			funnel.AIVerdicts = cnt
		case "ScoredJobOpportunity":
			funnel.ScoredTotal = cnt
			recScored = rec
		case "CVTailoringRequest":
			recTailReq = rec
		case "TailoredCVSuggestions":
			recTailDone = rec
		case "InterviewPrepRequest":
			recPrepReq = rec
		case "InterviewPrepBrief":
			recPrepDone = rec
		}
	}
	var failJobs, failTailor, failPrep int
	for _, r := range queryOrEmpty(BuildRecentAIFailuresSQL()) {
		fc := asIntVal(r["fail_cnt"])
		switch fmt.Sprint(r["reactor_id"]) {
		case "jobscout-semantic-reviewer":
			failJobs = fc
		case "jobscout-cv-tailor":
			failTailor = fc
		case "jobscout-interview-prep":
			failPrep = fc
		}
	}
	if recQual > recScored+failJobs {
		funnel.PendingJobs = recQual - recScored - failJobs
	}
	if recTailReq > recTailDone+failTailor {
		funnel.PendingTailor = recTailReq - recTailDone - failTailor
	}
	if recPrepReq > recPrepDone+failPrep {
		funnel.PendingPrep = recPrepReq - recPrepDone - failPrep
	}

	kpis := DashboardKPIs{
		OpportunitiesCount: len(opps),
		ApplicationsCount:  len(apps),
		TailoringCount:     len(tailoring),
		InterviewPrepCount: len(prep),
		FollowUpsDueCount:  len(fups),
	}
	for _, o := range opps {
		if fmt.Sprint(o["fit_tier"]) == "top_match" {
			kpis.TopMatchesCount++
		}
		if asIntVal(o["recently_funded"]) > 0 {
			kpis.FundedMatchesCount++
		}
	}

	log.Printf("[dashboard] ok owner=%s raw=%d qual=%d opps=%d apps=%d ip=%s country=%s", owner.OwnerID, funnel.RawIngested, funnel.GateQualified, len(opps), len(apps), clientIP(r), clientCountry(r))
	writeJSON(w, http.StatusOK, OwnerDashboardPayload{
		Owner: OwnerMeta{
			OwnerID:     owner.OwnerID,
			DisplayName: owner.DisplayName,
			BinduGroup:  owner.BinduGroup(),
		},
		PrivacyPosture: PrivacyPosture{
			AIEngine:        "100% Local Ollama (" + g.ollamaLabel() + ")",
			CloudForwarding: false,
			RawCVPersisted:  false,
			OwnerIsolation:  "SHA-256 Token + Server-Enforced candidate_id SQL Filter",
		},
		GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
		Profile:        profile,
		KPIs:           kpis,
		Funnel:         funnel,
		Opportunities:  opps,
		Disqualified:   disq,
		Applications:   apps,
		FollowUps:      fups,
		CVTailoring:    tailoring,
		InterviewPrep:  prep,
		FundingSignals: funding,
	})
}

func (g *GatewayServer) handleProfile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	owner, ok := g.resolveOwner(r)
	if !ok {
		log.Printf("[profile] unauthorized ip=%s country=%s", clientIP(r), clientCountry(r))
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "authentication required"})
		return
	}
	var req privacy.ProfilePayload
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid profile JSON"})
		return
	}
	env, scrubStats, err := StampProfileEnvelope(owner, g.BinduUser, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	n, err := g.Backend.PublishBatch([]map[string]any{env})
	if err != nil {
		log.Printf("[profile] publish_error owner=%s err=%v", owner.OwnerID, err)
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "failed to publish profile to Bindu"})
		return
	}
	log.Printf("[profile] ok owner=%s type=%v server_scrubbed=%d ip=%s", owner.OwnerID, env["$type"], scrubStats.Total(), clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                   true,
		"published":            n,
		"message_type":         env["$type"],
		"candidate_id":         owner.OwnerID,
		"server_pii_redacted":  scrubStats.Total(),
		"raw_cv_persisted":     false,
	})
}

func (g *GatewayServer) handleProfileWipe(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	owner, ok := g.resolveOwner(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "authentication required"})
		return
	}
	env := StampWipeProfileEnvelope(owner, g.BinduUser)
	if _, err := g.Backend.PublishBatch([]map[string]any{env}); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "failed to wipe profile"})
		return
	}
	log.Printf("[profile] wiped owner=%s ip=%s", owner.OwnerID, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "wiped": true, "candidate_id": owner.OwnerID})
}

func (g *GatewayServer) handleSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	owner, ok := g.resolveOwner(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "authentication required"})
		return
	}
	var req SweepRequestBody
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid sweep JSON"})
		return
	}
	env, err := StampSweepEnvelope(owner, g.BinduUser, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if _, err := g.Backend.PublishBatch([]map[string]any{env}); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "failed to publish sweep request"})
		return
	}
	log.Printf("[sweep] ok owner=%s ip=%s", owner.OwnerID, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "candidate_id": owner.OwnerID})
}

func (g *GatewayServer) handleTriage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	owner, ok := g.resolveOwner(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "authentication required"})
		return
	}
	var req TriageRequestBody
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid triage JSON"})
		return
	}
	env, err := StampTriageEnvelope(owner, g.BinduUser, req)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	if _, err := g.Backend.PublishBatch([]map[string]any{env}); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "failed to publish triage event"})
		return
	}
	log.Printf("[triage] ok owner=%s action=%s ip=%s", owner.OwnerID, req.Action, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": req.Action, "candidate_id": owner.OwnerID})
}

func (g *GatewayServer) handleFundingSweep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]any{"ok": false, "error": "method not allowed"})
		return
	}
	owner, ok := g.resolveOwner(r)
	if !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"ok": false, "error": "authentication required"})
		return
	}
	env := map[string]any{
		"$type":     "FundingSweepRequest",
		"$version":  "1.0.0",
		"$group":    "jobscout-public",
		"$producer": owner.OwnerID,
		"$user":     g.BinduUser,
		"$when":     time.Now().UTC().Format(time.RFC3339),
		"fields": map[string]any{
			"feeds_csv":    "techcrunch_venture_rss,eu_startups_rss,crunchbase_news_rss,sifted_rss",
			"max_per_feed": 15,
		},
	}
	if _, err := g.Backend.PublishBatch([]map[string]any{env}); err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]any{"ok": false, "error": "failed to trigger funding sweep"})
		return
	}
	log.Printf("[funding_sweep] ok owner=%s ip=%s", owner.OwnerID, clientIP(r))
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func asIntVal(v any) int {
	switch tv := v.(type) {
	case float64:
		return int(tv)
	case int:
		return tv
	case int64:
		return int(tv)
	default:
		return 0
	}
}

func sanitizeLogVal(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return "-"
	}
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
		if b.Len() >= maxLen {
			break
		}
	}
	out := strings.TrimSpace(b.String())
	if out == "" {
		return "-"
	}
	return out
}

func clientIP(r *http.Request) string {
	if cf := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); cf != "" {
		return sanitizeLogVal(cf, 64)
	}
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		return sanitizeLogVal(strings.Split(xff, ",")[0], 64)
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err == nil && host != "" {
		return sanitizeLogVal(host, 64)
	}
	return sanitizeLogVal(r.RemoteAddr, 64)
}

func clientCountry(r *http.Request) string {
	return sanitizeLogVal(r.Header.Get("CF-IPCountry"), 8)
}

func clientUA(r *http.Request) string {
	return sanitizeLogVal(r.UserAgent(), 96)
}

func main() {
	var (
		listenAddr    = flag.String("listen", "127.0.0.1:8788", "HTTP listen address")
		ownersPath    = flag.String("owners", "./owners.json", "Path to owners.json (SHA-256 hashed tokens, mode 0600)")
		binduMQTT     = flag.String("bindu-mqtt", "127.0.0.1:1885", "Bindu official mqtt_integration TLS address")
		binduSQL      = flag.String("bindu-sql", "https://127.0.0.1:8444/api/v1/messages/sql", "Bindu official read-only SQL API URL")
		binduCA       = flag.String("bindu-ca", "", "Path to Bindu Cluster Root CA (.crt)")
		binduInsecure = flag.Bool("bindu-insecure", false, "Skip TLS verification on local loopback (dev only)")
		publicURL     = flag.String("public-url", "http://127.0.0.1:8788", "Public HTTPS URL of this portal")
		secureCookie  = flag.Bool("secure-cookie", true, "Set Secure flag on session cookie (true behind HTTPS/Cloudflare)")
		ollamaModel   = flag.String("ollama-model", "qwen2.5:3b", "Display label for local Ollama model shown in privacy banner")
	)
	flag.Parse()

	binduUser := strings.TrimSpace(os.Getenv("BINDU_AUTH_USER"))
	binduPass := strings.TrimSpace(os.Getenv("BINDU_AUTH_PASS"))
	if binduUser == "" || binduPass == "" {
		log.Fatal("BINDU_AUTH_USER and BINDU_AUTH_PASS environment variables are required")
	}

	store, err := LoadOwnerStore(*ownersPath)
	if err != nil {
		log.Fatalf("load owners: %v", err)
	}
	backend, err := NewLiveBinduBackend(*binduMQTT, *binduSQL, binduUser, binduPass, *binduCA, *binduInsecure)
	if err != nil {
		log.Fatalf("init Bindu backend: %v", err)
	}

	srv := &GatewayServer{
		Store:        store,
		Backend:      backend,
		BinduUser:    binduUser,
		PublicURL:    *publicURL,
		SecureCookie: *secureCookie,
		OllamaModel:  *ollamaModel,
	}

	httpSrv := &http.Server{
		Addr:              *listenAddr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("jobscout-gateway listening on %s (public=%s, ollama=%s, owners=%s)", *listenAddr, *publicURL, *ollamaModel, *ownersPath)
	if err := httpSrv.ListenAndServe(); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
