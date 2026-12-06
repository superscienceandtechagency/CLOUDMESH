package authz

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func writeMapping(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "authorization-mapping.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func validMapping() string {
	return `version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces:
      - team-a
      - team-b
    workloadNamespaces:
      - team-a
`
}

func TestFileMappingProviderValidAndReload(t *testing.T) {
	path := writeMapping(t, validMapping())
	provider := &FileMappingProvider{Path: path, ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
	mapping, err := provider.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(mapping.Entries) != 1 || len(mapping.Entries[0].VisibleNamespaces) != 2 {
		t.Fatalf("unexpected mapping: %#v", mapping)
	}

	modified := `version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces:
      - team-c
    workloadNamespaces: []
`
	if err := os.WriteFile(path, []byte(modified), 0600); err != nil {
		t.Fatal(err)
	}
	mapping, err = provider.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(mapping.Entries[0].VisibleNamespaces) != 1 || mapping.Entries[0].VisibleNamespaces[0] != "team-c" {
		t.Fatal("mapping reload not observed")
	}
}

func TestFileMappingProviderRejectsMalformedAndDuplicate(t *testing.T) {
	badDocuments := []string{
		"version: 1\nentries: [",
		`version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: ""
    visibleNamespaces: []
    workloadNamespaces: []
`,
		`version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a]
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-b]
    workloadNamespaces: []
`,
		`version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [Team_A]
    workloadNamespaces: []
`,
	}
	for _, content := range badDocuments {
		path := writeMapping(t, content)
		provider := &FileMappingProvider{Path: path, ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
		if _, err := provider.Load(context.Background()); !errors.Is(err, ErrInvalidConfiguration) {
			t.Fatalf("bad mapping accepted: %v", err)
		}
	}
}

func TestMissingFileAndExactPrincipalMatching(t *testing.T) {
	provider := &FileMappingProvider{Path: "/missing/authorization-mapping.yaml", ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
	if _, err := provider.Load(context.Background()); !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("missing file: %v", err)
	}

	path := writeMapping(t, validMapping())
	provider = &FileMappingProvider{Path: path, ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
	authorizer := &ConcreteAuthorizer{Provider: provider}

	visible, err := authorizer.VisibleNamespaces(context.Background(), Principal{Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a"})
	if err != nil {
		t.Fatal(err)
	}
	if len(visible) != 2 {
		t.Fatalf("unexpected visibility: %#v", visible)
	}

	if _, err := authorizer.VisibleNamespaces(context.Background(), Principal{Issuer: "https://other.example/realms/cloudmesh-local", Subject: "subject-a"}); err != nil {
		t.Fatal(err)
	}
	if err := authorizer.AuthorizeWorkloadRequest(context.Background(), Principal{Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a"}, "team-a"); err != nil {
		t.Fatal(err)
	}
	if err := authorizer.AuthorizeWorkloadRequest(context.Background(), Principal{Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a"}, "team-b"); !errors.Is(err, ErrMissingWorkloadGrant) {
		t.Fatalf("visible namespace without workload grant: %v", err)
	}
	if err := authorizer.AuthorizeWorkloadRequest(context.Background(), Principal{Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a"}, "team-c"); !errors.Is(err, ErrUnauthorizedNamespace) {
		t.Fatalf("unauthorized namespace: %v", err)
	}
}
