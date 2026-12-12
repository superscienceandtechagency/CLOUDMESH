package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cloudmesh/backend/internal/config"
	"cloudmesh/backend/internal/httpapi"
	"cloudmesh/backend/internal/logging"
)

func TestInitializeKubernetesAdapterWithoutConfiguration(t *testing.T) {
	t.Setenv("CLOUDMESH_KUBECONFIG", "")
	t.Setenv("CLOUDMESH_KUBE_CONTEXT", "")
	t.Setenv("CLOUDMESH_KUBE_CLUSTER_ID", "")
	adapter, err := initializeKubernetesAdapter()
	if err != nil {
		t.Fatalf("unconfigured Kubernetes adapter rejected: %v", err)
	}
	if adapter != nil {
		t.Fatal("unconfigured Kubernetes adapter unexpectedly initialized")
	}
}

func TestInitializeKubernetesAdapterRejectsPartialConfiguration(t *testing.T) {
	t.Setenv("CLOUDMESH_KUBECONFIG", "")
	t.Setenv("CLOUDMESH_KUBE_CONTEXT", "local")
	t.Setenv("CLOUDMESH_KUBE_CLUSTER_ID", "")
	if _, err := initializeKubernetesAdapter(); err == nil {
		t.Fatal("partial Kubernetes configuration accepted")
	}
}

func TestShutdownHTTPServerOnContextCancellation(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})}
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(listener) }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := shutdownHTTPServer(ctx, server, time.Second); err != nil {
		t.Fatalf("graceful shutdown failed: %v", err)
	}
	select {
	case err := <-serveDone:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("server exited with %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not stop after cancellation")
	}
}

func TestShutdownHTTPServerForcesCloseAfterTimeout(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	server := &http.Server{Handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		close(entered)
		<-release
	})}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(listener) }()
	requestDone := make(chan struct{})
	go func() {
		defer close(requestDone)
		resp, err := http.Get("http://" + listener.Addr().String())
		if err == nil {
			_ = resp.Body.Close()
		}
	}()
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("request did not enter the handler")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err = shutdownHTTPServer(ctx, server, 25*time.Millisecond)
	close(release)
	if err == nil {
		t.Fatal("timed-out graceful shutdown returned success")
	}
	if time.Since(start) > time.Second {
		t.Fatal("shutdown exceeded its bounded fallback")
	}
	select {
	case err := <-serveDone:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("server exited with %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("server did not stop after forced close")
	}
	select {
	case <-requestDone:
	case <-time.After(time.Second):
		t.Fatal("client request did not finish")
	}
}

func TestReadinessRequiresConfiguredDependencies(t *testing.T) {
	handler := httpapi.New(config.Config{}, nil, nil, nil, logging.New("error")).Handler()
	resp := httptest.NewRecorder()
	handler.ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness returned %d, want %d", resp.Code, http.StatusServiceUnavailable)
	}
}
