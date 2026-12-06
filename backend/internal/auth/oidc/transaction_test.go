package oidc

import (
	"context"
	"testing"
	"time"
)

func TestTransactionCreateConsumeReplay(t *testing.T) {
	s := NewTransactionStore(5 * time.Minute)
	tx, err := s.Create(context.Background(), "https://localhost:8443", "binding")
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Consume(context.Background(), tx.State, "binding")
	if err != nil {
		t.Fatal(err)
	}
	if got.Nonce == "" || got.PKCEVerifier == "" {
		t.Fatal("missing transaction secrets")
	}
	if _, err := s.Consume(context.Background(), tx.State, "binding"); err == nil {
		t.Fatal("transaction replay succeeded")
	}
}

func TestTransactionExpiryAndBinding(t *testing.T) {
	s := NewTransactionStore(5 * time.Millisecond)
	tx, err := s.Create(context.Background(), "https://localhost:8443", "binding")
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	if _, err := s.Consume(context.Background(), tx.State, "binding"); err == nil {
		t.Fatal("expired transaction consumed")
	}

	tx, err = s.Create(context.Background(), "https://localhost:8443", "binding")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Consume(context.Background(), tx.State, "wrong-binding"); err == nil {
		t.Fatal("wrong binding consumed")
	}
}

func TestPKCEChallenge(t *testing.T) {
	if got := PKCEChallenge("verifier"); got == "" || got == "verifier" {
		t.Fatal("invalid PKCE challenge")
	}
}
