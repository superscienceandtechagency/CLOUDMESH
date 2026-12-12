package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"cloudmesh/backend/internal/auth/oidc"
	sessionpkg "cloudmesh/backend/internal/auth/session"
	"cloudmesh/backend/internal/authz"
	"cloudmesh/backend/internal/config"
	k8spkg "cloudmesh/backend/internal/k8s"
	"cloudmesh/backend/internal/logging"
)

type fakeProvider struct{}

func (fakeProvider) AuthCodeURL(state, nonce, challenge string) string {
	return "https://localhost:8443/realms/cloudmesh-local/protocol/openid-connect/auth"
}
func (fakeProvider) Exchange(ctx context.Context, code, nonce, verifier string) (string, oidc.Claims, error) {
	return "subject-1", oidc.Claims{Issuer: "https://localhost:8443/realms/cloudmesh-local", Subject: "subject-1", Audience: "cloudmesh-bff-local", Nonce: nonce}, nil
}

type failingFakeProvider struct{}

func (failingFakeProvider) AuthCodeURL(state, nonce, challenge string) string {
	return "https://localhost:8443/realms/cloudmesh-local/protocol/openid-connect/auth"
}

func (failingFakeProvider) Exchange(ctx context.Context, code, nonce, verifier string) (string, oidc.Claims, error) {
	return "", oidc.Claims{}, oidc.ErrInvalidToken
}

type recordingProvider struct {
	challenges map[string]string
	nonces     map[string]string
	verifiers  []string
	usedNonces []string
}

func (p *recordingProvider) AuthCodeURL(state, nonce, challenge string) string {
	if p.challenges == nil {
		p.challenges = make(map[string]string)
		p.nonces = make(map[string]string)
	}
	p.challenges[state] = challenge
	p.nonces[state] = nonce
	query := url.Values{"state": {state}, "code_challenge": {challenge}}
	return "https://localhost:8443/realms/cloudmesh-local/protocol/openid-connect/auth?" + query.Encode()
}

func (p *recordingProvider) Exchange(_ context.Context, _ string, nonce, verifier string) (string, oidc.Claims, error) {
	p.verifiers = append(p.verifiers, verifier)
	p.usedNonces = append(p.usedNonces, nonce)
	return "subject-1", oidc.Claims{Issuer: "https://localhost:8443/realms/cloudmesh-local", Subject: "subject-1", Audience: "cloudmesh-bff-local", Nonce: nonce}, nil
}

type fakeAdapter struct {
	namespaceCalls             int
	podCalls                   int
	deploymentCalls            int
	serviceCalls               int
	namespaces                 []k8spkg.NamespaceSummary
	pods                       []k8spkg.PodSummary
	deployments                []k8spkg.DeploymentSummary
	services                   []k8spkg.ServiceSummary
	nextPodContinuation        string
	nextDeploymentContinuation string
	nextServiceContinuation    string
	podNamespaces              []string
	podLimits                  []int
	podContinuations           []string
	namespacePages             map[string]k8spkg.NamespacePage
	namespacePageErrors        map[string]error
	namespaceLimits            []int
	namespaceContinuations     []string
	err                        error
}

func (f *fakeAdapter) ListNamespacePage(_ context.Context, limit int, continuation string) (k8spkg.NamespacePage, error) {
	f.namespaceCalls++
	f.namespaceLimits = append(f.namespaceLimits, limit)
	f.namespaceContinuations = append(f.namespaceContinuations, continuation)
	if err, ok := f.namespacePageErrors[continuation]; ok {
		return k8spkg.NamespacePage{}, err
	}
	if page, ok := f.namespacePages[continuation]; ok {
		return page, nil
	}
	return k8spkg.NamespacePage{Items: f.namespaces}, f.err
}

func (f *fakeAdapter) ListPods(_ context.Context, namespace string, limit int, continuation string) (k8spkg.PodPage, error) {
	f.podCalls++
	f.podNamespaces = append(f.podNamespaces, namespace)
	f.podLimits = append(f.podLimits, limit)
	f.podContinuations = append(f.podContinuations, continuation)
	return k8spkg.PodPage{Items: f.pods, NextContinuation: f.nextPodContinuation}, f.err
}

func (f *fakeAdapter) ListDeployments(context.Context, string, int, string) (k8spkg.DeploymentPage, error) {
	f.deploymentCalls++
	return k8spkg.DeploymentPage{Items: f.deployments, NextContinuation: f.nextDeploymentContinuation}, f.err
}

func (f *fakeAdapter) ListServices(context.Context, string, int, string) (k8spkg.ServicePage, error) {
	f.serviceCalls++
	return k8spkg.ServicePage{Items: f.services, NextContinuation: f.nextServiceContinuation}, f.err
}

func testServer(t *testing.T) *Server {
	server, _ := testServerWithAdapter(t, &fakeAdapter{namespaces: []k8spkg.NamespaceSummary{{Name: "team-a"}, {Name: "team-b"}}}, "")
	return server
}

