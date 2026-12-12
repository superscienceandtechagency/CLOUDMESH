package oidc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"cloudmesh/backend/internal/config"
)

func TestAudienceContains(t *testing.T) {
	if !audienceContains("cloudmesh-bff-local", "cloudmesh-bff-local") {
		t.Fatal("string audience rejected")
	}
	if !audienceContains([]interface{}{"other", "cloudmesh-bff-local"}, "cloudmesh-bff-local") {
		t.Fatal("array audience rejected")
	}
	if audienceContains([]interface{}{"other"}, "cloudmesh-bff-local") {
		t.Fatal("unexpected audience accepted")
	}
}

func TestPKCEChallengeDeterministic(t *testing.T) {
	if PKCEChallenge("challenge-verifier") != PKCEChallenge("challenge-verifier") {
		t.Fatal("PKCE challenge not deterministic")
	}
}

func TestValidateClaimsRejectsSecurityFailures(t *testing.T) {
	p := &Provider{issuer: "https://issuer.example/realms/cloudmesh-local", clientID: "cloudmesh-bff-local"}
	issuedAt := time.Now().Add(-time.Minute).Unix()
	futureIssuedAt := int64(4102444800)
	base := Claims{
		Issuer:   "https://issuer.example/realms/cloudmesh-local",
		Subject:  "subject-a",
		Audience: "cloudmesh-bff-local",
		Nonce:    "nonce-a",
		IssuedAt: &issuedAt,
	}
	tests := []struct {
		name    string
		claims  Claims
		nonce   string
		subject string
	}{
		{"wrong issuer", Claims{Issuer: "https://other.example/realms/cloudmesh-local", Subject: "subject-a", Audience: "cloudmesh-bff-local", Nonce: "nonce-a", IssuedAt: &issuedAt}, "nonce-a", "subject-a"},
		{"wrong subject", Claims{Issuer: base.Issuer, Subject: "subject-b", Audience: "cloudmesh-bff-local", Nonce: "nonce-a", IssuedAt: &issuedAt}, "nonce-a", "subject-a"},
		{"missing subject", Claims{Issuer: base.Issuer, Audience: "cloudmesh-bff-local", Nonce: "nonce-a", IssuedAt: &issuedAt}, "nonce-a", "subject-a"},
		{"wrong audience", Claims{Issuer: base.Issuer, Subject: "subject-a", Audience: "other-client", Nonce: "nonce-a", IssuedAt: &issuedAt}, "nonce-a", "subject-a"},
		{"wrong nonce", base, "nonce-b", "subject-a"},
		{"wrong authorized party", Claims{Issuer: base.Issuer, Subject: "subject-a", Audience: "cloudmesh-bff-local", AuthorizedParty: "other-client", Nonce: "nonce-a", IssuedAt: &issuedAt}, "nonce-a", "subject-a"},
		{"future issued at", Claims{Issuer: base.Issuer, Subject: "subject-a", Audience: "cloudmesh-bff-local", Nonce: "nonce-a", IssuedAt: &futureIssuedAt}, "nonce-a", "subject-a"},
		{"future not before", Claims{Issuer: base.Issuer, Subject: "subject-a", Audience: "cloudmesh-bff-local", Nonce: "nonce-a", IssuedAt: &issuedAt, NotBefore: 4102444800}, "nonce-a", "subject-a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := p.validateClaims(tt.claims, tt.nonce, tt.subject); !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("security claim accepted: %v", err)
			}
		})
	}
}

