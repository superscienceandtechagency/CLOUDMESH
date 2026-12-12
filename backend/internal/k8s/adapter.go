package k8s

import (
	"context"
	"fmt"
	"regexp"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

var namespacePattern = regexp.MustCompile(`^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`)

type Adapter interface {
	ListNamespacePage(ctx context.Context, limit int, continuation string) (NamespacePage, error)
	ListPods(ctx context.Context, namespace string, limit int, continuation string) (PodPage, error)
	ListDeployments(ctx context.Context, namespace string, limit int, continuation string) (DeploymentPage, error)
	ListServices(ctx context.Context, namespace string, limit int, continuation string) (ServicePage, error)
}

type directAdapter struct {
	client  kubernetes.Interface
	timeout time.Duration
}

func NewAdapter(config Config) (Adapter, error) {
	restConfig, err := config.NewRESTConfig()
	if err != nil {
		return nil, err
	}
	client, err := kubernetes.NewForConfig(restConfig)
	if err != nil {
		return nil, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("Kubernetes client initialization failed")}
	}
	return &directAdapter{client: client, timeout: config.RequestTimeout}, nil
}

func newAdapterForTest(client kubernetes.Interface, timeout time.Duration) Adapter {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	return &directAdapter{client: client, timeout: timeout}
}

func (a *directAdapter) withTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, a.timeout)
}

func validateNamespace(namespace string) error {
	if len(namespace) < 1 || len(namespace) > 63 || !namespacePattern.MatchString(namespace) {
		return &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("invalid Kubernetes namespace")}
	}
	return nil
}

func (a *directAdapter) ListNamespacePage(ctx context.Context, limit int, continuation string) (NamespacePage, error) {
	if limit < 1 || limit > 200 {
		return NamespacePage{}, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("invalid Namespace page limit")}
	}
	requestCtx, cancel := a.withTimeout(ctx)
	defer cancel()
	if err := requestCtx.Err(); err != nil {
		return NamespacePage{}, Sanitize(err)
	}
	list, err := a.client.CoreV1().Namespaces().List(requestCtx, metav1.ListOptions{Limit: int64(limit), Continue: continuation})
	if err != nil {
		return NamespacePage{}, Sanitize(err)
	}
	out := make([]NamespaceSummary, 0, len(list.Items))
	for _, item := range list.Items {
		out = append(out, mapNamespace(item))
	}
	return NamespacePage{Items: out, NextContinuation: list.Continue}, nil
}

func (a *directAdapter) ListPods(ctx context.Context, namespace string, limit int, continuation string) (PodPage, error) {
	if err := validateNamespace(namespace); err != nil {
		return PodPage{}, err
	}
	if limit < 1 || limit > 200 {
		return PodPage{}, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("invalid Pod page limit")}
	}
	requestCtx, cancel := a.withTimeout(ctx)
	defer cancel()
	if err := requestCtx.Err(); err != nil {
		return PodPage{}, Sanitize(err)
	}
	list, err := a.client.CoreV1().Pods(namespace).List(requestCtx, metav1.ListOptions{Limit: int64(limit), Continue: continuation})
	if err != nil {
		return PodPage{}, Sanitize(err)
	}
	out := make([]PodSummary, 0, len(list.Items))
	for _, item := range list.Items {
		out = append(out, mapPod(item))
	}
	return PodPage{Items: out, NextContinuation: list.Continue}, nil
}

func (a *directAdapter) ListDeployments(ctx context.Context, namespace string, limit int, continuation string) (DeploymentPage, error) {
	if err := validateNamespace(namespace); err != nil {
		return DeploymentPage{}, err
	}
	if limit < 1 || limit > 200 {
		return DeploymentPage{}, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("invalid Deployment page limit")}
	}
	requestCtx, cancel := a.withTimeout(ctx)
	defer cancel()
	if err := requestCtx.Err(); err != nil {
		return DeploymentPage{}, Sanitize(err)
	}
	list, err := a.client.AppsV1().Deployments(namespace).List(requestCtx, metav1.ListOptions{Limit: int64(limit), Continue: continuation})
	if err != nil {
		return DeploymentPage{}, Sanitize(err)
	}
	out := make([]DeploymentSummary, 0, len(list.Items))
	for _, item := range list.Items {
		out = append(out, mapDeployment(item))
	}
	return DeploymentPage{Items: out, NextContinuation: list.Continue}, nil
}

func (a *directAdapter) ListServices(ctx context.Context, namespace string, limit int, continuation string) (ServicePage, error) {
	if err := validateNamespace(namespace); err != nil {
		return ServicePage{}, err
	}
	if limit < 1 || limit > 200 {
		return ServicePage{}, &AdapterError{Kind: ConfigurationError, Err: fmt.Errorf("invalid Service page limit")}
	}
	requestCtx, cancel := a.withTimeout(ctx)
	defer cancel()
	if err := requestCtx.Err(); err != nil {
		return ServicePage{}, Sanitize(err)
	}
	list, err := a.client.CoreV1().Services(namespace).List(requestCtx, metav1.ListOptions{Limit: int64(limit), Continue: continuation})
	if err != nil {
		return ServicePage{}, Sanitize(err)
	}
	out := make([]ServiceSummary, 0, len(list.Items))
	for _, item := range list.Items {
		out = append(out, mapService(item))
	}
	return ServicePage{Items: out, NextContinuation: list.Continue}, nil
}