func testServerWithAdapter(t *testing.T, adapter *fakeAdapter, mappingOverride string) (*Server, *fakeAdapter) {
	cfg := config.Config{Mode: "test", HTTPAddr: "127.0.0.1:8080", AppOrigin: "https://localhost:8443", KubeClusterID: "test-cluster", OIDCIssuer: "https://localhost:8443/realms/cloudmesh-local", OIDCClientSecret: "placeholder", OIDCCallbackURL: "https://localhost:8443/auth/oidc/callback", OIDCPostLogoutURL: "https://localhost:8443/", OIDCAlgorithms: []string{"RS256"}, JWKSCacheMaxAge: time.Hour, SessionIdleTimeout: 15 * time.Minute, SessionAbsoluteTimeout: 8 * time.Hour, TransactionTTL: 5 * time.Minute, ClockSkew: 30 * time.Second, RequestTimeout: 10 * time.Second, ShutdownTimeout: 10 * time.Second}
	sessions := sessionpkg.NewStore(cfg.SessionIdleTimeout, cfg.SessionAbsoluteTimeout, cfg.OIDCIssuer)
	transactions := oidc.NewTransactionStore(cfg.TransactionTTL)
	mappingPath := filepath.Join(t.TempDir(), "authorization-mapping.yaml")
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces:
      - team-a
    workloadNamespaces:
      - team-a
`
	if mappingOverride != "" {
		mapping = mappingOverride
	}
	if err := os.WriteFile(mappingPath, []byte(mapping), 0600); err != nil {
		t.Fatal(err)
	}
	if adapter == nil {
		adapter = &fakeAdapter{}
	}
	mappingProvider := &authz.FileMappingProvider{Path: mappingPath, ConfiguredIssuer: cfg.OIDCIssuer}
	authorizer := &authz.ConcreteAuthorizer{Provider: mappingProvider}
	server := New(cfg, fakeProvider{}, sessions, transactions, logging.New("error"), AuthorizationDependencies{Authorizer: authorizer, Adapter: adapter})
	return server, adapter
}

func TestBearerOnlyRejected(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	req.Header.Set("Authorization", "Bearer token-value")
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", resp.Code)
	}
	if resp.Header().Get("Content-Type") != "application/problem+json" {
		t.Fatal("wrong error content type")
	}
}

func TestMissingSessionRejected(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("got %d", resp.Code)
	}
}

func TestUnmappedPrincipalReturnsEmptyWithoutAdapterCall(t *testing.T) {
	s, adapter := testServerWithAdapter(t, &fakeAdapter{namespaces: []k8spkg.NamespaceSummary{{Name: "team-a"}}}, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-2"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if adapter.namespaceCalls != 0 {
		t.Fatalf("adapter called %d times for unmapped principal", adapter.namespaceCalls)
	}
	if !strings.Contains(resp.Body.String(), `"items":[]`) {
		t.Fatalf("expected empty collection, got %s", resp.Body.String())
	}
}

func TestValidCookieAccess(t *testing.T) {
	s := testServer(t)
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"name":"team-a"`) {
		t.Fatal("authorized namespace missing")
	}
	if strings.Contains(resp.Body.String(), `"name":"team-b"`) {
		t.Fatal("unassigned namespace exposed")
	}
}

func TestAuthorizedDeploymentAndServiceCollectionsUseExplicitDTOs(t *testing.T) {
	adapter := &fakeAdapter{
		deployments: []k8spkg.DeploymentSummary{{
			Name: "deployment-a", Namespace: "team-a", DesiredReplicas: 3, ReadyReplicas: 2, AvailableReplicas: 2, UpdatedReplicas: 3,
		}},
		services: []k8spkg.ServiceSummary{{
			Name: "service-a", Namespace: "team-a", Type: "NodePort",
			Ports: []k8spkg.ServicePortSummary{{Name: "web", Port: 80, Protocol: "TCP"}},
		}},
	}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		target string
		fields []string
	}{
		{"/api/namespaces/team-a/deployments", []string{`"name":"deployment-a"`, `"namespace":"team-a"`, `"desiredReplicas":3`, `"readyReplicas":2`, `"availableReplicas":2`, `"updatedReplicas":3`}},
		{"/api/namespaces/team-a/services", []string{`"name":"service-a"`, `"namespace":"team-a"`, `"type":"NodePort"`, `"name":"web"`, `"port":80`, `"protocol":"TCP"`}},
	}
	for _, test := range tests {
		req := httptest.NewRequest(http.MethodGet, test.target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusOK {
			t.Fatalf("%s got %d body=%s", test.target, resp.Code, resp.Body.String())
		}
		for _, field := range test.fields {
			if !strings.Contains(resp.Body.String(), field) {
				t.Fatalf("%s missing %s: %s", test.target, field, resp.Body.String())
			}
		}
	}
	if adapter.deploymentCalls != 1 {
		t.Fatalf("deployment adapter calls = %d", adapter.deploymentCalls)
	}
	if adapter.serviceCalls != 1 {
		t.Fatalf("service adapter calls = %d", adapter.serviceCalls)
	}
}

func TestDeploymentAndServiceCursorsCannotCrossResources(t *testing.T) {
	adapter := &fakeAdapter{
		deployments:                []k8spkg.DeploymentSummary{{Name: "deployment-a", Namespace: "team-a"}},
		services:                   []k8spkg.ServiceSummary{{Name: "service-a", Namespace: "team-a", Type: "ClusterIP"}},
		pods:                       []k8spkg.PodSummary{{Name: "pod-a", Namespace: "team-a", Phase: "Running"}},
		nextDeploymentContinuation: "deployment-next",
		nextServiceContinuation:    "service-next",
		nextPodContinuation:        "pod-next",
	}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}

	deploymentResp := httptest.NewRecorder()
	deploymentReq := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/deployments", nil)
	deploymentReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(deploymentResp, deploymentReq)
	if deploymentResp.Code != http.StatusOK {
		t.Fatalf("deployment first page got %d", deploymentResp.Code)
	}
	var deploymentPage map[string]any
	if err := json.Unmarshal(deploymentResp.Body.Bytes(), &deploymentPage); err != nil {
		t.Fatal(err)
	}
	deploymentToken, ok := deploymentPage["nextPageToken"].(string)
	if !ok {
		t.Fatal("deployment cursor missing")
	}

	deploymentNextResp := httptest.NewRecorder()
	deploymentNextReq := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/deployments?pageToken="+deploymentToken, nil)
	deploymentNextReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(deploymentNextResp, deploymentNextReq)
	if deploymentNextResp.Code != http.StatusOK {
		t.Fatalf("deployment subsequent page got %d", deploymentNextResp.Code)
	}

	serviceResp := httptest.NewRecorder()
	serviceReq := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/services?pageToken="+deploymentToken, nil)
	serviceReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(serviceResp, serviceReq)
	if serviceResp.Code != http.StatusBadRequest {
		t.Fatalf("deployment cursor accepted by services: %d", serviceResp.Code)
	}
	if !strings.Contains(serviceResp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("wrong cross-resource cursor error: %s", serviceResp.Body.String())
	}

	serviceResp = httptest.NewRecorder()
	serviceReq = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/services", nil)
	serviceReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(serviceResp, serviceReq)
	var servicePage map[string]any
	if err := json.Unmarshal(serviceResp.Body.Bytes(), &servicePage); err != nil {
		t.Fatal(err)
	}
	serviceToken, ok := servicePage["nextPageToken"].(string)
	if !ok {
		t.Fatal("service cursor missing")
	}

	serviceNextResp := httptest.NewRecorder()
	serviceNextReq := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/services?pageToken="+serviceToken, nil)
	serviceNextReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(serviceNextResp, serviceNextReq)
	if serviceNextResp.Code != http.StatusOK {
		t.Fatalf("service subsequent page got %d", serviceNextResp.Code)
	}

	deploymentResp = httptest.NewRecorder()
	deploymentReq = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/deployments?pageToken="+serviceToken, nil)
	deploymentReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(deploymentResp, deploymentReq)
	if deploymentResp.Code != http.StatusBadRequest {
		t.Fatalf("service cursor accepted by deployments: %d", deploymentResp.Code)
	}

	podResp := httptest.NewRecorder()
	podReq := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	podReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	s.Handler().ServeHTTP(podResp, podReq)
	var podPage map[string]any
	if err := json.Unmarshal(podResp.Body.Bytes(), &podPage); err != nil {
		t.Fatal(err)
	}
	podToken, ok := podPage["nextPageToken"].(string)
	if !ok {
		t.Fatal("pod cursor missing")
	}
	for _, target := range []string{
		"/api/namespaces/team-a/deployments?pageToken=" + podToken,
		"/api/namespaces/team-a/services?pageToken=" + podToken,
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusBadRequest {
			t.Fatalf("pod cursor accepted by %s: %d", target, resp.Code)
		}
	}
}