func TestValidateClaimsRequiresIssuedAtAndAuthorizedPartyForMultipleAudiences(t *testing.T) {
	p := &Provider{issuer: "https://issuer.example/realms/cloudmesh-local", clientID: "cloudmesh-bff-local"}
	issuedAt := time.Now().Add(-time.Minute).Unix()
	base := Claims{
		Issuer:   p.issuer,
		Subject:  "subject-a",
		Audience: "cloudmesh-bff-local",
		Nonce:    "nonce-a",
		IssuedAt: &issuedAt,
	}
	tests := []struct {
		name   string
		claims Claims
		want   error
	}{
		{"missing issued-at", Claims{Issuer: base.Issuer, Subject: base.Subject, Audience: base.Audience, Nonce: base.Nonce}, ErrInvalidToken},
		{"multiple audiences without authorized party", Claims{Issuer: base.Issuer, Subject: base.Subject, Audience: []interface{}{"cloudmesh-bff-local", "other-client"}, Nonce: base.Nonce, IssuedAt: &issuedAt}, ErrInvalidToken},
		{"single audience without authorized party", base, nil},
		{"multiple audiences with matching authorized party", Claims{Issuer: base.Issuer, Subject: base.Subject, Audience: []interface{}{"cloudmesh-bff-local", "other-client"}, AuthorizedParty: p.clientID, Nonce: base.Nonce, IssuedAt: &issuedAt}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := p.validateClaims(tt.claims, "nonce-a", "subject-a")
			if !errors.Is(err, tt.want) {
				t.Fatalf("validateClaims() error = %v, want %v", err, tt.want)
			}
		})
	}
}

type rejectingKeySet struct{}

func (rejectingKeySet) VerifySignature(context.Context, string) ([]byte, error) {
	return nil, errors.New("invalid signature")
}

func TestExchangeRejectsInvalidSignature(t *testing.T) {
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access","token_type":"Bearer","id_token":"header.payload.signature"}`))
	}))
	defer tokenServer.Close()

	p := &Provider{
		issuer:   "https://issuer.example/realms/cloudmesh-local",
		clientID: "cloudmesh-bff-local",
		oauth: &oauth2.Config{
			ClientID:    "cloudmesh-bff-local",
			Endpoint:    oauth2.Endpoint{TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInHeader},
			RedirectURL: "https://localhost:8443/auth/oidc/callback",
		},
		verifier: gooidc.NewVerifier("https://issuer.example/realms/cloudmesh-local", rejectingKeySet{}, &gooidc.Config{ClientID: "cloudmesh-bff-local"}),
	}
	_, _, err := p.Exchange(context.Background(), "code", "nonce", "verifier")
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("invalid signature accepted: %v", err)
	}
}

func TestExchangeSendsStoredPKCEVerifier(t *testing.T) {
	const expectedVerifier = "stored-transaction-verifier"
	rawToken := unsignedTestIDToken(t, map[string]any{
		"iss":   "https://issuer.example/realms/cloudmesh-local",
		"sub":   "subject-a",
		"aud":   "cloudmesh-bff-local",
		"nonce": "nonce-a",
		"exp":   time.Now().Add(time.Hour).Unix(),
		"iat":   time.Now().Add(-time.Minute).Unix(),
	})
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil || r.Form.Get("code_verifier") != expectedVerifier {
			http.Error(w, "invalid PKCE verifier", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access","token_type":"Bearer","id_token":"` + rawToken + `"}`))
	}))
	defer tokenServer.Close()

	p := &Provider{
		issuer:   "https://issuer.example/realms/cloudmesh-local",
		clientID: "cloudmesh-bff-local",
		oauth: &oauth2.Config{
			ClientID:    "cloudmesh-bff-local",
			Endpoint:    oauth2.Endpoint{TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInHeader},
			RedirectURL: "https://localhost:8443/auth/oidc/callback",
		},
		verifier: gooidc.NewVerifier("https://issuer.example/realms/cloudmesh-local", acceptingKeySet{}, &gooidc.Config{
			ClientID: "cloudmesh-bff-local",
		}),
	}
	subject, _, err := p.Exchange(context.Background(), "authorization-code", "nonce-a", expectedVerifier)
	if err != nil {
		t.Fatalf("exchange with the transaction verifier failed: %v", err)
	}
	if subject != "subject-a" {
		t.Fatal("exchange returned an unexpected subject")
	}
}

func TestExchangeRejectsMissingPKCEVerifierBeforeTokenRequest(t *testing.T) {
	requests := 0
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer tokenServer.Close()

	p := &Provider{oauth: &oauth2.Config{
		ClientID: "cloudmesh-bff-local",
		Endpoint: oauth2.Endpoint{TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInHeader},
	}}
	if _, _, err := p.Exchange(context.Background(), "authorization-code", "nonce-a", ""); err == nil {
		t.Fatal("exchange accepted a missing PKCE verifier")
	}
	if requests != 0 {
		t.Fatal("exchange contacted the token endpoint without a PKCE verifier")
	}
}

