package k8s

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeKubeconfig(t *testing.T, server, contextName, clusterName string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "kubeconfig")
	body := "apiVersion: v1\nkind: Config\nclusters:\n- name: " + clusterName + "\n  cluster:\n    server: " + server + "\n    insecure-skip-tls-verify: false\ncontexts:\n- name: " + contextName + "\n  context:\n    cluster: " + clusterName + "\ncurrent-context: " + contextName + "\n"
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMissingAndInvalidKubeconfig(t *testing.T) {
	base := Config{KubeconfigPath: "", ContextName: "local", ClusterID: "cluster-one", RequestTimeout: 10 * time.Second}
	if err := base.Validate(); err == nil {
		t.Fatal("missing kubeconfig accepted")
	}
	base.KubeconfigPath = "/missing/kubeconfig"
	if _, err := base.NewRESTConfig(); err == nil {
		t.Fatal("missing kubeconfig file accepted")
	}

	path := writeKubeconfig(t, "https://127.0.0.1:6443", "local", "cluster-one")
	base.KubeconfigPath = path
	base.ContextName = "missing"
	if _, err := base.NewRESTConfig(); err == nil {
		t.Fatal("missing context accepted")
	}

	base.ContextName = "local"
	restConfig, err := base.NewRESTConfig()
	if err != nil {
		t.Fatal(err)
	}
	if restConfig.Insecure {
		t.Fatal("TLS verification disabled")
	}
	if restConfig.Host != "https://127.0.0.1:6443" {
		t.Fatal("wrong selected host")
	}
}

func TestHTTPServerRejected(t *testing.T) {
	path := writeKubeconfig(t, "http://127.0.0.1:8080", "local", "cluster-one")
	cfg := Config{KubeconfigPath: path, ContextName: "local", ClusterID: "cluster-one", RequestTimeout: 10 * time.Second}
	if _, err := cfg.NewRESTConfig(); err == nil {
		t.Fatal("HTTP Kubernetes server accepted")
	}
}

func TestClusterIdentityMismatch(t *testing.T) {
	path := writeKubeconfig(t, "https://127.0.0.1:6443", "local", "cluster-one")
	cfg := Config{KubeconfigPath: path, ContextName: "local", ClusterID: "cluster-two", RequestTimeout: 10 * time.Second}
	if _, err := cfg.NewRESTConfig(); err == nil {
		t.Fatal("cluster identity mismatch accepted")
	}
}

func TestNoContextFallback(t *testing.T) {
	path := writeKubeconfig(t, "https://127.0.0.1:6443", "one", "cluster-one")
	cfg := Config{KubeconfigPath: path, ContextName: "two", ClusterID: "cluster-one", RequestTimeout: 10 * time.Second}
	if _, err := cfg.NewRESTConfig(); err == nil {
		t.Fatal("fallback context accepted")
	}
}
