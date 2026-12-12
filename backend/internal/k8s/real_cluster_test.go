package k8s

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"
)

func TestRealClusterAdapter(t *testing.T) {
	if os.Getenv("CLOUDMESH_RUN_REAL_K8S_TESTS") != "1" {
		t.Skip("real Kubernetes verification is opt-in")
	}

	cfg, err := ConfigFromEnvironment()
	if err != nil {
		t.Fatalf("real cluster configuration rejected: %v", err)
	}
	adapter, err := NewAdapter(cfg)
	if err != nil {
		t.Fatalf("adapter initialization failed: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var namespaces []NamespaceSummary
	continuation := ""
	for {
		page, err := adapter.ListNamespacePage(ctx, 200, continuation)
		if err != nil {
			t.Fatalf("namespace list failed: %v", err)
		}
		namespaces = append(namespaces, page.Items...)
		if page.NextContinuation == "" {
			break
		}
		continuation = page.NextContinuation
	}
	foundAllowed, foundDenied := false, false
	for _, namespace := range namespaces {
		if namespace.Name == "cloudmesh-phase8-allowed" {
			foundAllowed = true
		}
		if namespace.Name == "cloudmesh-phase8-denied" {
			foundDenied = true
		}
	}
	if !foundAllowed || !foundDenied {
		t.Fatalf("expected test namespaces missing: allowed=%v denied=%v", foundAllowed, foundDenied)
	}

	podPage, err := adapter.ListPods(ctx, "cloudmesh-phase8-allowed", 50, "")
	pods := podPage.Items
	if err != nil {
		t.Fatalf("allowed pod list failed: %v", err)
	}
	if len(pods) == 0 {
		t.Fatal("allowed pod list returned no fixture")
	}

	deploymentPage, err := adapter.ListDeployments(ctx, "cloudmesh-phase8-allowed", 50, "")
	deployments := deploymentPage.Items
	if err != nil {
		t.Fatalf("allowed deployment list failed: %v", err)
	}
	if len(deployments) == 0 {
		t.Fatal("allowed deployment list returned no fixture")
	}

	servicePage, err := adapter.ListServices(ctx, "cloudmesh-phase8-allowed", 50, "")
	services := servicePage.Items
	if err != nil {
		t.Fatalf("allowed service list failed: %v", err)
	}
	if len(services) == 0 {
		t.Fatal("allowed service list returned no fixture")
	}

	if _, err := adapter.ListPods(ctx, "cloudmesh-phase8-denied", 50, ""); err == nil {
		t.Fatal("unauthorized denied namespace pod list succeeded")
	} else {
		var adapterErr *AdapterError
		if !errors.As(err, &adapterErr) || adapterErr.Kind != PermissionDenied {
			t.Fatalf("unexpected denied namespace error: %v", err)
		}
	}
}
