package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	Realm             = "cloudmesh-local"
	ClientID          = "cloudmesh-bff-local"
	SessionCookieName = "__Host-cloudmesh_session"
)

type Config struct {
	Mode                     string
	HTTPAddr                 string
	HTTPSTLSCert             string
	HTTPSTLSKey              string
	AppOrigin                string
	KubeClusterID            string
	OIDCIssuer               string
	OIDCCAFile               string
	OIDCClientSecret         string
	OIDCCallbackURL          string
	OIDCPostLogoutURL        string
	OIDCAlgorithms           []string
	AuthorizationMappingFile string
	JWKSCacheMaxAge          time.Duration
	SessionIdleTimeout       time.Duration
	SessionAbsoluteTimeout   time.Duration
	TransactionTTL           time.Duration
	ClockSkew                time.Duration
	RequestTimeout           time.Duration
	ShutdownTimeout          time.Duration
	LogLevel                 string
}

func Load() (Config, error) {
	cfg := Config{
		Mode:                     envOr("CLOUDMESH_MODE", "local"),
		HTTPAddr:                 envOr("CLOUDMESH_HTTP_ADDR", "127.0.0.1:8080"),
		HTTPSTLSCert:             os.Getenv("CLOUDMESH_HTTPS_CERT"),
		HTTPSTLSKey:              os.Getenv("CLOUDMESH_HTTPS_KEY"),
		AppOrigin:                os.Getenv("CLOUDMESH_APP_ORIGIN"),
		KubeClusterID:            os.Getenv("CLOUDMESH_KUBE_CLUSTER_ID"),
		OIDCIssuer:               os.Getenv("CLOUDMESH_OIDC_ISSUER"),
		OIDCCAFile:               os.Getenv("CLOUDMESH_OIDC_CA_FILE"),
		OIDCClientSecret:         os.Getenv("CLOUDMESH_OIDC_CLIENT_SECRET"),
		OIDCCallbackURL:          os.Getenv("CLOUDMESH_OIDC_CALLBACK_URL"),
		OIDCPostLogoutURL:        os.Getenv("CLOUDMESH_OIDC_POST_LOGOUT_URL"),
		OIDCAlgorithms:           splitCSV(os.Getenv("CLOUDMESH_OIDC_ALGORITHMS")),
		AuthorizationMappingFile: os.Getenv("CLOUDMESH_AUTHORIZATION_MAPPING_FILE"),
		LogLevel:                 envOr("CLOUDMESH_LOG_LEVEL", "info"),
	}

	var err error
	if cfg.JWKSCacheMaxAge, err = durationEnv("CLOUDMESH_OIDC_JWKS_MAX_AGE", time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.SessionIdleTimeout, err = durationEnv("CLOUDMESH_SESSION_IDLE_TIMEOUT", 15*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.SessionAbsoluteTimeout, err = durationEnv("CLOUDMESH_SESSION_ABSOLUTE_TIMEOUT", 8*time.Hour); err != nil {
		return Config{}, err
	}
	if cfg.TransactionTTL, err = durationEnv("CLOUDMESH_TRANSACTION_TTL", 5*time.Minute); err != nil {
		return Config{}, err
	}
	if cfg.ClockSkew, err = durationEnv("CLOUDMESH_CLOCK_SKEW", 30*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.RequestTimeout, err = durationEnv("CLOUDMESH_REQUEST_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = durationEnv("CLOUDMESH_SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.Mode != "local" && c.Mode != "test" {
		return fmt.Errorf("unsupported CLOUDMESH_MODE")
	}
	if c.Mode == "local" {
		if c.HTTPSTLSCert == "" || c.HTTPSTLSKey == "" {
			return fmt.Errorf("HTTPS certificate and key are required in local mode")
		}
	}
	if c.HTTPAddr == "" {
		return fmt.Errorf("CLOUDMESH_HTTP_ADDR is required")
	}
	if c.AppOrigin == "" {
		return fmt.Errorf("CLOUDMESH_APP_ORIGIN is required")
	}
	if err := requireHTTPSLocalURL("CLOUDMESH_APP_ORIGIN", c.AppOrigin); err != nil {
		return err
	}
	if err := requireHTTPSLocalURL("CLOUDMESH_OIDC_ISSUER", c.OIDCIssuer); err != nil {
		return err
	}
	if c.OIDCCAFile != "" && (!filepath.IsAbs(c.OIDCCAFile) || filepath.Clean(c.OIDCCAFile) != c.OIDCCAFile) {
		return fmt.Errorf("CLOUDMESH_OIDC_CA_FILE must be a clean absolute path")
	}
	if c.OIDCClientSecret == "" {
		return fmt.Errorf("CLOUDMESH_OIDC_CLIENT_SECRET is required")
	}
	if err := requireHTTPSLocalURL("CLOUDMESH_OIDC_CALLBACK_URL", c.OIDCCallbackURL); err != nil {
		return err
	}
	callback, _ := url.Parse(c.OIDCCallbackURL)
	if callback.Path != "/auth/oidc/callback" {
		return fmt.Errorf("CLOUDMESH_OIDC_CALLBACK_URL must use /auth/oidc/callback")
	}
	if err := requireHTTPSLocalURL("CLOUDMESH_OIDC_POST_LOGOUT_URL", c.OIDCPostLogoutURL); err != nil {
		return err
	}
	postLogout, _ := url.Parse(c.OIDCPostLogoutURL)
	if postLogout.Path != "" && postLogout.Path != "/" {
		return fmt.Errorf("CLOUDMESH_OIDC_POST_LOGOUT_URL must point to the application root")
	}
	issuer, _ := url.Parse(c.OIDCIssuer)
	if issuer.Path != "/realms/"+Realm {
		return fmt.Errorf("CLOUDMESH_OIDC_ISSUER must use realm cloudmesh-local")
	}
	if len(c.OIDCAlgorithms) == 0 {
		return fmt.Errorf("CLOUDMESH_OIDC_ALGORITHMS is required")
	}
	if c.AuthorizationMappingFile == "" {
		return fmt.Errorf("CLOUDMESH_AUTHORIZATION_MAPPING_FILE is required")
	}
	if !filepath.IsAbs(c.AuthorizationMappingFile) || filepath.Clean(c.AuthorizationMappingFile) != c.AuthorizationMappingFile {
		return fmt.Errorf("CLOUDMESH_AUTHORIZATION_MAPPING_FILE must be a clean absolute path")
	}
	for _, alg := range c.OIDCAlgorithms {
		if alg == "" || strings.EqualFold(alg, "none") {
			return fmt.Errorf("unsafe OIDC signing algorithm configuration")
		}
	}
	if c.JWKSCacheMaxAge <= 0 || c.JWKSCacheMaxAge > 24*time.Hour {
		return fmt.Errorf("invalid JWKS cache limit")
	}
	if c.SessionIdleTimeout <= 0 || c.SessionIdleTimeout >= c.SessionAbsoluteTimeout {
		return fmt.Errorf("invalid session timeout configuration")
	}
	if c.SessionAbsoluteTimeout <= 0 {
		return fmt.Errorf("invalid absolute session timeout")
	}
	if c.TransactionTTL <= 0 {
		return fmt.Errorf("invalid login transaction TTL")
	}
	if c.ClockSkew < 0 {
		return fmt.Errorf("invalid clock skew")
	}
	if c.RequestTimeout <= 0 || c.ShutdownTimeout <= 0 {
		return fmt.Errorf("invalid request or shutdown timeout")
	}
	return nil
}

func requireHTTPSLocalURL(name, raw string) error {
	if raw == "" {
		return fmt.Errorf("%s is required", name)
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("%s must be an HTTPS URL", name)
	}
	if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%s must not contain credentials, query, or fragment", name)
	}
	host := u.Hostname()
	if host != "localhost" && host != "127.0.0.1" && host != "::1" {
		return fmt.Errorf("%s must use HTTPS localhost", name)
	}
	if strings.Contains(u.Path, "..") {
		return fmt.Errorf("%s contains an unsafe path", name)
	}
	return nil
}

func durationEnv(name string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(name)
	if raw == "" {
		return fallback, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a duration", name)
	}
	return d, nil
}

func splitCSV(raw string) []string {
	var out []string
	for _, item := range strings.Split(raw, ",") {
		if item = strings.TrimSpace(item); item != "" {
			out = append(out, item)
		}
	}
	return out
}

func envOr(name, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}
