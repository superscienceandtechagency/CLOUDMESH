package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"cloudmesh/backend/internal/auth/oidc"
	sessionpkg "cloudmesh/backend/internal/auth/session"
	"cloudmesh/backend/internal/authz"
	"cloudmesh/backend/internal/config"
	"cloudmesh/backend/internal/httpapi"
	k8spkg "cloudmesh/backend/internal/k8s"
	"cloudmesh/backend/internal/logging"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration rejected")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	provider, err := oidc.NewProvider(ctx, cfg)
	if err != nil {
		log.Fatalf("OIDC initialization failed")
	}

	generation := cfg.OIDCIssuer + "|" + config.ClientID
	sessions := sessionpkg.NewStore(cfg.SessionIdleTimeout, cfg.SessionAbsoluteTimeout, generation)
	transactions := oidc.NewTransactionStore(cfg.TransactionTTL)
	logger := logging.New(cfg.LogLevel)
	mappingProvider := &authz.FileMappingProvider{Path: cfg.AuthorizationMappingFile, ConfiguredIssuer: cfg.OIDCIssuer}
	authorizer := &authz.ConcreteAuthorizer{Provider: mappingProvider}
	var namespaceAdapter k8spkg.Adapter
	if os.Getenv("CLOUDMESH_KUBECONFIG") != "" || os.Getenv("CLOUDMESH_KUBE_CONTEXT") != "" || os.Getenv("CLOUDMESH_KUBE_CLUSTER_ID") != "" {
		kubeConfig, err := k8spkg.ConfigFromEnvironment()
		if err == nil {
			namespaceAdapter, _ = k8spkg.NewAdapter(kubeConfig)
		}
	}
	server := httpapi.New(cfg, provider, sessions, transactions, logger, httpapi.AuthorizationDependencies{Authorizer: authorizer, Adapter: namespaceAdapter})

	httpServer := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           server.Handler(),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.RequestTimeout,
		WriteTimeout:      cfg.RequestTimeout,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		_ = httpServer.Shutdown(shutdownCtx)
	}()

	if err := httpServer.ListenAndServeTLS(cfg.HTTPSTLSCert, cfg.HTTPSTLSKey); err != nil && err != http.ErrServerClosed {
		log.Fatalf("HTTPS server stopped")
	}
}
