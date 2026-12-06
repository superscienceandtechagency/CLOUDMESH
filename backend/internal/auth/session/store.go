package session

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

var (
	ErrInvalid = errors.New("invalid session")
	ErrExpired = errors.New("expired session")
	ErrRevoked = errors.New("revoked session")
)

type Principal struct {
	Issuer  string
	Subject string
}

func (p Principal) Valid() bool { return p.Issuer != "" && p.Subject != "" }

type Record struct {
	Principal               Principal
	CreatedAt               time.Time
	LastActivity            time.Time
	AbsoluteExpiry          time.Time
	IdleExpiry              time.Time
	CSRFSecret              []byte
	ConfigurationGeneration string
	Revoked                 bool
}

type Store struct {
	mu         sync.Mutex
	records    map[string]*Record
	idle       time.Duration
	absolute   time.Duration
	generation string
}

func NewStore(idle, absolute time.Duration, generation string) *Store {
	return &Store{records: make(map[string]*Record), idle: idle, absolute: absolute, generation: generation}
}

func randomToken(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *Store) Create(ctx context.Context, principal Principal) (string, string, error) {
	select {
	case <-ctx.Done():
		return "", "", ctx.Err()
	default:
	}
	if !principal.Valid() {
		return "", "", ErrInvalid
	}
	id, err := randomToken(32)
	if err != nil {
		return "", "", err
	}
	csrf, err := randomToken(32)
	if err != nil {
		return "", "", err
	}
	now := time.Now().UTC()
	record := &Record{
		Principal:               principal,
		CreatedAt:               now,
		LastActivity:            now,
		AbsoluteExpiry:          now.Add(s.absolute),
		IdleExpiry:              now.Add(s.idle),
		CSRFSecret:              []byte(csrf),
		ConfigurationGeneration: s.generation,
	}
	s.mu.Lock()
	if len(s.records) >= 4096 {
		s.cleanupLocked(now)
	}
	if len(s.records) >= 4096 {
		s.mu.Unlock()
		return "", "", errors.New("session store capacity exceeded")
	}
	s.records[id] = record
	s.mu.Unlock()
	return id, csrf, nil
}

func (s *Store) Resolve(ctx context.Context, id string) (*Record, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if id == "" {
		return nil, ErrInvalid
	}
	now := time.Now().UTC()
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.records[id]
	if !ok {
		return nil, ErrInvalid
	}
	if r.Revoked || r.ConfigurationGeneration != s.generation {
		return nil, ErrRevoked
	}
	if !now.Before(r.AbsoluteExpiry) || !now.Before(r.IdleExpiry) {
		delete(s.records, id)
		return nil, ErrExpired
	}
	r.LastActivity = now
	r.IdleExpiry = now.Add(s.idle)
	copyRecord := *r
	copyRecord.CSRFSecret = append([]byte(nil), r.CSRFSecret...)
	return &copyRecord, nil
}

func (s *Store) Revoke(id string) {
	if id == "" {
		return
	}
	s.mu.Lock()
	if r, ok := s.records[id]; ok {
		r.Revoked = true
	}
	delete(s.records, id)
	s.mu.Unlock()
}

func (s *Store) ValidateCSRF(id, supplied string) bool {
	if id == "" || supplied == "" {
		return false
	}
	s.mu.Lock()
	r, ok := s.records[id]
	if !ok {
		s.mu.Unlock()
		return false
	}
	csrf := append([]byte(nil), r.CSRFSecret...)
	s.mu.Unlock()
	if len(csrf) != len(supplied) {
		return false
	}
	return subtle.ConstantTimeCompare(csrf, []byte(supplied)) == 1
}

func (s *Store) Cleanup() {
	s.mu.Lock()
	s.cleanupLocked(time.Now().UTC())
	s.mu.Unlock()
}

func (s *Store) cleanupLocked(now time.Time) {
	for id, r := range s.records {
		if r.Revoked || r.ConfigurationGeneration != s.generation || !now.Before(r.AbsoluteExpiry) || !now.Before(r.IdleExpiry) {
			delete(s.records, id)
		}
	}
}

func (s *Store) Len() int { s.mu.Lock(); defer s.mu.Unlock(); return len(s.records) }
