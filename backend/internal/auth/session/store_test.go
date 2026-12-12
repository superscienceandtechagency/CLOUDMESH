package session

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestCreateResolveRevoke(t *testing.T) {
	store := NewStore(15*time.Minute, 8*time.Hour, "generation-1")
	id, csrf, err := store.Create(context.Background(), Principal{Issuer: "https://localhost:8443/realms/cloudmesh-local", Subject: "user-1"})
	if err != nil {
		t.Fatal(err)
	}
	if id == "" || csrf == "" {
		t.Fatal("expected opaque identifiers")
	}
	record, err := store.Resolve(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if record.Principal.Subject != "user-1" {
		t.Fatal("principal mismatch")
	}
	if !store.ValidateCSRF(id, csrf) {
		t.Fatal("valid CSRF rejected")
	}
	store.Revoke(id)
	if _, err := store.Resolve(context.Background(), id); err == nil {
		t.Fatal("revoked session resolved")
	}
}

func TestSessionIdentifiersRotate(t *testing.T) {
	s := NewStore(time.Hour, 8*time.Hour, "g")
	id1, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	id2, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	if id1 == id2 {
		t.Fatal("session identifiers were reused")
	}
}

func TestIdleAndAbsoluteExpiry(t *testing.T) {
	s := NewStore(10*time.Millisecond, 20*time.Millisecond, "g")
	id, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(25 * time.Millisecond)
	if _, err := s.Resolve(context.Background(), id); err == nil {
		t.Fatal("expired session resolved")
	}

	s = NewStore(time.Hour, 10*time.Millisecond, "g")
	id, _, err = s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(15 * time.Millisecond)
	if _, err := s.Resolve(context.Background(), id); err == nil {
		t.Fatal("absolute expiry ignored")
	}
}

func TestConcurrentCreateResolve(t *testing.T) {
	s := NewStore(time.Hour, 8*time.Hour, "g")
	id, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan bool, 20)
	for i := 0; i < 20; i++ {
		go func() { _, err := s.Resolve(context.Background(), id); done <- err == nil }()
	}
	for i := 0; i < 20; i++ {
		if !<-done {
			t.Fatal("concurrent resolution failed")
		}
	}
}

func TestConcurrentResolveRevoke(t *testing.T) {
	s := NewStore(time.Hour, 8*time.Hour, "g")
	id, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = s.Resolve(context.Background(), id)
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		s.Revoke(id)
	}()
	wg.Wait()
	if _, err := s.Resolve(context.Background(), id); err == nil {
		t.Fatal("session remained usable after concurrent revoke")
	}
}

func TestSessionStoreCapacityFailsClosed(t *testing.T) {
	s := NewStore(time.Hour, 8*time.Hour, "g")
	for i := 0; i < 4096; i++ {
		if _, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"}); err != nil {
			t.Fatalf("failed to fill session store at %d: %v", i, err)
		}
	}
	if _, _, err := s.Create(context.Background(), Principal{Issuer: "issuer", Subject: "subject"}); err == nil {
		t.Fatal("session store capacity overflow accepted")
	}
}
