package authz

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"regexp"

	"gopkg.in/yaml.v3"
)

var (
	ErrAuthorizationDenied   = errors.New("authorization denied")
	ErrMissingMapping        = errors.New("missing namespace mapping")
	ErrUnauthorizedNamespace = errors.New("unauthorized namespace")
	ErrMissingWorkloadGrant  = errors.New("missing workload grant")
	ErrInvalidConfiguration  = errors.New("invalid authorization configuration")
	ErrSourceUnavailable     = errors.New("authorization source unavailable")
)

var namespaceNamePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type Entry struct {
	Issuer             string
	Subject            string
	VisibleNamespaces  []string
	WorkloadNamespaces []string
}

type Mapping struct{ Entries []Entry }

type MappingProvider interface {
	Load(ctx context.Context) (Mapping, error)
}

type Authorizer interface {
	VisibleNamespaces(ctx context.Context, principal Principal) ([]string, error)
	AuthorizeWorkloadRequest(ctx context.Context, principal Principal, namespace string) error
}

type mappingDocument struct {
	Version *int                    `yaml:"version"`
	Entries *[]mappingEntryDocument `yaml:"entries"`
}

type mappingEntryDocument struct {
	Issuer             *string   `yaml:"issuer"`
	Subject            *string   `yaml:"subject"`
	VisibleNamespaces  *[]string `yaml:"visibleNamespaces"`
	WorkloadNamespaces *[]string `yaml:"workloadNamespaces"`
}

type FileMappingProvider struct {
	Path             string
	ConfiguredIssuer string
}

func (p *FileMappingProvider) Load(ctx context.Context) (Mapping, error) {
	select {
	case <-ctx.Done():
		return Mapping{}, ErrSourceUnavailable
	default:
	}
	if p == nil || p.Path == "" {
		return Mapping{}, ErrSourceUnavailable
	}
	info, err := os.Lstat(p.Path)
	if err != nil {
		return Mapping{}, ErrSourceUnavailable
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return Mapping{}, ErrSourceUnavailable
	}
	if info.Mode().Perm()&0o077 != 0 {
		return Mapping{}, ErrSourceUnavailable
	}
	data, err := os.ReadFile(p.Path)
	if err != nil {
		return Mapping{}, ErrSourceUnavailable
	}

	var document mappingDocument
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(&document); err != nil {
		return Mapping{}, ErrInvalidConfiguration
	}
	var extra interface{}
	if err := decoder.Decode(&extra); err != io.EOF {
		return Mapping{}, ErrInvalidConfiguration
	}
	if document.Version == nil || *document.Version != 1 {
		return Mapping{}, ErrInvalidConfiguration
	}
	if document.Entries == nil {
		return Mapping{}, ErrInvalidConfiguration
	}

	seen := make(map[string]struct{})
	entries := make([]Entry, 0, len(*document.Entries))
	for _, raw := range *document.Entries {
		if raw.Issuer == nil || raw.Subject == nil || raw.VisibleNamespaces == nil || raw.WorkloadNamespaces == nil {
			return Mapping{}, ErrInvalidConfiguration
		}
		issuer, subject := *raw.Issuer, *raw.Subject
		if issuer == "" || subject == "" || issuer != p.ConfiguredIssuer {
			return Mapping{}, ErrInvalidConfiguration
		}
		key := issuer + "\x00" + subject
		if _, exists := seen[key]; exists {
			return Mapping{}, ErrInvalidConfiguration
		}
		seen[key] = struct{}{}

		visible, err := validateNamespaceSet(*raw.VisibleNamespaces)
		if err != nil {
			return Mapping{}, ErrInvalidConfiguration
		}
		workload, err := validateNamespaceSet(*raw.WorkloadNamespaces)
		if err != nil {
			return Mapping{}, ErrInvalidConfiguration
		}
		entries = append(entries, Entry{Issuer: issuer, Subject: subject, VisibleNamespaces: visible, WorkloadNamespaces: workload})
	}
	return Mapping{Entries: entries}, nil
}

func validateNamespaceSet(values []string) ([]string, error) {
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" || len(value) > 63 || !namespaceNamePattern.MatchString(value) {
			return nil, ErrInvalidConfiguration
		}
		if _, exists := seen[value]; exists {
			return nil, ErrInvalidConfiguration
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	return out, nil
}

type ConcreteAuthorizer struct{ Provider MappingProvider }

func (a *ConcreteAuthorizer) load(ctx context.Context, principal Principal) (Entry, bool, error) {
	if !principal.Valid() {
		return Entry{}, false, ErrAuthorizationDenied
	}
	mapping, err := a.Provider.Load(ctx)
	if err != nil {
		if errors.Is(err, ErrInvalidConfiguration) || errors.Is(err, ErrSourceUnavailable) {
			return Entry{}, false, err
		}
		return Entry{}, false, ErrSourceUnavailable
	}
	for _, entry := range mapping.Entries {
		if entry.Issuer == principal.Issuer && entry.Subject == principal.Subject {
			return entry, true, nil
		}
	}
	return Entry{}, false, nil
}

func (a *ConcreteAuthorizer) VisibleNamespaces(ctx context.Context, principal Principal) ([]string, error) {
	entry, found, err := a.load(ctx, principal)
	if err != nil {
		return nil, err
	}
	if !found {
		return []string{}, nil
	}
	return append([]string(nil), entry.VisibleNamespaces...), nil
}

func (a *ConcreteAuthorizer) AuthorizeWorkloadRequest(ctx context.Context, principal Principal, namespace string) error {
	entry, found, err := a.load(ctx, principal)
	if err != nil {
		return err
	}
	if !found {
		return ErrAuthorizationDenied
	}
	if !containsNamespace(entry.VisibleNamespaces, namespace) {
		return ErrUnauthorizedNamespace
	}
	if !containsNamespace(entry.WorkloadNamespaces, namespace) {
		return ErrMissingWorkloadGrant
	}
	return nil
}

func containsNamespace(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