func TestDeploymentAndServiceAuthorizationDenialsStopAdapters(t *testing.T) {
	adapter := &fakeAdapter{}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{
		"/api/namespaces/team-b/deployments",
		"/api/namespaces/team-b/services",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusForbidden {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
		if !strings.Contains(resp.Body.String(), `"code":"authorization-denied"`) {
			t.Fatalf("%s wrong problem code: %s", target, resp.Body.String())
		}
	}
	if adapter.deploymentCalls != 0 || adapter.serviceCalls != 0 {
		t.Fatalf("adapters called after denial: deployments=%d services=%d", adapter.deploymentCalls, adapter.serviceCalls)
	}
}

func TestDeploymentAndServiceMappingFailureStopsAdapters(t *testing.T) {
	s, adapter := testServerWithAdapter(t, &fakeAdapter{}, "version: 1\nentries: [")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{
		"/api/namespaces/team-a/deployments",
		"/api/namespaces/team-a/services",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
		if !strings.Contains(resp.Body.String(), `"code":"authorization-source-unavailable"`) {
			t.Fatalf("%s wrong problem code: %s", target, resp.Body.String())
		}
	}
	if adapter.deploymentCalls != 0 || adapter.serviceCalls != 0 {
		t.Fatalf("adapters called after mapping failure: deployments=%d services=%d", adapter.deploymentCalls, adapter.serviceCalls)
	}
}

func TestDeploymentAndServiceInvalidPaginationStopsAdapters(t *testing.T) {
	s, adapter := testServerWithAdapter(t, &fakeAdapter{}, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	targets := []string{
		"/api/namespaces/team-a/deployments?limit=201",
		"/api/namespaces/team-a/services?limit=0",
		"/api/namespaces/team-a/deployments?pageToken=invalid",
		"/api/namespaces/team-a/services?unknown=value",
	}
	for _, target := range targets {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusBadRequest {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
	}
	if adapter.deploymentCalls != 0 || adapter.serviceCalls != 0 {
		t.Fatalf("invalid pagination called adapters: deployments=%d services=%d", adapter.deploymentCalls, adapter.serviceCalls)
	}
}

func TestDeploymentAndServiceKubernetesForbiddenRemainDistinct(t *testing.T) {
	adapter := &fakeAdapter{err: &k8spkg.AdapterError{Kind: k8spkg.PermissionDenied, Err: errors.New("forbidden")}}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{
		"/api/namespaces/team-a/deployments",
		"/api/namespaces/team-a/services",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusForbidden {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
		if !strings.Contains(resp.Body.String(), `"code":"kubernetes-permission-denied"`) {
			t.Fatalf("%s wrong problem code: %s", target, resp.Body.String())
		}
	}
}

func TestAuthorizedPodCollectionUsesExplicitDTO(t *testing.T) {
	adapter := &fakeAdapter{pods: []k8spkg.PodSummary{{
		Name: "pod-a", Namespace: "team-a", Phase: "Running", ReadyContainers: 1, TotalContainers: 2,
	}}}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if adapter.podCalls != 1 {
		t.Fatalf("pod adapter calls = %d", adapter.podCalls)
	}
	for _, field := range []string{`"name":"pod-a"`, `"namespace":"team-a"`, `"phase":"Running"`, `"readyContainers":1`, `"totalContainers":2`} {
		if !strings.Contains(resp.Body.String(), field) {
			t.Fatalf("missing DTO field %s: %s", field, resp.Body.String())
		}
	}
}

func TestUnauthorizedPodNamespaceDoesNotCallAdapter(t *testing.T) {
	adapter := &fakeAdapter{pods: []k8spkg.PodSummary{{Name: "pod-a", Namespace: "team-b"}}}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-b/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"authorization-denied"`) {
		t.Fatalf("wrong problem code: %s", resp.Body.String())
	}
	if adapter.podCalls != 0 {
		t.Fatalf("pod adapter called %d times for unauthorized namespace", adapter.podCalls)
	}
}

func TestPodPaginationBindsNamespaceLimitAndPrincipal(t *testing.T) {
	adapter := &fakeAdapter{
		pods:                []k8spkg.PodSummary{{Name: "pod-a", Namespace: "team-a", Phase: "Running"}},
		nextPodContinuation: "kubernetes-continuation-secret",
	}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("first page got %d body=%s", resp.Code, resp.Body.String())
	}
	var first map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	token, ok := first["nextPageToken"].(string)
	if !ok || len(token) != 43 {
		t.Fatalf("missing opaque 43-character cursor: %#v", first)
	}
	if strings.Contains(resp.Body.String(), "kubernetes-continuation-secret") {
		t.Fatal("raw Kubernetes continuation token exposed")
	}

	req = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25&pageToken="+token, nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("second page got %d body=%s", resp.Code, resp.Body.String())
	}
	if adapter.podCalls != 2 {
		t.Fatalf("pod adapter calls = %d", adapter.podCalls)
	}
	if adapter.podContinuations[0] != "" || adapter.podContinuations[1] != "kubernetes-continuation-secret" {
		t.Fatalf("unexpected Pod continuations: %#v", adapter.podContinuations)
	}
	if adapter.podLimits[0] != 25 || adapter.podLimits[1] != 25 {
		t.Fatalf("unexpected Pod limits: %#v", adapter.podLimits)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=50&pageToken="+token, nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest {
		t.Fatalf("limit mismatch got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("wrong cursor error: %s", resp.Body.String())
	}
}

func TestPodInvalidLimitAndInvalidCursor(t *testing.T) {
	s, adapter := testServerWithAdapter(t, &fakeAdapter{}, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{
		"/api/namespaces/team-a/pods?limit=201",
		"/api/namespaces/team-a/pods?limit=0",
		"/api/namespaces/team-a/pods?pageToken=invalid",
		"/api/namespaces/team-a/pods?pageToken=" + strings.Repeat("A", 43),
		"/api/namespaces/team-a/pods?unknown=value",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusBadRequest {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
	}
	if adapter.podCalls != 0 {
		t.Fatalf("invalid requests called adapter %d times", adapter.podCalls)
	}
}

func TestPodEmptyCollectionIsSuccessful(t *testing.T) {
	s, _ := testServerWithAdapter(t, &fakeAdapter{pods: []k8spkg.PodSummary{}}, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"items":[]`) {
		t.Fatalf("expected empty collection: %s", resp.Body.String())
	}
}

func TestPodKubernetesForbiddenIsDistinct(t *testing.T) {
	adapter := &fakeAdapter{err: &k8spkg.AdapterError{Kind: k8spkg.PermissionDenied, Err: errors.New("forbidden")}}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"kubernetes-permission-denied"`) {
		t.Fatalf("wrong problem code: %s", resp.Body.String())
	}
}

func TestPodMappingFailureDoesNotCallAdapter(t *testing.T) {
	s, adapter := testServerWithAdapter(t, &fakeAdapter{}, "version: 1\nentries: [")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"authorization-source-unavailable"`) {
		t.Fatalf("wrong problem code: %s", resp.Body.String())
	}
	if adapter.podCalls != 0 {
		t.Fatalf("pod adapter called %d times after mapping failure", adapter.podCalls)
	}
}

func TestCursorStoreExpiration(t *testing.T) {
	store := newCursorStore(time.Millisecond)
	token, err := store.Create(context.Background(), cursorRecord{Resource: "pods"})
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(5 * time.Millisecond)
	if _, ok := store.Resolve(token); ok {
		t.Fatal("expired cursor remained resolvable")
	}
}

func TestMappingFailureDoesNotCallAdapter(t *testing.T) {
	s, adapter := testServerWithAdapter(t, &fakeAdapter{namespaces: []k8spkg.NamespaceSummary{{Name: "team-a"}}}, "version: 1\nentries: [")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"authorization-source-unavailable"`) {
		t.Fatalf("wrong problem code: %s", resp.Body.String())
	}
	if adapter.namespaceCalls != 0 {
		t.Fatalf("adapter called %d times after mapping failure", adapter.namespaceCalls)
	}
}

func TestKubernetesForbiddenIsDistinctFromAuthorization(t *testing.T) {
	adapter := &fakeAdapter{err: &k8spkg.AdapterError{Kind: k8spkg.PermissionDenied, Err: errors.New("forbidden")}}
	s, _ := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"code":"kubernetes-permission-denied"`) {
		t.Fatalf("wrong problem code: %s", resp.Body.String())
	}
}

func TestLogoutCSRF(t *testing.T) {
	s := testServer(t)
	id, csrf, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	req.Header.Set("Origin", s.cfg.AppOrigin)
	req.Header.Set("X-CSRF-Token", csrf)
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("valid logout got %d", resp.Code)
	}
	if _, err := s.sessions.Resolve(context.Background(), id); err == nil {
		t.Fatal("logout did not revoke")
	}

	fresh, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-2"})
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: fresh})
	req.Header.Set("Origin", s.cfg.AppOrigin)
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("missing CSRF got %d", resp.Code)
	}
}

