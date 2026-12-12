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

func TestSharedNamespaceAndMappingRemoval(t *testing.T) {
	path := writeMapping(t, `version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a]
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-b"
    visibleNamespaces: [team-a]
    workloadNamespaces: []
`)
	provider := &FileMappingProvider{Path: path, ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
	authorizer := &ConcreteAuthorizer{Provider: provider}

	if err := authorizer.AuthorizeWorkloadRequest(context.Background(), Principal{
		Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a",
	}, "team-a"); err != nil {
		t.Fatalf("shared namespace grant denied: %v", err)
	}
	if err := authorizer.AuthorizeWorkloadRequest(context.Background(), Principal{
		Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-b",
	}, "team-a"); !errors.Is(err, ErrMissingWorkloadGrant) {
		t.Fatalf("principal inherited workload grant: %v", err)
	}

	visibleA, err := authorizer.VisibleNamespaces(context.Background(), Principal{
		Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a",
	})
	if err != nil || len(visibleA) != 1 || visibleA[0] != "team-a" {
		t.Fatalf("unexpected subject-a visibility: %#v err=%v", visibleA, err)
	}
	visibleB, err := authorizer.VisibleNamespaces(context.Background(), Principal{
		Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-b",
	})
	if err != nil || len(visibleB) != 1 || visibleB[0] != "team-a" {
		t.Fatalf("unexpected subject-b visibility: %#v err=%v", visibleB, err)
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err := authorizer.VisibleNamespaces(context.Background(), Principal{
		Issuer: "https://issuer.example/realms/cloudmesh-local", Subject: "subject-a",
	}); !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("mapping removal did not fail closed: %v", err)
	}
}

func TestDuplicateNamespaceEntriesRejectSource(t *testing.T) {
	badDocuments := []string{
		`version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-a, team-a]
    workloadNamespaces: []
`,
		`version: 1
entries:
  - issuer: "https://issuer.example/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a, team-a]
`,
	}
	for _, content := range badDocuments {
		path := writeMapping(t, content)
		provider := &FileMappingProvider{Path: path, ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
		if _, err := provider.Load(context.Background()); !errors.Is(err, ErrInvalidConfiguration) {
			t.Fatalf("duplicate namespace accepted: %v", err)
		}
	}
}

func TestMappingFileRejectsSymlinksAndUnsafePermissions(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.yaml")
	content := validMapping()
	if err := os.WriteFile(target, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(dir, "mapping.yaml")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	provider := &FileMappingProvider{Path: link, ConfiguredIssuer: "https://issuer.example/realms/cloudmesh-local"}
	if _, err := provider.Load(context.Background()); !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("symlink mapping accepted: %v", err)
	}

	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(link, []byte(content), 0666); err != nil {
		t.Fatal(err)
	}
	provider.Path = link
	if _, err := provider.Load(context.Background()); !errors.Is(err, ErrSourceUnavailable) {
		t.Fatalf("group/other-writable mapping accepted: %v", err)
	}
}