func TestExchangeSendsWrongPKCEVerifierForTokenEndpointRejection(t *testing.T) {
	const suppliedVerifier = "wrong-transaction-verifier"
	receivedVerifier := ""
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err == nil {
			receivedVerifier = r.Form.Get("code_verifier")
		}
		http.Error(w, "invalid PKCE verifier", http.StatusBadRequest)
	}))
	defer tokenServer.Close()

	p := &Provider{oauth: &oauth2.Config{
		ClientID: "cloudmesh-bff-local",
		Endpoint: oauth2.Endpoint{TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInHeader},
	}}
	if _, _, err := p.Exchange(context.Background(), "authorization-code", "nonce-a", suppliedVerifier); err == nil {
		t.Fatal("token endpoint rejection was ignored")
	}
	if receivedVerifier != suppliedVerifier {
		t.Fatal("exchange did not send the supplied transaction verifier")
	}
}

func TestAuthCodeURLUsesPKCES256(t *testing.T) {
	p := &Provider{oauth: &oauth2.Config{
		ClientID: "cloudmesh-bff-local",
		Endpoint: oauth2.Endpoint{
			AuthURL: "https://issuer.example/realms/cloudmesh-local/protocol/openid-connect/auth",
		},
		RedirectURL: "https://localhost:8443/auth/oidc/callback",
	}}
	raw := p.AuthCodeURL("state", "nonce", "challenge")
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	if u.Query().Get("code_challenge_method") != "S256" {
		t.Fatalf("PKCE method = %q", u.Query().Get("code_challenge_method"))
	}
	if u.Query().Get("code_challenge") != "challenge" {
		t.Fatalf("PKCE challenge = %q", u.Query().Get("code_challenge"))
	}
}

type acceptingKeySet struct{}

func (acceptingKeySet) VerifySignature(_ context.Context, jwt string) ([]byte, error) {
	parts := strings.Split(jwt, ".")
	if len(parts) != 3 {
		return nil, errors.New("invalid test token")
	}
	return base64.RawURLEncoding.DecodeString(parts[1])
}

func unsignedTestIDToken(t *testing.T, claims map[string]any) string {
	t.Helper()
	header, err := json.Marshal(map[string]any{"alg": "RS256", "kid": "test"})
	if err != nil {
		t.Fatal(err)
	}
	payload, err := json.Marshal(claims)
	if err != nil {
		t.Fatal(err)
	}
	return base64.RawURLEncoding.EncodeToString(header) + "." +
		base64.RawURLEncoding.EncodeToString(payload) + "." +
		base64.RawURLEncoding.EncodeToString([]byte("signature"))
}

func TestExchangeRejectsExpiredIDToken(t *testing.T) {
	rawToken := unsignedTestIDToken(t, map[string]any{
		"iss":   "https://issuer.example/realms/cloudmesh-local",
		"sub":   "subject-a",
		"aud":   "cloudmesh-bff-local",
		"azp":   "cloudmesh-bff-local",
		"nonce": "nonce",
		"exp":   time.Now().Add(-time.Hour).Unix(),
		"iat":   time.Now().Add(-2 * time.Hour).Unix(),
	})
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access","token_type":"Bearer","id_token":"` + rawToken + `"}`))
	}))
	defer tokenServer.Close()

	p := &Provider{
		issuer:   "https://issuer.example/realms/cloudmesh-local",
		clientID: "cloudmesh-bff-local",
		oauth: &oauth2.Config{
			ClientID:    "cloudmesh-bff-local",
			Endpoint:    oauth2.Endpoint{TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInHeader},
			RedirectURL: "https://localhost:8443/auth/oidc/callback",
		},
		verifier: gooidc.NewVerifier("https://issuer.example/realms/cloudmesh-local", acceptingKeySet{}, &gooidc.Config{
			ClientID: "cloudmesh-bff-local",
			Now:      func() time.Time { return time.Now().UTC() },
		}),
	}
	_, _, err := p.Exchange(context.Background(), "code", "nonce", "verifier")
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("expired ID token accepted: %v", err)
	}
}