func TestInvalidOriginRejected(t *testing.T) {
	s := testServer(t)
	id, csrf, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	req.Header.Set("Origin", "https://evil.example")
	req.Header.Set("X-CSRF-Token", csrf)
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("got %d", resp.Code)
	}
}

func TestLoginAndCallbackCreateSecureSession(t *testing.T) {
	s := testServer(t)
	s.cfg.SessionAbsoluteTimeout = 90 * time.Minute
	provider := &recordingProvider{}
	s.provider = provider

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	loginResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(loginResp, loginReq)
	if loginResp.Code != http.StatusFound {
		t.Fatalf("login got %d", loginResp.Code)
	}
	if loginResp.Header().Get("Location") == "" {
		t.Fatal("login did not redirect")
	}
	loginURL, err := url.Parse(loginResp.Header().Get("Location"))
	if err != nil {
		t.Fatal(err)
	}
	state := loginURL.Query().Get("state")
	challenge := loginURL.Query().Get("code_challenge")
	if state == "" || challenge == "" {
		t.Fatal("login redirect omitted the transaction state or PKCE challenge")
	}
	var loginCookie *http.Cookie
	for _, c := range loginResp.Result().Cookies() {
		if c.Name == preAuthCookieName {
			loginCookie = c
		}
	}
	if loginCookie == nil {
		t.Fatal("pre-auth cookie missing")
	}
	if !loginCookie.Secure || !loginCookie.HttpOnly || loginCookie.Path != "/" {
		t.Fatal("pre-auth cookie attributes unsafe")
	}

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/oidc/callback?state="+url.QueryEscape(state)+"&code=test-code", nil)
	callbackReq.AddCookie(loginCookie)
	callbackResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(callbackResp, callbackReq)
	if callbackResp.Code != http.StatusFound {
		t.Fatalf("callback got %d", callbackResp.Code)
	}
	var sessionCookie *http.Cookie
	for _, c := range callbackResp.Result().Cookies() {
		if c.Name == config.SessionCookieName {
			sessionCookie = c
		}
	}
	if sessionCookie == nil {
		t.Fatal("session cookie missing")
	}
	if !sessionCookie.Secure || !sessionCookie.HttpOnly || sessionCookie.Path != "/" || sessionCookie.Domain != "" {
		t.Fatal("session cookie attributes unsafe")
	}
	if sessionCookie.SameSite != http.SameSiteLaxMode {
		t.Fatal("session cookie SameSite not Lax")
	}
	if sessionCookie.MaxAge != int(s.cfg.SessionAbsoluteTimeout.Seconds()) {
		t.Fatalf("session cookie MaxAge = %d, want %d", sessionCookie.MaxAge, int(s.cfg.SessionAbsoluteTimeout.Seconds()))
	}
	if len(provider.verifiers) != 1 || oidc.PKCEChallenge(provider.verifiers[0]) != challenge {
		t.Fatal("callback did not use the verifier bound to its login transaction")
	}

	if provider.usedNonces[0] != provider.nonces[state] {
		t.Fatal("callback did not use the nonce bound to its login transaction")
	}
	if strings.Contains(loginResp.Header().Get("Location"), provider.verifiers[0]) || sessionCookie.Value == provider.verifiers[0] {
		t.Fatal("PKCE verifier was exposed to the browser")
	}
}

