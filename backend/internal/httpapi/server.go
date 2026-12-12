package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"cloudmesh/backend/internal/auth/oidc"
	sessionpkg "cloudmesh/backend/internal/auth/session"
	"cloudmesh/backend/internal/authz"
	"cloudmesh/backend/internal/config"
	"cloudmesh/backend/internal/k8s"
	"cloudmesh/backend/internal/logging"
	"cloudmesh/backend/internal/problem"
)

const preAuthCookieName = "__Host_cloudmesh_login"

var kubernetesNamespacePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type OIDCProvider interface {
	AuthCodeURL(state, nonce, challenge string) string
	Exchange(ctx context.Context, code, nonce, verifier string) (string, oidc.Claims, error)
}

type AuthzInterface interface {
	ResolvePrincipal(ctx context.Context, sessionContext any) (sessionpkg.Principal, error)
}

type AuthorizationDependencies struct {
	Authorizer authz.Authorizer
	Adapter    k8s.Adapter
}

type Server struct {
	cfg              config.Config
	provider         OIDCProvider
	sessions         *sessionpkg.Store
	transactions     *oidc.TransactionStore
	logger           *logging.Logger
	generation       string
	authorizer       authz.Authorizer
	namespaceAdapter k8s.Adapter
	cursors          *cursorStore
}

func New(cfg config.Config, provider OIDCProvider, sessions *sessionpkg.Store, transactions *oidc.TransactionStore, logger *logging.Logger, dependencies ...AuthorizationDependencies) *Server {
	server := &Server{cfg: cfg, provider: provider, sessions: sessions, transactions: transactions, logger: logger, generation: cfg.OIDCIssuer, cursors: newCursorStore(10 * time.Minute)}
	if len(dependencies) > 0 {
		server.authorizer = dependencies[0].Authorizer
		server.namespaceAdapter = dependencies[0].Adapter
	}
	return server
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health/live", s.live)
	mux.HandleFunc("GET /health/ready", s.ready)
	mux.HandleFunc("GET /auth/login", s.login)
	mux.HandleFunc("GET /auth/oidc/callback", s.callback)
	mux.HandleFunc("GET /auth/csrf", s.csrf)
	mux.HandleFunc("POST /auth/logout", s.logout)
	mux.Handle("GET /api/namespaces", s.AuthenticationMiddleware(http.HandlerFunc(s.namespaces)))
	mux.Handle("GET /api/namespaces/{namespace}/pods", s.AuthenticationMiddleware(http.HandlerFunc(s.pods)))
	mux.Handle("GET /api/namespaces/{namespace}/deployments", s.AuthenticationMiddleware(http.HandlerFunc(s.deployments)))
	mux.Handle("GET /api/namespaces/{namespace}/services", s.AuthenticationMiddleware(http.HandlerFunc(s.services)))
	return s.recovery(s.correlation(s.logging(mux)))
}

