package config

import (
	"testing"
	"time"
)

func validConfig() Config {
	return Config{Mode: "test", HTTPAddr: "127.0.0.1:8080", AppOrigin: "https://localhost:8443", OIDCIssuer: "https://localhost:8443/realms/cloudmesh-local", OIDCClientSecret: "placeholder", OIDCCallbackURL: "https://localhost:8443/auth/oidc/callback", OIDCPostLogoutURL: "https://localhost:8443/", OIDCAlgorithms: []string{"RS256"}, AuthorizationMappingFile: "/absolute/local/authorization-mapping.yaml", JWKSCacheMaxAge: time.Hour, SessionIdleTimeout: 15 * time.Minute, SessionAbsoluteTimeout: 8 * time.Hour, TransactionTTL: 5 * time.Minute, ClockSkew: 30 * time.Second, RequestTimeout: 10 * time.Second, ShutdownTimeout: 10 * time.Second}
}

func TestValidConfig(t *testing.T) {
	if err := validConfig().Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestRejectsUnsafeURLs(t *testing.T) {
	cfg := validConfig()
	cfg.OIDCIssuer = "http://keycloak.example/realms/cloudmesh-local"
	if err := cfg.Validate(); err == nil {
		t.Fatal("unsafe issuer accepted")
	}
	cfg = validConfig()
	cfg.OIDCCallbackURL = "https://example.com/auth/oidc/callback"
	if err := cfg.Validate(); err == nil {
		t.Fatal("non-local callback accepted")
	}
	cfg = validConfig()
	cfg.OIDCCallbackURL = "https://localhost:8443/callback"
	if err := cfg.Validate(); err == nil {
		t.Fatal("wrong callback path accepted")
	}
}

func TestRejectsLocalModeWithoutTLSFiles(t *testing.T) {
	cfg := validConfig()
	cfg.Mode = "local"
	if err := cfg.Validate(); err == nil {
		t.Fatal("local mode accepted without TLS certificate and key")
	}
}

func TestRejectsMissingSecretAndAlgorithms(t *testing.T) {
	cfg := validConfig()
	cfg.OIDCClientSecret = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("missing secret accepted")
	}
	cfg = validConfig()
	cfg.OIDCAlgorithms = nil
	if err := cfg.Validate(); err == nil {
		t.Fatal("missing algorithm allowlist accepted")
	}
	cfg = validConfig()
	cfg.OIDCAlgorithms = []string{"none"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("none algorithm accepted")
	}
}

func TestRejectsMissingOrRelativeAuthorizationMappingFile(t *testing.T) {
	cfg := validConfig()
	cfg.AuthorizationMappingFile = ""
	if err := cfg.Validate(); err == nil {
		t.Fatal("missing authorization mapping file accepted")
	}

	cfg = validConfig()
	cfg.AuthorizationMappingFile = "config/authorization-mapping.yaml"
	if err := cfg.Validate(); err == nil {
		t.Fatal("relative authorization mapping file accepted")
	}
}

func TestRejectsRelativeOIDCCABundlePath(t *testing.T) {
	cfg := validConfig()
	cfg.OIDCCAFile = "local-ca.pem"
	if err := cfg.Validate(); err == nil {
		t.Fatal("relative OIDC CA bundle path accepted")
	}
}