func TestKubernetesNotFoundAndRateLimitUseStableProblemDetails(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"not-found", &k8spkg.AdapterError{Kind: k8spkg.NotFound, Err: errors.New("missing")}, http.StatusNotFound, "not-found"},
		{"rate-limited", &k8spkg.AdapterError{Kind: k8spkg.RateLimited, Err: errors.New("slow down")}, http.StatusTooManyRequests, "rate-limited"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			adapter := &fakeAdapter{err: test.err}
			s, _ := testServerWithAdapter(t, adapter, "")
			id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
			if err != nil {
				t.Fatal(err)
			}
			req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
			req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
			resp := httptest.NewRecorder()
			s.Handler().ServeHTTP(resp, req)
			if resp.Code != test.wantStatus || !strings.Contains(resp.Body.String(), `"code":"`+test.wantCode+`"`) {
				t.Fatalf("got %d body=%s, want status %d and code %q", resp.Code, resp.Body.String(), test.wantStatus, test.wantCode)
			}
		})
	}
}

func TestConcurrentLoginTransactionsKeepPKCEVerifiersSeparate(t *testing.T) {
	s := testServer(t)
	provider := &recordingProvider{}
	s.provider = provider
	type login struct {
		state     string
		challenge string
		cookie    *http.Cookie
	}
	logins := make([]login, 0, 2)
	for range 2 {
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, httptest.NewRequest(http.MethodGet, "/auth/login", nil))
		if resp.Code != http.StatusFound {
			t.Fatalf("login got %d", resp.Code)
		}
		location, err := url.Parse(resp.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		var cookie *http.Cookie
		for _, candidate := range resp.Result().Cookies() {
			if candidate.Name == preAuthCookieName {
				cookie = candidate
			}
		}
		if cookie == nil {
			t.Fatal("pre-auth cookie missing")
		}
		logins = append(logins, login{
			state:     location.Query().Get("state"),
			challenge: location.Query().Get("code_challenge"),
			cookie:    cookie,
		})
	}
	if logins[0].state == logins[1].state || logins[0].challenge == logins[1].challenge {
		t.Fatal("separate login transactions reused state or PKCE challenge")
	}

	for _, current := range logins {
		req := httptest.NewRequest(http.MethodGet, "/auth/oidc/callback?state="+url.QueryEscape(current.state)+"&code=test-code", nil)
		req.AddCookie(current.cookie)
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusFound {
			t.Fatalf("callback got %d body=%s", resp.Code, resp.Body.String())
		}
	}
	if len(provider.verifiers) != len(logins) {
		t.Fatalf("got %d token exchanges for %d login transactions", len(provider.verifiers), len(logins))
	}
	for i, current := range logins {
		if oidc.PKCEChallenge(provider.verifiers[i]) != current.challenge {
			t.Fatalf("login transaction %d used another transaction's PKCE verifier", i+1)
		}
	}
}

func TestCrossSessionCSRFRejected(t *testing.T) {
	s := testServer(t)
	id1, csrf1, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	id2, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-2"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id2})
	req.Header.Set("Origin", s.cfg.AppOrigin)
	req.Header.Set("X-CSRF-Token", csrf1)
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden {
		t.Fatalf("cross-session CSRF got %d", resp.Code)
	}
	if _, err := s.sessions.Resolve(context.Background(), id1); err != nil {
		t.Fatal("unrelated session changed")
	}
}

func TestCorrelationAndNoRedirect(t *testing.T) {
	s := testServer(t)
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces", nil)
	req.Header.Set("X-Correlation-ID", "correlation-1")
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Header().Get("X-Correlation-ID") != "correlation-1" {
		t.Fatal("correlation missing")
	}
	if resp.Header().Get("Location") != "" {
		t.Fatal("API redirected")
	}
}

func TestSharedNamespaceRequiresIndependentWorkloadGrant(t *testing.T) {
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a]
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-b"
    visibleNamespaces: [team-a]
    workloadNamespaces: []
