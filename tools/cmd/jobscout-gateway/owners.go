package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

var safeIdentRe = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,31}$`)
var safeGroupRe = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{1,47}$`)
var safeHex64Re = regexp.MustCompile(`^[a-f0-9]{64}$`)

// OwnerConfig defines a single isolated candidate/friend in owners.json.
// Plaintext tokens are NEVER stored here — only lowercase hex SHA-256 digests.
type OwnerConfig struct {
	OwnerID           string   `json:"owner_id"`
	DisplayName       string   `json:"display_name"`
	TokenSHA256       string   `json:"token_sha256"`
	AliasCandidateIDs []string `json:"alias_candidate_ids,omitempty"`
}

type ownersFile struct {
	Owners []OwnerConfig `json:"owners"`
}

// OwnerStore holds validated owner records in memory and hot-reloads owners.json on change.
type OwnerStore struct {
	mu      sync.RWMutex
	path    string
	modTime time.Time
	owners  []OwnerConfig
}

// LoadOwnerStore parses and strictly validates owners.json.
func LoadOwnerStore(path string) (*OwnerStore, error) {
	st, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat owners file %s: %w", path, err)
	}
	valid, err := parseOwnersFile(path)
	if err != nil {
		return nil, err
	}
	return &OwnerStore{path: path, modTime: st.ModTime(), owners: valid}, nil
}

func parseOwnersFile(path string) ([]OwnerConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read owners file %s: %w", path, err)
	}
	var doc ownersFile
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("parse owners file %s: %w", path, err)
	}
	if len(doc.Owners) == 0 {
		return nil, fmt.Errorf("owners file %s contains zero owners", path)
	}
	seenIDs := map[string]bool{}
	var valid []OwnerConfig
	for i, o := range doc.Owners {
		o.OwnerID = strings.TrimSpace(strings.ToLower(o.OwnerID))
		o.DisplayName = strings.TrimSpace(o.DisplayName)
		o.TokenSHA256 = strings.TrimSpace(strings.ToLower(o.TokenSHA256))

		if !safeIdentRe.MatchString(o.OwnerID) {
			return nil, fmt.Errorf("owners[%d]: invalid owner_id %q", i, o.OwnerID)
		}
		if seenIDs[o.OwnerID] {
			return nil, fmt.Errorf("owners[%d]: duplicate owner_id %q", i, o.OwnerID)
		}
		seenIDs[o.OwnerID] = true
		if !safeHex64Re.MatchString(o.TokenSHA256) {
			return nil, fmt.Errorf("owners[%d] (%s): invalid token_sha256", i, o.OwnerID)
		}
		if o.DisplayName == "" {
			o.DisplayName = o.OwnerID
		}
		for _, alias := range o.AliasCandidateIDs {
			if !safeIdentRe.MatchString(alias) {
				return nil, fmt.Errorf("owners[%d] (%s): invalid alias_candidate_id %q", i, o.OwnerID, alias)
			}
		}
		valid = append(valid, o)
	}
	return valid, nil
}

func (s *OwnerStore) maybeReload() {
	if s.path == "" {
		return
	}
	st, err := os.Stat(s.path)
	if err != nil {
		return
	}
	s.mu.RLock()
	unchanged := !st.ModTime().After(s.modTime)
	s.mu.RUnlock()
	if unchanged {
		return
	}
	valid, err := parseOwnersFile(s.path)
	if err != nil {
		log.Printf("[owners] hot-reload skipped (keeping previous valid config): %v", err)
		return
	}
	s.mu.Lock()
	s.owners = valid
	s.modTime = st.ModTime()
	s.mu.Unlock()
	log.Printf("[owners] hot-reloaded %d owner(s) from %s", len(valid), s.path)
}

// Authenticate verifies a plaintext Bearer token in constant time.
func (s *OwnerStore) Authenticate(token string) (*OwnerConfig, bool) {
	token = strings.TrimSpace(token)
	if len(token) < 12 {
		return nil, false
	}
	digest := sha256.Sum256([]byte(token))
	return s.AuthenticateDigest(hex.EncodeToString(digest[:]))
}

// AuthenticateDigest verifies a SHA-256 hex digest in constant time.
func (s *OwnerStore) AuthenticateDigest(hexDigest string) (*OwnerConfig, bool) {
	s.maybeReload()
	hexDigest = strings.TrimSpace(strings.ToLower(hexDigest))
	if !safeHex64Re.MatchString(hexDigest) {
		return nil, false
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	var matched *OwnerConfig
	for i := range s.owners {
		if subtle.ConstantTimeCompare([]byte(hexDigest), []byte(s.owners[i].TokenSHA256)) == 1 {
			cp := s.owners[i]
			matched = &cp
		}
	}
	return matched, matched != nil
}

// AllowedCandidateIDs returns strictly validated SQL-safe candidate_ids for this owner.
func (o *OwnerConfig) AllowedCandidateIDs() []string {
	out := []string{o.OwnerID}
	for _, a := range o.AliasCandidateIDs {
		if a != o.OwnerID && safeIdentRe.MatchString(a) {
			out = append(out, a)
		}
	}
	return out
}

// BinduGroup returns the isolated Bindu $group namespace for this owner.
func (o *OwnerConfig) BinduGroup() string {
	return "jobscout-" + o.OwnerID
}

// HashToken returns the lowercase SHA-256 hex digest of a plaintext token.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:])
}
