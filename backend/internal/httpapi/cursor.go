package httpapi

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"sync"
	"time"

	sessionpkg "cloudmesh/backend/internal/auth/session"
)

type cursorRecord struct {
	Principal              sessionpkg.Principal
	SessionID              string
	ClusterID              string
	Resource               string
	Namespace              string
	Limit                  int
	KubernetesContinuation string
	NamespaceSkip          int
	VisibilityScope        string
	ExpiresAt              time.Time
}

type cursorStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	records map[string]cursorRecord
}

func newCursorStore(ttl time.Duration) *cursorStore {
	return &cursorStore{ttl: ttl, records: make(map[string]cursorRecord)}
}

func (s *cursorStore) Create(ctx context.Context, record cursorRecord) (string, error) {
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
	}
	random := make([]byte, 32)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(random)
	record.ExpiresAt = time.Now().UTC().Add(s.ttl)

	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().UTC()
	for key, candidate := range s.records {
		if !now.Before(candidate.ExpiresAt) {
			delete(s.records, key)
		}
	}
	if len(s.records) >= 4096 {
		return "", context.DeadlineExceeded
	}
	s.records[token] = record
	return token, nil
}

func (s *cursorStore) Resolve(token string) (cursorRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	record, ok := s.records[token]
	if !ok {
		return cursorRecord{}, false
	}
	if !time.Now().UTC().Before(record.ExpiresAt) {
		delete(s.records, token)
		return cursorRecord{}, false
	}
	return record, true
}