`
	adapter := &fakeAdapter{pods: []k8spkg.PodSummary{{Name: "pod-a", Namespace: "team-a", Phase: "Running"}}}
	s, adapter := testServerWithAdapter(t, adapter, mapping)

	idA, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-a"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: idA})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("shared namespace workload grant denied: %d body=%s", resp.Code, resp.Body.String())
	}

	idB, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-b"})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{
		"/api/namespaces/team-a/pods",
		"/api/namespaces/team-a/deployments",
		"/api/namespaces/team-a/services",
	} {
		req = httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: idB})
		resp = httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusForbidden {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
	}
	if adapter.podCalls != 1 || adapter.deploymentCalls != 0 || adapter.serviceCalls != 0 {
		t.Fatalf("shared namespace inheritance occurred: pods=%d deployments=%d services=%d", adapter.podCalls, adapter.deploymentCalls, adapter.serviceCalls)
	}
}

func TestWorkloadCursorCannotCrossPrincipalsOrSessions(t *testing.T) {
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-a"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a]
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-b"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a]
`
	adapter := &fakeAdapter{
		pods:                []k8spkg.PodSummary{{Name: "pod-a", Namespace: "team-a", Phase: "Running"}},
		nextPodContinuation: "kubernetes-continuation",
	}
	s, _ := testServerWithAdapter(t, adapter, mapping)

	idA, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-a"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: idA})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	var first map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	token, ok := first["nextPageToken"].(string)
	if !ok {
		t.Fatal("pod cursor missing")
	}

	idB, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-b"})
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25&pageToken="+token, nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: idB})
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest || !strings.Contains(resp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("cross-principal cursor accepted: %d body=%s", resp.Code, resp.Body.String())
	}

	idA2, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-a"})
	if err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25&pageToken="+token, nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: idA2})
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest || !strings.Contains(resp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("cross-session cursor accepted: %d body=%s", resp.Code, resp.Body.String())
	}
}

