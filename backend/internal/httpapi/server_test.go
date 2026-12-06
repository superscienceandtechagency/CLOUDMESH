package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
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
	err                        error
}

func (f *fakeAdapter) ListNamespaces(context.Context) ([]k8spkg.NamespaceSummary, error) {
	f.namespaceCalls++
	return f.namespaces, f.err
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
	tx, err := s.transactions.Create(context.Background(), s.cfg.AppOrigin, "login-binding")
	if err != nil {
		t.Fatal(err)
	}

	loginReq := httptest.NewRequest(http.MethodGet, "/auth/login", nil)
	loginResp := httptest.NewRecorder()
	s.Handler().ServeHTTP(loginResp, loginReq)
	if loginResp.Code != http.StatusFound {
		t.Fatalf("login got %d", loginResp.Code)
	}
	if loginResp.Header().Get("Location") == "" {
		t.Fatal("login did not redirect")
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

	callbackReq := httptest.NewRequest(http.MethodGet, "/auth/oidc/callback?state="+tx.State+"&code=test-code", nil)
	callbackReq.AddCookie(&http.Cookie{Name: preAuthCookieName, Value: "login-binding"})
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
