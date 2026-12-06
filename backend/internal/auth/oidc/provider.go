package oidc

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	gooidc "github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"cloudmesh/backend/internal/config"
)

var ErrInvalidToken = errors.New("invalid OIDC ID token")

type Provider struct {
	issuer    string
	clientID  string
	verifier  *gooidc.IDTokenVerifier
	oauth     *oauth2.Config
	clockSkew time.Duration
}

type boundedKeySet struct {
	mu      sync.Mutex
	ctx     context.Context
	jwksURL string
	maxAge  time.Duration
	expires time.Time
	remote  gooidc.KeySet
}

func newBoundedKeySet(ctx context.Context, jwksURL string, maxAge time.Duration) *boundedKeySet {
	return &boundedKeySet{ctx: ctx, jwksURL: jwksURL, maxAge: maxAge, expires: time.Now().Add(-time.Second)}
}

func (k *boundedKeySet) VerifySignature(ctx context.Context, jwt string) ([]byte, error) {
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.remote == nil || !time.Now().Before(k.expires) {
		k.remote = gooidc.NewRemoteKeySet(k.ctx, k.jwksURL)
		k.expires = time.Now().Add(k.maxAge)
	}
	return k.remote.VerifySignature(ctx, jwt)
}

type Claims struct {
	Issuer          string      `json:"iss"`
	Subject         string      `json:"sub"`
	Audience        interface{} `json:"aud"`
	AuthorizedParty string      `json:"azp"`
	Nonce           string      `json:"nonce"`
	IssuedAt        int64       `json:"iat"`
	NotBefore       int64       `json:"nbf"`
}

func NewProvider(ctx context.Context, cfg config.Config) (*Provider, error) {
	provider, err := gooidc.NewProvider(ctx, cfg.OIDCIssuer)
	if err != nil {
		return nil, fmt.Errorf("OIDC discovery failed")
	}
	var metadata struct {
		JWKSURL string `json:"jwks_uri"`
	}
	if err := provider.Claims(&metadata); err != nil || metadata.JWKSURL == "" {
		return nil, fmt.Errorf("OIDC JWKS metadata is incomplete")
	}
	if provider.Endpoint().AuthURL == "" || provider.Endpoint().TokenURL == "" {
		return nil, fmt.Errorf("OIDC provider endpoints are incomplete")
	}

	oauthCfg := &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: cfg.OIDCClientSecret,
		RedirectURL:  cfg.OIDCCallbackURL,
		Endpoint:     oauth2.Endpoint{AuthURL: provider.Endpoint().AuthURL, TokenURL: provider.Endpoint().TokenURL, AuthStyle: oauth2.AuthStyleInHeader},
		Scopes:       []string{"openid"},
	}
	keySet := newBoundedKeySet(ctx, metadata.JWKSURL, cfg.JWKSCacheMaxAge)
	verifier := gooidc.NewVerifier(cfg.OIDCIssuer, keySet, &gooidc.Config{
		ClientID:             config.ClientID,
		SupportedSigningAlgs: cfg.OIDCAlgorithms,
		Now:                  func() time.Time { return time.Now().UTC().Add(-cfg.ClockSkew) },
	})
	return &Provider{issuer: cfg.OIDCIssuer, clientID: config.ClientID, verifier: verifier, oauth: oauthCfg, clockSkew: cfg.ClockSkew}, nil
}

func (p *Provider) AuthCodeURL(state, nonce, challenge string) string {
	return p.oauth.AuthCodeURL(state, oauth2.SetAuthURLParam("nonce", nonce), oauth2.SetAuthURLParam("code_challenge", challenge), oauth2.SetAuthURLParam("code_challenge_method", "S256"))
}

func (p *Provider) Exchange(ctx context.Context, code, nonce, verifier string) (string, Claims, error) {
	token, err := p.oauth.Exchange(ctx, code)
	if err != nil {
		return "", Claims{}, errors.New("OIDC code exchange failed")
	}
	raw, ok := token.Extra("id_token").(string)
	if !ok || raw == "" {
		return "", Claims{}, ErrInvalidToken
	}
	idToken, err := p.verifier.Verify(ctx, raw)
	if err != nil {
		return "", Claims{}, ErrInvalidToken
	}

	var claims Claims
	if err := idToken.Claims(&claims); err != nil {
		return "", Claims{}, ErrInvalidToken
	}
	if err := p.validateClaims(claims, nonce, idToken.Subject); err != nil {
		return "", Claims{}, err
	}
	return idToken.Subject, claims, nil
}

func (p *Provider) validateClaims(claims Claims, nonce, subject string) error {
	if claims.Issuer != p.issuer || claims.Subject == "" || subject == "" || claims.Subject != subject {
		return ErrInvalidToken
	}
	if claims.Nonce != nonce {
		return ErrInvalidToken
	}
	if claims.AuthorizedParty != "" && claims.AuthorizedParty != p.clientID {
		return ErrInvalidToken
	}
	if claims.IssuedAt != 0 && claims.IssuedAt > time.Now().UTC().Add(p.clockSkew).Unix() {
		return ErrInvalidToken
	}
	if claims.NotBefore != 0 && claims.NotBefore > time.Now().UTC().Add(p.clockSkew).Unix() {
		return ErrInvalidToken
	}
	if !audienceContains(claims.Audience, p.clientID) {
		return ErrInvalidToken
	}
	return nil
}

func audienceContains(audience interface{}, clientID string) bool {
	switch v := audience.(type) {
	case string:
		return v == clientID
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok && s == clientID {
				return true
			}
		}
	case []string:
		for _, item := range v {
			if strings.TrimSpace(item) == clientID {
				return true
			}
		}
	}
	return false
}