func TestMappingRemovalPreventsWorkloadContinuation(t *testing.T) {
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces: [team-a]
    workloadNamespaces: [team-a]
`
	adapter := &fakeAdapter{
		pods:                []k8spkg.PodSummary{{Name: "pod-a", Namespace: "team-a", Phase: "Running"}},
		nextPodContinuation: "kubernetes-continuation",
	}
	s, adapter := testServerWithAdapter(t, adapter, mapping)
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	var first map[string]any
	if err := json.Unmarshal(resp.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	token, ok := first["nextPageToken"].(string)
	if !ok {
		t.Fatal("pod cursor missing")
	}

	concrete, ok := s.authorizer.(*authz.ConcreteAuthorizer)
	if !ok {
		t.Fatal("test server authorizer is not concrete")
	}
	provider, ok := concrete.Provider.(*authz.FileMappingProvider)
	if !ok {
		t.Fatal("mapping provider is not file provider")
	}
	if err := os.WriteFile(provider.Path, []byte(`version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces: [team-a]
    workloadNamespaces: []
`), 0600); err != nil {
		t.Fatal(err)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods?limit=25&pageToken="+token, nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusForbidden || !strings.Contains(resp.Body.String(), `"code":"authorization-denied"`) {
		t.Fatalf("revoked continuation succeeded: %d body=%s", resp.Code, resp.Body.String())
	}
	if adapter.podCalls != 1 {
		t.Fatalf("revoked continuation called adapter: pod calls=%d", adapter.podCalls)
	}

	if err := os.Remove(provider.Path); err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/api/namespaces/team-a/pods", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp = httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable || !strings.Contains(resp.Body.String(), `"code":"authorization-source-unavailable"`) {
		t.Fatalf("mapping removal did not fail closed: %d body=%s", resp.Code, resp.Body.String())
	}
	if adapter.podCalls != 1 {
		t.Fatalf("removed mapping called adapter: pod calls=%d", adapter.podCalls)
	}
}

func TestNamespacePaginationReturnsContinuationAndNextPage(t *testing.T) {
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces: [team-a, team-b]
    workloadNamespaces: [team-a, team-b]
`
	s, adapter := testServerWithAdapter(t, &fakeAdapter{namespaces: []k8spkg.NamespaceSummary{{Name: "team-a"}, {Name: "team-b"}}}, mapping)
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	type namespacePage struct {
		Items         []struct{ Name string } `json:"items"`
		NextPageToken string                  `json:"nextPageToken"`
	}

	firstReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1", nil)
	firstReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	firstResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(firstResp, firstReq)
	if firstResp.Code != http.StatusOK {
		t.Fatalf("first namespace page got %d body=%s", firstResp.Code, firstResp.Body.String())
	}
	var first namespacePage
	if err := json.Unmarshal(firstResp.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Items[0].Name != "team-a" || len(first.NextPageToken) != 43 {
		t.Fatalf("unexpected first namespace page: %+v", first)
	}
	if strings.Contains(firstResp.Body.String(), "kubernetes") || strings.Contains(firstResp.Body.String(), "team-b") {
		t.Fatal("namespace response exposed cursor state or the next item")
	}

	secondReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1&pageToken="+url.QueryEscape(first.NextPageToken), nil)
	secondReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	secondResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(secondResp, secondReq)
	if secondResp.Code != http.StatusOK {
		t.Fatalf("second namespace page got %d body=%s", secondResp.Code, secondResp.Body.String())
	}
	var second namespacePage
	if err := json.Unmarshal(secondResp.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].Name != "team-b" || second.NextPageToken != "" {
		t.Fatalf("unexpected second namespace page: %+v", second)
	}
	if adapter.namespaceCalls != 2 {
		t.Fatalf("namespace adapter calls = %d, want 2", adapter.namespaceCalls)
	}
}

func TestNamespacePaginationFiltersAcrossKubernetesPages(t *testing.T) {
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces: [team-a, team-b]
    workloadNamespaces: [team-a, team-b]
`
	adapter := &fakeAdapter{
		namespacePages: map[string]k8spkg.NamespacePage{
			"":                {Items: []k8spkg.NamespaceSummary{{Name: "hidden-a"}, {Name: "team-a"}}, NextContinuation: "upstream-page-1"},
			"upstream-page-1": {Items: []k8spkg.NamespaceSummary{{Name: "hidden-b"}, {Name: "team-b"}}, NextContinuation: "upstream-page-2"},
			"upstream-page-2": {Items: []k8spkg.NamespaceSummary{{Name: "hidden-c"}}},
		},
	}
	s, adapter := testServerWithAdapter(t, adapter, mapping)
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	firstReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1", nil)
	firstReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	firstResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(firstResp, firstReq)
	if firstResp.Code != http.StatusOK {
		t.Fatalf("first page got %d body=%s", firstResp.Code, firstResp.Body.String())
	}
	var first struct {
		Items         []struct{ Name string } `json:"items"`
		NextPageToken string                  `json:"nextPageToken"`
	}
	if err := json.Unmarshal(firstResp.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if len(first.Items) != 1 || first.Items[0].Name != "team-a" || first.NextPageToken == "" {
		t.Fatalf("unexpected first page: %+v", first)
	}
	if adapter.namespaceContinuations[0] != "" || adapter.namespaceContinuations[1] != "upstream-page-1" {
		t.Fatalf("upstream namespace continuation order = %#v", adapter.namespaceContinuations)
	}
	if strings.Contains(firstResp.Body.String(), "hidden") || strings.Contains(firstResp.Body.String(), "upstream-page") {
		t.Fatal("hidden namespace or Kubernetes continuation was disclosed")
	}

	secondReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1&pageToken="+url.QueryEscape(first.NextPageToken), nil)
	secondReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	secondResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(secondResp, secondReq)
	if secondResp.Code != http.StatusOK {
		t.Fatalf("second page got %d body=%s", secondResp.Code, secondResp.Body.String())
	}
	var second struct {
		Items []struct{ Name string } `json:"items"`
	}
	if err := json.Unmarshal(secondResp.Body.Bytes(), &second); err != nil {
		t.Fatal(err)
	}
	if len(second.Items) != 1 || second.Items[0].Name != "team-b" {
		t.Fatalf("unexpected second page: %+v", second)
	}
	if adapter.namespaceContinuations[2] != "upstream-page-1" {
		t.Fatalf("cursor resumed from a raw next-page token: %#v", adapter.namespaceContinuations)
	}
}

func TestNamespaceCursorRejectsCrossPrincipalAndVisibilityChanges(t *testing.T) {
	mapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces: [team-a, team-b]
    workloadNamespaces: [team-a, team-b]
`
	s, adapter := testServerWithAdapter(t, &fakeAdapter{namespaces: []k8spkg.NamespaceSummary{{Name: "team-a"}, {Name: "team-b"}}}, mapping)
	firstID, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	firstReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1", nil)
	firstReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: firstID})
	firstResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(firstResp, firstReq)
	var first struct {
		NextPageToken string `json:"nextPageToken"`
	}
	if err := json.Unmarshal(firstResp.Body.Bytes(), &first); err != nil {
		t.Fatal(err)
	}
	if firstResp.Code != http.StatusOK || first.NextPageToken == "" {
		t.Fatalf("first page did not issue a continuation: %d body=%s", firstResp.Code, firstResp.Body.String())
	}
	callsAfterFirstPage := adapter.namespaceCalls

	secondID, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-2"})
	if err != nil {
		t.Fatal(err)
	}
	crossPrincipalReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1&pageToken="+url.QueryEscape(first.NextPageToken), nil)
	crossPrincipalReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: secondID})
	crossPrincipalResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(crossPrincipalResp, crossPrincipalReq)
	if crossPrincipalResp.Code != http.StatusBadRequest || !strings.Contains(crossPrincipalResp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("cross-principal cursor got %d body=%s", crossPrincipalResp.Code, crossPrincipalResp.Body.String())
	}
	if adapter.namespaceCalls != callsAfterFirstPage {
		t.Fatal("cross-principal cursor invoked the Kubernetes adapter")
	}

	provider := s.authorizer.(*authz.ConcreteAuthorizer).Provider.(*authz.FileMappingProvider)
	updatedMapping := `version: 1
entries:
  - issuer: "https://localhost:8443/realms/cloudmesh-local"
    subject: "subject-1"
    visibleNamespaces:
      - team-b
    workloadNamespaces:
      - team-b
`
	if err := os.WriteFile(provider.Path, []byte(updatedMapping), 0600); err != nil {
		t.Fatal(err)
	}
	changedScopeReq := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1&pageToken="+url.QueryEscape(first.NextPageToken), nil)
	changedScopeReq.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: firstID})
	changedScopeResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(changedScopeResp, changedScopeReq)
	if changedScopeResp.Code != http.StatusBadRequest || !strings.Contains(changedScopeResp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("cursor after visibility change got %d body=%s", changedScopeResp.Code, changedScopeResp.Body.String())
	}
	if adapter.namespaceCalls != callsAfterFirstPage {
		t.Fatal("cursor with a changed visibility scope invoked the Kubernetes adapter")
	}
}

func TestNamespacePaginationUpstreamContinuationFailureIsNotEmptySuccess(t *testing.T) {
	adapter := &fakeAdapter{
		namespacePages: map[string]k8spkg.NamespacePage{
			"": {Items: []k8spkg.NamespaceSummary{{Name: "team-a"}}, NextContinuation: "upstream-continuation"},
		},
		namespacePageErrors: map[string]error{
			"upstream-continuation": &k8spkg.AdapterError{Kind: k8spkg.Unavailable, Err: errors.New("sensitive upstream detail")},
		},
	}
	s, adapter := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable || !strings.Contains(resp.Body.String(), `"code":"cluster-unavailable"`) {
		t.Fatalf("upstream continuation failure got %d body=%s", resp.Code, resp.Body.String())
	}
	if strings.Contains(resp.Body.String(), "sensitive upstream detail") {
		t.Fatal("upstream diagnostic leaked in namespace pagination error")
	}
	if adapter.namespaceCalls != 2 {
		t.Fatalf("namespace adapter calls = %d, want initial and continuation requests", adapter.namespaceCalls)
	}
}

