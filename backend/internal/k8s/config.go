package k8s

import (
	"fmt"
	"net/url"
	"os"
	"strings"
	"time"

	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type Config struct {
	KubeconfigPath string
	ContextName    string
	ClusterID      string
	RequestTimeout time.Duration
}

func ConfigFromEnvironment() (Config, error) {
	timeout := 10 * time.Second
	if raw := os.Getenv("CLOUDMESH_KUBE_REQUEST_TIMEOUT"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("CLOUDMESH_KUBE_REQUEST_TIMEOUT is invalid")
		}
		timeout = parsed
	}
	cfg := Config{KubeconfigPath: os.Getenv("CLOUDMESH_KUBECONFIG"), ContextName: os.Getenv("CLOUDMESH_KUBE_CONTEXT"), ClusterID: os.Getenv("CLOUDMESH_KUBE_CLUSTER_ID"), RequestTimeout: timeout}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.KubeconfigPath == "" {
		return fmt.Errorf("CLOUDMESH_KUBECONFIG is required")
	}
	if c.ContextName == "" {
		return fmt.Errorf("CLOUDMESH_KUBE_CONTEXT is required")
	}
	if c.ClusterID == "" {
		return fmt.Errorf("CLOUDMESH_KUBE_CLUSTER_ID is required")
	}
	if c.RequestTimeout <= 0 || c.RequestTimeout > time.Minute {
		return fmt.Errorf("invalid Kubernetes request timeout")
	}
	return nil
}

func (c Config) NewRESTConfig() (*rest.Config, error) {
	if err := c.Validate(); err != nil {
		return nil, &AdapterError{Kind: ConfigurationError, Err: err}
	}
	if !strings.HasPrefix(c.KubeconfigPath, "/") {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("kubeconfig path must be absolute")}
	}

	raw, err := clientcmd.LoadFromFile(c.KubeconfigPath)
	if err != nil {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("kubeconfig could not be read")}
	}
	if len(raw.Contexts) == 0 {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("kubeconfig contains no contexts")}
	}
	contextInfo, ok := raw.Contexts[c.ContextName]
	if !ok || contextInfo == nil {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("configured Kubernetes context does not exist")}
	}
	if contextInfo.Cluster == "" {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("configured Kubernetes context has no cluster")}
	}
	if c.ClusterID != contextInfo.Cluster {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("Kubernetes cluster identity mismatch")}
	}
	cluster, ok := raw.Clusters[contextInfo.Cluster]
	if !ok || cluster == nil {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("configured Kubernetes cluster does not exist")}
	}

	hostURL, err := url.Parse(cluster.Server)
	if err != nil || hostURL.Scheme != "https" || hostURL.Host == "" {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("Kubernetes server must use HTTPS")}
	}

	loadingRules := &clientcmd.ClientConfigLoadingRules{ExplicitPath: c.KubeconfigPath}
	overrides := &clientcmd.ConfigOverrides{CurrentContext: c.ContextName}
	clientConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, overrides)
	restConfig, err := clientConfig.ClientConfig()
	if err != nil {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("Kubernetes REST configuration is invalid")}
	}
	if restConfig.Host == "" {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("Kubernetes REST host is missing")}
	}
	if restConfig.Insecure {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("insecure Kubernetes TLS configuration")}
	}
	restConfig.Timeout = c.RequestTimeout
	restConfig.UserAgent = "cloudmesh-bff/phase-8"
	return restConfig, nil
}