func (s *Server) live(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"live"}`))
}
func (s *Server) ready(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s.authorizer == nil || s.namespaceAdapter == nil {
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"status":"not_ready"}`))
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ready"}`))
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	binding, err := randomOpaque(32)
	if err != nil {
		problem.Write(w, http.StatusInternalServerError, "internal-error", "Login unavailable", "Login could not be started.", correlation(r))
		return
	}
	tx, err := s.transactions.Create(r.Context(), s.cfg.AppOrigin, binding)
	if err != nil {
		problem.SessionUnavailable(w, correlation(r))
		return
	}

	http.SetCookie(w, &http.Cookie{Name: preAuthCookieName, Value: binding, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.Redirect(w, r, s.provider.AuthCodeURL(tx.State, tx.Nonce, oidc.PKCEChallenge(tx.PKCEVerifier)), http.StatusFound)
}

func (s *Server) callback(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	if len(q["state"]) != 1 || len(q["code"]) != 1 {
		problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid callback", "The authorization response is malformed.", correlation(r))
		return
	}
	if len(q["error"]) > 0 {
		problem.Write(w, http.StatusBadRequest, "invalid-request", "Login denied", "The authorization provider denied login.", correlation(r))
		return
	}
	cookie, err := r.Cookie(preAuthCookieName)
	if err != nil {
		problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid login transaction", "The login transaction is invalid.", correlation(r))
		return
	}
	tx, err := s.transactions.Consume(r.Context(), q.Get("state"), cookie.Value)
	if err != nil {
		problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid login transaction", "The login transaction is invalid or expired.", correlation(r))
		return
	}

	subject, claims, err := s.provider.Exchange(r.Context(), q.Get("code"), tx.Nonce, tx.PKCEVerifier)
	if err != nil {
		problem.Write(w, http.StatusUnauthorized, "session-invalid", "Authentication failed", "OIDC authentication failed.", correlation(r))
		return
	}
	principal := sessionpkg.Principal{Issuer: claims.Issuer, Subject: subject}
	if !principal.Valid() {
		problem.Write(w, http.StatusUnauthorized, "session-invalid", "Authentication failed", "OIDC authentication failed.", correlation(r))
		return
	}

	id, csrf, err := s.sessions.Create(r.Context(), principal)
	if err != nil {
		problem.SessionUnavailable(w, correlation(r))
		return
	}
	http.SetCookie(w, &http.Cookie{Name: preAuthCookieName, Value: "", Path: "/", MaxAge: -1, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode})
	http.SetCookie(w, &http.Cookie{Name: config.SessionCookieName, Value: id, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: int(s.cfg.SessionAbsoluteTimeout.Seconds())})
	_ = csrf
	http.Redirect(w, r, s.cfg.AppOrigin+"/", http.StatusFound)
}

func (s *Server) csrf(w http.ResponseWriter, r *http.Request) {
	id, ok := s.sessionID(r)
	if !ok {
		problem.Authentication(w, correlation(r))
		return
	}
	record, err := s.sessions.Resolve(r.Context(), id)
	if err != nil {
		problem.Authentication(w, correlation(r))
		return
	}
	if !recordValid(record) {
		problem.Authentication(w, correlation(r))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Pragma", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"csrfToken":"` + string(record.CSRFSecret) + `"}`))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	id, ok := s.sessionID(r)
	if !ok {
		problem.Authentication(w, correlation(r))
		return
	}
	if _, err := s.sessions.Resolve(r.Context(), id); err != nil {
		problem.Authentication(w, correlation(r))
		return
	}
	if !s.validOrigin(r) {
		problem.Write(w, http.StatusForbidden, "invalid-request", "Invalid origin", "The request origin is not allowed.", correlation(r))
		return
	}
	if supplied := r.Header.Get("X-CSRF-Token"); supplied == "" || !s.sessions.ValidateCSRF(id, supplied) {
		problem.Write(w, http.StatusForbidden, "invalid-request", "Invalid CSRF token", "The CSRF token is missing or invalid.", correlation(r))
		return
	}
	s.sessions.Revoke(id)
	http.SetCookie(w, &http.Cookie{Name: config.SessionCookieName, Value: "", Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: -1})
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"logged_out"}`))
}

func (s *Server) writeAuthorizationError(w http.ResponseWriter, r *http.Request, err error) {
	switch {
	case errors.Is(err, authz.ErrSourceUnavailable), errors.Is(err, authz.ErrInvalidConfiguration):
		problem.Write(w, http.StatusServiceUnavailable, "authorization-source-unavailable", "Authorization unavailable", "The authorization source could not be read.", correlation(r))
	case errors.Is(err, authz.ErrAuthorizationDenied), errors.Is(err, authz.ErrMissingMapping), errors.Is(err, authz.ErrUnauthorizedNamespace), errors.Is(err, authz.ErrMissingWorkloadGrant):
		problem.Write(w, http.StatusForbidden, "authorization-denied", "Authorization denied", "The requested namespace is not authorized.", correlation(r))
	default:
		problem.Write(w, http.StatusForbidden, "authorization-denied", "Authorization denied", "The authorization decision could not be completed.", correlation(r))
	}
}

func (s *Server) writeKubernetesError(w http.ResponseWriter, r *http.Request, err error) {
	var adapterErr *k8s.AdapterError
	if !errors.As(err, &adapterErr) {
		problem.Write(w, http.StatusServiceUnavailable, "cluster-unavailable", "Kubernetes unavailable", "The Kubernetes dependency could not complete the request.", correlation(r))
		return
	}
	switch adapterErr.Kind {
	case k8s.InvalidPageToken:
		problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Invalid page token", "The page token is invalid or expired.", correlation(r))
	case k8s.NotFound:
		problem.Write(w, http.StatusNotFound, "not-found", "Resource not found", "The requested resource was not found.", correlation(r))
	case k8s.RateLimited:
		problem.Write(w, http.StatusTooManyRequests, "rate-limited", "Kubernetes request rate limited", "The Kubernetes dependency is temporarily rate limiting requests.", correlation(r))
	case k8s.PermissionDenied:
		problem.Write(w, http.StatusForbidden, "kubernetes-permission-denied", "Kubernetes permission denied", "The Kubernetes identity is not permitted to complete the operation.", correlation(r))
	case k8s.UnauthorizedCredential:
		problem.Write(w, http.StatusUnauthorized, "kubernetes-credentials-rejected", "Kubernetes credentials rejected", "The Kubernetes identity could not be authenticated.", correlation(r))
	case k8s.Timeout, k8s.Canceled:
		problem.Write(w, http.StatusGatewayTimeout, "upstream-timeout", "Kubernetes request timeout", "The Kubernetes operation did not complete in time.", correlation(r))
	default:
		problem.Write(w, http.StatusServiceUnavailable, "cluster-unavailable", "Kubernetes unavailable", "The Kubernetes dependency could not complete the request.", correlation(r))
	}
}

func (s *Server) namespaces(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	for _, key := range []string{"limit", "pageToken"} {
		if len(q[key]) > 1 {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid pagination", "Duplicate pagination parameters are not allowed.", correlation(r))
			return
		}
	}
	for key := range q {
		if key != "limit" && key != "pageToken" {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Unsupported parameter", "Only approved pagination parameters are allowed.", correlation(r))
			return
		}
	}
	limit := 50
	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid limit", "Limit must be an integer from 1 through 200.", correlation(r))
			return
		}
		limit = parsed
	}

	principalValue := r.Context().Value(principalContextKey{})
	principal, ok := principalValue.(sessionpkg.Principal)
	if !ok || !principal.Valid() {
		problem.Authentication(w, correlation(r))
		return
	}
	sessionIDValue := r.Context().Value(sessionIDContextKey{})
	sessionID, ok := sessionIDValue.(string)
	if !ok || sessionID == "" {
		problem.Authentication(w, correlation(r))
		return
	}
	if s.authorizer == nil || s.namespaceAdapter == nil {
		problem.Write(w, http.StatusServiceUnavailable, "authorization-source-unavailable", "Authorization unavailable", "The authorization source or Kubernetes adapter is unavailable.", correlation(r))
		return
	}

	visible, err := s.authorizer.VisibleNamespaces(r.Context(), principal)
	if err != nil {
		s.writeAuthorizationError(w, r, err)
		return
	}
	visibleSet := make(map[string]struct{}, len(visible))
	for _, name := range visible {
		visibleSet[name] = struct{}{}
	}
	visibilityScope := namespaceVisibilityFingerprint(visible)
	continuation := ""
	skipVisible := 0
	rawToken := q.Get("pageToken")
	if rawToken != "" {
		if len(rawToken) != 43 {
			problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Invalid page token", "The page token is invalid or expired.", correlation(r))
			return
		}
		record, exists := s.cursors.Resolve(rawToken)
		if !exists ||
			record.Principal != principal ||
			record.SessionID != sessionID ||
			record.ClusterID != s.cfg.KubeClusterID ||
			record.Resource != "namespaces" ||
			record.Namespace != "" ||
			record.Limit != limit ||
			record.VisibilityScope != visibilityScope ||
			record.NamespaceSkip < 0 ||
			record.NamespaceSkip > 200 {
			problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Invalid page token", "The page token is invalid or expired.", correlation(r))
			return
		}
		continuation = record.KubernetesContinuation
		skipVisible = record.NamespaceSkip
	}
	if len(visibleSet) == 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]string{}})
		return
	}

	responseItems := make([]map[string]string, 0)
	pageContinuation := continuation
	firstPage := true
	seenContinuations := make(map[string]struct{})
	for {
		if _, seen := seenContinuations[pageContinuation]; seen {
			problem.Write(w, http.StatusServiceUnavailable, "cluster-unavailable", "Kubernetes unavailable", "The Kubernetes dependency returned an invalid continuation.", correlation(r))
			return
		}
		seenContinuations[pageContinuation] = struct{}{}
		page, err := s.namespaceAdapter.ListNamespacePage(r.Context(), 200, pageContinuation)
		if err != nil {
			s.writeKubernetesError(w, r, err)
			return
		}
		visibleInPage := 0
		for _, item := range page.Items {
			if _, allowed := visibleSet[item.Name]; !allowed {
				continue
			}
			visibleInPage++
			if firstPage && visibleInPage <= skipVisible {
				continue
			}
			if len(responseItems) == limit {
				token, err := s.cursors.Create(r.Context(), cursorRecord{
					Principal:              principal,
					SessionID:              sessionID,
					ClusterID:              s.cfg.KubeClusterID,
					Resource:               "namespaces",
					Limit:                  limit,
					KubernetesContinuation: pageContinuation,
					NamespaceSkip:          visibleInPage - 1,
					VisibilityScope:        visibilityScope,
				})
				if err != nil {
					problem.Write(w, http.StatusInternalServerError, "internal-error", "Internal server error", "The pagination state could not be created.", correlation(r))
					return
				}
				writeNamespacePage(w, responseItems, token)
				return
			}
			responseItems = append(responseItems, map[string]string{"name": item.Name})
		}
		if page.NextContinuation == "" {
			break
		}
		pageContinuation = page.NextContinuation
		firstPage = false
		skipVisible = 0
	}
	writeNamespacePage(w, responseItems, "")
}

func namespaceVisibilityFingerprint(visible []string) string {
	sorted := append([]string(nil), visible...)
	sort.Strings(sorted)
	fingerprint := sha256.Sum256([]byte(strings.Join(sorted, "\x00")))
	return base64.RawURLEncoding.EncodeToString(fingerprint[:])
}

func writeNamespacePage(w http.ResponseWriter, items []map[string]string, nextPageToken string) {
	response := map[string]any{"items": items}
	if nextPageToken != "" {
		response["nextPageToken"] = nextPageToken
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

type podDTO struct {
	Name            string `json:"name"`
	Namespace       string `json:"namespace"`
	Phase           string `json:"phase"`
	ReadyContainers int32  `json:"readyContainers"`
	TotalContainers int32  `json:"totalContainers"`
}

func (s *Server) pods(w http.ResponseWriter, r *http.Request) {
	namespace := r.PathValue("namespace")
	if len(namespace) < 1 || len(namespace) > 63 || !kubernetesNamespacePattern.MatchString(namespace) {
		problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid namespace", "The namespace name is invalid.", correlation(r))
		return
	}

	q := r.URL.Query()
	for _, key := range []string{"limit", "pageToken"} {
		if len(q[key]) > 1 {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid pagination", "Duplicate pagination parameters are not allowed.", correlation(r))
			return
		}
	}
	for key := range q {
		if key != "limit" && key != "pageToken" {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Unsupported parameter", "Only approved pagination parameters are allowed.", correlation(r))
			return
		}
	}

	limit := 50
	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid limit", "Limit must be an integer from 1 through 200.", correlation(r))
			return
		}
		limit = parsed
	}

	principalValue := r.Context().Value(principalContextKey{})
	principal, ok := principalValue.(sessionpkg.Principal)
	if !ok || !principal.Valid() {
		problem.Authentication(w, correlation(r))
		return
	}
	sessionIDValue := r.Context().Value(sessionIDContextKey{})
	sessionID, ok := sessionIDValue.(string)
	if !ok || sessionID == "" {
		problem.Authentication(w, correlation(r))
		return
	}
	if s.authorizer == nil || s.namespaceAdapter == nil {
		problem.Write(w, http.StatusServiceUnavailable, "authorization-source-unavailable", "Authorization unavailable", "The authorization source or Kubernetes adapter is unavailable.", correlation(r))
		return
	}

	if err := s.authorizer.AuthorizeWorkloadRequest(r.Context(), principal, namespace); err != nil {
		s.writeAuthorizationError(w, r, err)
		return
	}

	continuation := ""
	rawToken := q.Get("pageToken")
	if rawToken != "" {
		if len(rawToken) != 43 {
			problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Pagination unavailable", "The page token is invalid or expired.", correlation(r))
			return
		}
		record, exists := s.cursors.Resolve(rawToken)
		if !exists ||
			record.Principal != principal ||
			record.SessionID != sessionID ||
			record.ClusterID != s.cfg.KubeClusterID ||
			record.Resource != "pods" ||
			record.Namespace != namespace ||
			record.Limit != limit {
			problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Pagination unavailable", "The page token is invalid or expired.", correlation(r))
			return
		}
		continuation = record.KubernetesContinuation
	}

	page, err := s.namespaceAdapter.ListPods(r.Context(), namespace, limit, continuation)
	if err != nil {
		s.writeKubernetesError(w, r, err)
		return
	}
	items := make([]podDTO, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, podDTO{
			Name:            item.Name,
			Namespace:       item.Namespace,
			Phase:           item.Phase,
			ReadyContainers: item.ReadyContainers,
			TotalContainers: item.TotalContainers,
		})
	}
	response := map[string]any{"items": items}
	if page.NextContinuation != "" {
		token, err := s.cursors.Create(r.Context(), cursorRecord{
			Principal:              principal,
			SessionID:              sessionID,
			ClusterID:              s.cfg.KubeClusterID,
			Resource:               "pods",
			Namespace:              namespace,
			Limit:                  limit,
			KubernetesContinuation: page.NextContinuation,
		})
		if err != nil {
			problem.Write(w, http.StatusInternalServerError, "internal-error", "Internal server error", "The pagination state could not be created.", correlation(r))
			return
		}
		response["nextPageToken"] = token
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

type deploymentDTO struct {
	Name              string `json:"name"`
	Namespace         string `json:"namespace"`
	DesiredReplicas   int32  `json:"desiredReplicas"`
	ReadyReplicas     int32  `json:"readyReplicas"`
	AvailableReplicas int32  `json:"availableReplicas"`
	UpdatedReplicas   int32  `json:"updatedReplicas"`
}

type servicePortDTO struct {
	Name     string `json:"name,omitempty"`
	Port     int32  `json:"port"`
	Protocol string `json:"protocol"`
}

type serviceDTO struct {
	Name      string           `json:"name"`
	Namespace string           `json:"namespace"`
	Type      string           `json:"type"`
	Ports     []servicePortDTO `json:"ports"`
}

func (s *Server) validateWorkloadRequest(w http.ResponseWriter, r *http.Request) (string, int, bool) {
	namespace := r.PathValue("namespace")
	if len(namespace) < 1 || len(namespace) > 63 || !kubernetesNamespacePattern.MatchString(namespace) {
		problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid namespace", "The namespace name is invalid.", correlation(r))
		return "", 0, false
	}
	q := r.URL.Query()
	for _, key := range []string{"limit", "pageToken"} {
		if len(q[key]) > 1 {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid pagination", "Duplicate pagination parameters are not allowed.", correlation(r))
			return "", 0, false
		}
	}
	for key := range q {
		if key != "limit" && key != "pageToken" {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Unsupported parameter", "Only approved pagination parameters are allowed.", correlation(r))
			return "", 0, false
		}
	}
	limit := 50
	if raw := q.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			problem.Write(w, http.StatusBadRequest, "invalid-request", "Invalid limit", "Limit must be an integer from 1 through 200.", correlation(r))
			return "", 0, false
		}
		limit = parsed
	}
	return namespace, limit, true
}

func (s *Server) workloadCursor(w http.ResponseWriter, r *http.Request, principal sessionpkg.Principal, sessionID, resource, namespace string, limit int) (string, bool) {
	rawToken := r.URL.Query().Get("pageToken")
	if rawToken == "" {
		return "", true
	}
	if len(rawToken) != 43 {
		problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Pagination unavailable", "The page token is invalid or expired.", correlation(r))
		return "", false
	}
	record, exists := s.cursors.Resolve(rawToken)
	if !exists ||
		record.Principal != principal ||
		record.SessionID != sessionID ||
		record.ClusterID != s.cfg.KubeClusterID ||
		record.Resource != resource ||
		record.Namespace != namespace ||
		record.Limit != limit {
		problem.Write(w, http.StatusBadRequest, "invalid-page-token", "Pagination unavailable", "The page token is invalid or expired.", correlation(r))
		return "", false
	}
	return record.KubernetesContinuation, true
}

func (s *Server) workloadContext(w http.ResponseWriter, r *http.Request, namespace string) (sessionpkg.Principal, string, bool) {
	principalValue := r.Context().Value(principalContextKey{})
	principal, ok := principalValue.(sessionpkg.Principal)
	if !ok || !principal.Valid() {
		problem.Authentication(w, correlation(r))
		return sessionpkg.Principal{}, "", false
	}
	sessionIDValue := r.Context().Value(sessionIDContextKey{})
	sessionID, ok := sessionIDValue.(string)
	if !ok || sessionID == "" {
		problem.Authentication(w, correlation(r))
		return sessionpkg.Principal{}, "", false
	}
	if s.authorizer == nil || s.namespaceAdapter == nil {
		problem.Write(w, http.StatusServiceUnavailable, "authorization-source-unavailable", "Authorization unavailable", "The authorization source or Kubernetes adapter is unavailable.", correlation(r))
		return sessionpkg.Principal{}, "", false
	}
	if err := s.authorizer.AuthorizeWorkloadRequest(r.Context(), principal, namespace); err != nil {
		s.writeAuthorizationError(w, r, err)
		return sessionpkg.Principal{}, "", false
	}
	return principal, sessionID, true
}

func (s *Server) createWorkloadCursor(w http.ResponseWriter, r *http.Request, principal sessionpkg.Principal, sessionID, resource, namespace string, limit int, continuation string) (string, bool) {
	if continuation == "" {
		return "", true
	}
	token, err := s.cursors.Create(r.Context(), cursorRecord{
		Principal:              principal,
		SessionID:              sessionID,
		ClusterID:              s.cfg.KubeClusterID,
		Resource:               resource,
		Namespace:              namespace,
		Limit:                  limit,
		KubernetesContinuation: continuation,
	})
	if err != nil {
		problem.Write(w, http.StatusInternalServerError, "internal-error", "Internal server error", "The pagination state could not be created.", correlation(r))
		return "", false
	}
	return token, true
}

func (s *Server) deployments(w http.ResponseWriter, r *http.Request) {
	namespace, limit, ok := s.validateWorkloadRequest(w, r)
	if !ok {
		return
	}
	principal, sessionID, ok := s.workloadContext(w, r, namespace)
	if !ok {
		return
	}
	continuation, ok := s.workloadCursor(w, r, principal, sessionID, "deployments", namespace, limit)
	if !ok {
		return
	}
	page, err := s.namespaceAdapter.ListDeployments(r.Context(), namespace, limit, continuation)
	if err != nil {
		s.writeKubernetesError(w, r, err)
		return
	}
	items := make([]deploymentDTO, 0, len(page.Items))
	for _, item := range page.Items {
		items = append(items, deploymentDTO{
			Name:              item.Name,
			Namespace:         item.Namespace,
			DesiredReplicas:   item.DesiredReplicas,
			ReadyReplicas:     item.ReadyReplicas,
			AvailableReplicas: item.AvailableReplicas,
			UpdatedReplicas:   item.UpdatedReplicas,
		})
	}
	response := map[string]any{"items": items}
	token, ok := s.createWorkloadCursor(w, r, principal, sessionID, "deployments", namespace, limit, page.NextContinuation)
	if !ok {
		return
	}
	if token != "" {
		response["nextPageToken"] = token
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func (s *Server) services(w http.ResponseWriter, r *http.Request) {
	namespace, limit, ok := s.validateWorkloadRequest(w, r)
	if !ok {
		return
	}
	principal, sessionID, ok := s.workloadContext(w, r, namespace)
	if !ok {
		return
	}
	continuation, ok := s.workloadCursor(w, r, principal, sessionID, "services", namespace, limit)
	if !ok {
		return
	}
	page, err := s.namespaceAdapter.ListServices(r.Context(), namespace, limit, continuation)
	if err != nil {
		s.writeKubernetesError(w, r, err)
		return
	}
	items := make([]serviceDTO, 0, len(page.Items))
	for _, item := range page.Items {
		ports := make([]servicePortDTO, 0, len(item.Ports))
		for _, port := range item.Ports {
			ports = append(ports, servicePortDTO{Name: port.Name, Port: port.Port, Protocol: port.Protocol})
		}
		items = append(items, serviceDTO{Name: item.Name, Namespace: item.Namespace, Type: item.Type, Ports: ports})
	}
	response := map[string]any{"items": items}
	token, ok := s.createWorkloadCursor(w, r, principal, sessionID, "services", namespace, limit, page.NextContinuation)
	if !ok {
		return
	}
	if token != "" {
		response["nextPageToken"] = token
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}

func (s *Server) AuthenticationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			problem.Authentication(w, correlation(r))
			return
		}
		id, ok := s.sessionID(r)
		if !ok {
			problem.Authentication(w, correlation(r))
			return
		}
		record, err := s.sessions.Resolve(r.Context(), id)
		if err != nil {
			problem.Authentication(w, correlation(r))
			return
		}
		principal := record.Principal
		ctx := context.WithValue(r.Context(), principalContextKey{}, principal)
		ctx = context.WithValue(ctx, sessionIDContextKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) sessionID(r *http.Request) (string, bool) {
	c, err := r.Cookie(config.SessionCookieName)
	if err != nil || c.Value == "" {
		return "", false
	}
	return c.Value, true
}

func (s *Server) validOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return false
	}
	if subtle.ConstantTimeCompare([]byte(origin), []byte(strings.TrimSuffix(s.cfg.AppOrigin, "/"))) != 1 {
		return false
	}
	u, err := url.Parse(origin)
	return err == nil && u.Scheme == "https" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1")
}

func recordValid(r *sessionpkg.Record) bool { return r != nil && r.Principal.Valid() && !r.Revoked }

func randomOpaque(size int) (string, error) {
	b := make([]byte, size)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

type principalContextKey struct{}

type sessionIDContextKey struct{}

func correlation(r *http.Request) string {
	if v := r.Header.Get("X-Correlation-ID"); v != "" {
		return v
	}
	return ""
}

func (s *Server) correlation(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Correlation-ID")
		if id == "" || len(id) > 128 {
			id, _ = randomOpaque(16)
		}
		w.Header().Set("X-Correlation-ID", id)
		ctx := context.WithValue(r.Context(), correlationContextKey{}, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

type correlationContextKey struct{}

func (s *Server) logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(recorder, r)
		s.logger.Event("http", "request", correlation(r), map[string]any{"method": r.Method, "route": r.URL.Path, "status": recorder.status, "duration_ms": time.Since(start).Milliseconds()})
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (r *statusRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (s *Server) recovery(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recover() != nil {
				problem.Write(w, http.StatusInternalServerError, "internal-error", "Internal server error", "The request could not be completed.", correlation(r))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