func TestExpiredKubernetesNamespaceContinuationReturnsInvalidPageToken(t *testing.T) {
	adapter := &fakeAdapter{
		namespacePages: map[string]k8spkg.NamespacePage{
			"": {Items: []k8spkg.NamespaceSummary{{Name: "team-a"}}, NextContinuation: "expired-upstream-continuation"},
		},
		namespacePageErrors: map[string]error{
			"expired-upstream-continuation": &k8spkg.AdapterError{Kind: k8spkg.InvalidPageToken, Err: errors.New("expired")},
		},
	}
	s, adapter := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/api/namespaces?limit=1", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusBadRequest || !strings.Contains(resp.Body.String(), `"code":"invalid-page-token"`) {
		t.Fatalf("expired upstream continuation got %d body=%s", resp.Code, resp.Body.String())
	}
	if adapter.namespaceCalls != 2 {
		t.Fatalf("namespace adapter calls = %d, want initial and continuation requests", adapter.namespaceCalls)
	}
}
func TestCSRFEndpointCacheHeaders(t *testing.T) {
	s := testServer(t)
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("CSRF endpoint got %d body=%s", resp.Code, resp.Body.String())
	}
	if got := resp.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", got)
	}
	if got := resp.Header().Get("Pragma"); got != "no-cache" {
		t.Fatalf("Pragma = %q, want no-cache", got)
	}
	if got := resp.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestCallbackReplayAndMalformedParameters(t *testing.T) {
	s, _ := testServerWithAdapter(t, &fakeAdapter{}, "")
	tx, err := s.transactions.Create(context.Background(), s.cfg.AppOrigin, "login-binding")
	if err != nil {
		t.Fatal(err)
	}

	for _, target := range []string{
		"/auth/oidc/callback",
		"/auth/oidc/callback?state=" + tx.State,
		"/auth/oidc/callback?code=test-code",
		"/auth/oidc/callback?state=" + tx.State + "&state=duplicate&code=test-code",
		"/auth/oidc/callback?state=" + tx.State + "&code=test-code&code=duplicate",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: preAuthCookieName, Value: "login-binding"})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusBadRequest {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/auth/oidc/callback?state="+tx.State+"&code=test-code", nil)
	req.AddCookie(&http.Cookie{Name: preAuthCookieName, Value: "login-binding"})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusFound {
		t.Fatalf("first callback got %d body=%s", resp.Code, resp.Body.String())
	}

	replayReq := httptest.NewRequest(http.MethodGet, "/auth/oidc/callback?state="+tx.State+"&code=test-code", nil)
	replayReq.AddCookie(&http.Cookie{Name: preAuthCookieName, Value: "login-binding"})
	replayResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(replayResp, replayReq)
	if replayResp.Code != http.StatusBadRequest {
		t.Fatalf("replayed callback got %d body=%s", replayResp.Code, replayResp.Body.String())
	}
	if s.sessions.Len() != 1 {
		t.Fatalf("callback replay changed session count: %d", s.sessions.Len())
	}
}

func TestCallbackProviderFailureCreatesNoSession(t *testing.T) {
	s, _ := testServerWithAdapter(t, &fakeAdapter{}, "")
	s.provider = failingFakeProvider{}
	tx, err := s.transactions.Create(context.Background(), s.cfg.AppOrigin, "login-binding")
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/auth/oidc/callback?state="+tx.State+"&code=test-code", nil)
	req.AddCookie(&http.Cookie{Name: preAuthCookieName, Value: "login-binding"})
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusUnauthorized {
		t.Fatalf("provider failure got %d body=%s", resp.Code, resp.Body.String())
	}
	if s.sessions.Len() != 0 {
		t.Fatalf("provider failure created %d sessions", s.sessions.Len())
	}
}

func TestReadyFailsWhenDependenciesAreUnavailable(t *testing.T) {
	cfg := config.Config{Mode: "test", HTTPAddr: "127.0.0.1:8080", AppOrigin: "https://localhost:8443", OIDCIssuer: "https://localhost:8443/realms/cloudmesh-local"}
	sessions := sessionpkg.NewStore(time.Hour, 8*time.Hour, cfg.OIDCIssuer)
	transactions := oidc.NewTransactionStore(time.Minute)
	s := New(cfg, fakeProvider{}, sessions, transactions, logging.New("error"))
	req := httptest.NewRequest(http.MethodGet, "/health/ready", nil)
	resp := httptest.NewRecorder()
	s.Handler().ServeHTTP(resp, req)
	if resp.Code != http.StatusServiceUnavailable {
		t.Fatalf("readiness got %d body=%s", resp.Code, resp.Body.String())
	}
	if !strings.Contains(resp.Body.String(), `"status":"not_ready"`) {
		t.Fatalf("unexpected readiness body: %s", resp.Body.String())
	}
}

func TestFourRoutesReportKubernetesUpstreamFailure(t *testing.T) {
	adapter := &fakeAdapter{err: &k8spkg.AdapterError{Kind: k8spkg.Unavailable, Err: errors.New("cluster unavailable")}}
	s, adapter := testServerWithAdapter(t, adapter, "")
	id, _, err := s.sessions.Create(context.Background(), sessionpkg.Principal{Issuer: s.cfg.OIDCIssuer, Subject: "subject-1"})
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{
		"/api/namespaces",
		"/api/namespaces/team-a/pods",
		"/api/namespaces/team-a/deployments",
		"/api/namespaces/team-a/services",
	} {
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.AddCookie(&http.Cookie{Name: config.SessionCookieName, Value: id})
		resp := httptest.NewRecorder()
		s.Handler().ServeHTTP(resp, req)
		if resp.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s got %d body=%s", target, resp.Code, resp.Body.String())
		}
		if !strings.Contains(resp.Body.String(), `"code":"cluster-unavailable"`) {
			t.Fatalf("%s wrong Problem Details: %s", target, resp.Body.String())
		}
	}
	if adapter.namespaceCalls != 1 || adapter.podCalls != 1 || adapter.deploymentCalls != 1 || adapter.serviceCalls != 1 {
		t.Fatalf("unexpected adapter calls: namespaces=%d pods=%d deployments=%d services=%d",
			adapter.namespaceCalls, adapter.podCalls, adapter.deploymentCalls, adapter.serviceCalls)
	}
}