func TestExchangeRejectsMalformedIssuedAt(t *testing.T) {
	rawToken := unsignedTestIDToken(t, map[string]any{
		"iss":   "https://issuer.example/realms/cloudmesh-local",
		"sub":   "subject-a",
		"aud":   "cloudmesh-bff-local",
		"nonce": "nonce",
		"exp":   time.Now().Add(time.Hour).Unix(),
		"iat":   "not-a-timestamp",
	})
	tokenServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"access","token_type":"Bearer","id_token":"` + rawToken + `"}`))
	}))
	defer tokenServer.Close()

	p := &Provider{
		issuer:   "https://issuer.example/realms/cloudmesh-local",
		clientID: "cloudmesh-bff-local",
		oauth: &oauth2.Config{
			ClientID: "cloudmesh-bff-local",
			Endpoint: oauth2.Endpoint{TokenURL: tokenServer.URL, AuthStyle: oauth2.AuthStyleInHeader},
		},
		verifier: gooidc.NewVerifier("https://issuer.example/realms/cloudmesh-local", acceptingKeySet{}, &gooidc.Config{
			ClientID: "cloudmesh-bff-local",
		}),
	}
	if _, _, err := p.Exchange(context.Background(), "code", "nonce", "transaction-verifier"); !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("malformed issued-at claim was accepted: %v", err)
	}
}

func TestNewProviderDiscoveryFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "discovery unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	_, err := NewProvider(context.Background(), config.Config{
		OIDCIssuer: server.URL,
	})
	if err == nil {
		t.Fatal("provider discovery failure accepted")
	}
}

func TestNewProviderUsesConfiguredCABundleForDiscoveryAndTokenExchange(t *testing.T) {
	var issuer string
	tokenRequests := 0
	receivedVerifier := ""
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/realms/cloudmesh-local/.well-known/openid-configuration":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]string{
				"issuer":                 issuer,
				"authorization_endpoint": serverURL(r) + "/auth",
				"token_endpoint":         serverURL(r) + "/token",
				"jwks_uri":               serverURL(r) + "/keys",
			})
		case "/token":
			tokenRequests++
			if err := r.ParseForm(); err == nil {
				receivedVerifier = r.Form.Get("code_verifier")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"access_token":"access","token_type":"Bearer"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	issuer = server.URL + "/realms/cloudmesh-local"

	caPath := filepath.Join(t.TempDir(), "local-ca.pem")
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: server.Certificate().Raw})
	if err := os.WriteFile(caPath, certPEM, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CLOUDMESH_MODE", "test")
	t.Setenv("CLOUDMESH_HTTP_ADDR", "127.0.0.1:8080")
	t.Setenv("CLOUDMESH_APP_ORIGIN", "https://localhost:8443")
	t.Setenv("CLOUDMESH_OIDC_ISSUER", issuer)
	t.Setenv("CLOUDMESH_OIDC_CLIENT_SECRET", "test-client-secret")
	t.Setenv("CLOUDMESH_OIDC_CALLBACK_URL", "https://localhost:8443/auth/oidc/callback")
	t.Setenv("CLOUDMESH_OIDC_POST_LOGOUT_URL", "https://localhost:8443/")
	t.Setenv("CLOUDMESH_OIDC_ALGORITHMS", "RS256")
	t.Setenv("CLOUDMESH_AUTHORIZATION_MAPPING_FILE", filepath.Join(t.TempDir(), "mapping.yaml"))
	t.Setenv("CLOUDMESH_OIDC_CA_FILE", caPath)

	cfg, err := config.Load()
	if err != nil {
		t.Fatal(err)
	}
	provider, err := NewProvider(context.Background(), cfg)
	if err != nil {
		t.Fatalf("provider discovery with the configured CA bundle failed: %v", err)
	}
	_, _, err = provider.Exchange(context.Background(), "authorization-code", "nonce", "transaction-verifier")
	if !errors.Is(err, ErrInvalidToken) {
		t.Fatalf("token endpoint response did not reach ID-token validation: %v", err)
	}
	if tokenRequests != 1 || receivedVerifier != "transaction-verifier" {
		t.Fatal("token exchange did not use the verified local TLS connection and expected request")
	}
}

func serverURL(r *http.Request) string {
	return "https://" + r.Host
}
