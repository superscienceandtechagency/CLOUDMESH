package oidc

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"sync"
	"time"
)

var ErrTransaction = errors.New("invalid login transaction")

type Transaction struct {
	State                string
	Nonce                string
	PKCEVerifier         string
	PostLoginDestination string
	CreatedAt            time.Time
	ExpiresAt            time.Time
	Binding              string
}

type TransactionStore struct {
	mu       sync.Mutex
	records  map[string]*Transaction
	bindings map[string]string
	ttl      time.Duration
}

func NewTransactionStore(ttl time.Duration) *TransactionStore {
	return &TransactionStore{records: make(map[string]*Transaction), bindings: make(map[string]string), ttl: ttl}
}

func randomValue(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (s *TransactionStore) Create(ctx context.Context, destination, binding string) (*Transaction, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	state, err := randomValue(32)
	if err != nil {
		return nil, err
	}
	nonce, err := randomValue(32)
	if err != nil {
		return nil, err
	}
	verifier, err := randomValue(48)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	t := &Transaction{State: state, Nonce: nonce, PKCEVerifier: verifier, PostLoginDestination: destination, CreatedAt: now, ExpiresAt: now.Add(s.ttl), Binding: binding}
	s.mu.Lock()
	if len(s.records) >= 2048 {
		s.cleanupLocked(now)
	}
	if len(s.records) >= 2048 {
		s.mu.Unlock()
		return nil, errors.New("login transaction store capacity exceeded")
	}
	s.records[state] = t
	s.bindings[binding] = state
	s.mu.Unlock()
	return t, nil
}

func (s *TransactionStore) Consume(ctx context.Context, state, binding string) (*Transaction, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}
	if state == "" || binding == "" {
		return nil, ErrTransaction
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.records[state]
	if !ok || t.Binding != binding || t.ExpiresAt.Before(time.Now().UTC()) {
		delete(s.records, state)
		return nil, ErrTransaction
	}
	delete(s.records, state)
	if s.bindings[binding] == state {
		delete(s.bindings, binding)
	}
	return t, nil
}

func PKCEChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}

func (s *TransactionStore) Cleanup() {
	s.mu.Lock()
	s.cleanupLocked(time.Now().UTC())
	s.mu.Unlock()
}

func (s *TransactionStore) cleanupLocked(now time.Time) {
	for state, t := range s.records {
		if t.ExpiresAt.Before(now) {
			delete(s.records, state)
			if s.bindings[t.Binding] == state {
				delete(s.bindings, t.Binding)
			}
		}
	}
}
