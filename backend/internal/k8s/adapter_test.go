package k8s

import (
	"context"
	"errors"
	"testing"
	"time"

	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/kubernetes/fake"
	ktesting "k8s.io/client-go/testing"
)

func TestCollectionReadsAndMapping(t *testing.T) {
	client := fake.NewSimpleClientset(
		&corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: "team-a"}},
		&corev1.Pod{ObjectMeta: metav1.ObjectMeta{Name: "pod-a", Namespace: "team-a"}, Spec: corev1.PodSpec{Containers: []corev1.Container{{Name: "app"}, {Name: "sidecar"}}}, Status: corev1.PodStatus{Phase: corev1.PodRunning, ContainerStatuses: []corev1.ContainerStatus{{Ready: true}, {Ready: false}}}},
		&appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Name: "deployment-a", Namespace: "team-a"}, Spec: appsv1.DeploymentSpec{Replicas: ptr32(3)}},
		&corev1.Service{ObjectMeta: metav1.ObjectMeta{Name: "service-a", Namespace: "team-a"}, Spec: corev1.ServiceSpec{Type: corev1.ServiceTypeNodePort, Ports: []corev1.ServicePort{{Name: "web", Port: 80, Protocol: corev1.ProtocolTCP}}}},
	)
	adapter := newAdapterForTest(client, time.Second)

	namespacePage, err := adapter.ListNamespacePage(context.Background(), 50, "")
	if err != nil {
		t.Fatal(err)
	}
	namespaces := namespacePage.Items
	if len(namespaces) != 1 || namespaces[0].Name != "team-a" {
		t.Fatalf("unexpected namespaces: %#v", namespaces)
	}
	podPage, err := adapter.ListPods(context.Background(), "team-a", 50, "")
	if err != nil {
		t.Fatal(err)
	}
	pods := podPage.Items
	if len(pods) != 1 || pods[0].ReadyContainers != 1 || pods[0].TotalContainers != 2 {
		t.Fatalf("unexpected pods: %#v", pods)
	}
	deploymentPage, err := adapter.ListDeployments(context.Background(), "team-a", 50, "")
	if err != nil {
		t.Fatal(err)
	}
	deployments := deploymentPage.Items
	if len(deployments) != 1 || deployments[0].DesiredReplicas != 3 {
		t.Fatalf("unexpected deployments: %#v", deployments)
	}
	servicePage, err := adapter.ListServices(context.Background(), "team-a", 50, "")
	if err != nil {
		t.Fatal(err)
	}
	services := servicePage.Items
	if len(services) != 1 || services[0].Type != "NodePort" || len(services[0].Ports) != 1 {
		t.Fatalf("unexpected services: %#v", services)
	}
}

func ptr32(v int32) *int32 { return &v }

func TestPodPagePreservesUpstreamContinuation(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("list", "pods", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, &corev1.PodList{
			ListMeta: metav1.ListMeta{Continue: "next-kubernetes-page"},
			Items: []corev1.Pod{{
				ObjectMeta: metav1.ObjectMeta{Name: "pod-a", Namespace: "team-a"},
				Status:     corev1.PodStatus{Phase: corev1.PodRunning},
			}},
		}, nil
	})
	adapter := newAdapterForTest(client, time.Second)
	page, err := adapter.ListPods(context.Background(), "team-a", 25, "current-kubernetes-page")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.NextContinuation != "next-kubernetes-page" {
		t.Fatalf("unexpected Pod page: %#v", page)
	}
}

func TestNamespacePagePreservesUpstreamContinuation(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("list", "namespaces", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, &corev1.NamespaceList{
			ListMeta: metav1.ListMeta{Continue: "namespace-next"},
			Items:    []corev1.Namespace{{ObjectMeta: metav1.ObjectMeta{Name: "team-a"}}},
		}, nil
	})
	adapter := newAdapterForTest(client, time.Second)
	page, err := adapter.ListNamespacePage(context.Background(), 25, "namespace-current")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Name != "team-a" || page.NextContinuation != "namespace-next" {
		t.Fatalf("unexpected namespace page: %#v", page)
	}
}

func TestNamespacePageRejectsInvalidLimits(t *testing.T) {
	adapter := newAdapterForTest(fake.NewSimpleClientset(), time.Second)
	for _, limit := range []int{0, 201} {
		if _, err := adapter.ListNamespacePage(context.Background(), limit, ""); err == nil {
			t.Fatalf("invalid namespace page limit %d accepted", limit)
		}
	}
}

func TestDeploymentAndServicePagesPreserveContinuations(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("list", "deployments", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, &appsv1.DeploymentList{
			ListMeta: metav1.ListMeta{Continue: "deployment-next"},
			Items:    []appsv1.Deployment{{ObjectMeta: metav1.ObjectMeta{Name: "deployment-a", Namespace: "team-a"}}},
		}, nil
	})
	client.PrependReactor("list", "services", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, &corev1.ServiceList{
			ListMeta: metav1.ListMeta{Continue: "service-next"},
			Items:    []corev1.Service{{ObjectMeta: metav1.ObjectMeta{Name: "service-a", Namespace: "team-a"}}},
		}, nil
	})
	adapter := newAdapterForTest(client, time.Second)
	deploymentPage, err := adapter.ListDeployments(context.Background(), "team-a", 25, "deployment-current")
	if err != nil {
		t.Fatal(err)
	}
	if len(deploymentPage.Items) != 1 || deploymentPage.NextContinuation != "deployment-next" {
		t.Fatalf("unexpected Deployment page: %#v", deploymentPage)
	}
	servicePage, err := adapter.ListServices(context.Background(), "team-a", 25, "service-current")
	if err != nil {
		t.Fatal(err)
	}
	if len(servicePage.Items) != 1 || servicePage.NextContinuation != "service-next" {
		t.Fatalf("unexpected Service page: %#v", servicePage)
	}
}

func TestGenuinelyEmptyCollections(t *testing.T) {
	client := fake.NewSimpleClientset()
	adapter := newAdapterForTest(client, time.Second)
	page, err := adapter.ListNamespacePage(context.Background(), 50, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 0 {
		t.Fatal("empty namespace collection became non-empty")
	}
	podPage, err := adapter.ListPods(context.Background(), "team-a", 50, "")
	if err != nil {
		t.Fatal(err)
	}
	itemsPods := podPage.Items
	if len(itemsPods) != 0 {
		t.Fatal("empty pod collection became non-empty")
	}
}

func TestNamespaceValidation(t *testing.T) {
	adapter := newAdapterForTest(fake.NewSimpleClientset(), time.Second)
	if _, err := adapter.ListPods(context.Background(), "../team-a", 50, ""); err == nil {
		t.Fatal("invalid namespace accepted")
	}
	if _, err := adapter.ListDeployments(context.Background(), "Team-A", 50, ""); err == nil {
		t.Fatal("uppercase namespace accepted")
	}
	if _, err := adapter.ListServices(context.Background(), "", 50, ""); err == nil {
		t.Fatal("empty namespace accepted")
	}
}

func TestCanceledContext(t *testing.T) {
	adapter := newAdapterForTest(fake.NewSimpleClientset(), time.Second)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := adapter.ListNamespacePage(ctx, 50, ""); err == nil {
		t.Fatal("canceled context succeeded")
	} else if typed, ok := err.(*AdapterError); !ok || typed.Kind != Canceled {
		t.Fatalf("unexpected error: %#v", err)
	}
}

func TestForbiddenAndUnauthorizedClassification(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("list", "namespaces", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewForbidden(schema.GroupResource{Resource: "namespaces"}, "", errors.New("denied"))
	})
	adapter := newAdapterForTest(client, time.Second)
	if _, err := adapter.ListNamespacePage(context.Background(), 50, ""); err == nil {
		t.Fatal("forbidden succeeded")
	} else if typed, ok := err.(*AdapterError); !ok || typed.Kind != PermissionDenied {
		t.Fatalf("unexpected error: %#v", err)
	}

	client = fake.NewSimpleClientset()
	client.PrependReactor("list", "pods", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewUnauthorized("bad credentials")
	})
	adapter = newAdapterForTest(client, time.Second)
	if _, err := adapter.ListPods(context.Background(), "team-a", 50, ""); err == nil {
		t.Fatal("unauthorized succeeded")
	} else if typed, ok := err.(*AdapterError); !ok || typed.Kind != UnauthorizedCredential {
		t.Fatalf("unexpected error: %#v", err)
	}
}

func TestNotFoundRateLimitAndUnexpectedClassification(t *testing.T) {
	tests := []struct {
		name string
		err  error
		kind ErrorKind
	}{
		{"not-found", apierrors.NewNotFound(schema.GroupResource{Resource: "pods"}, "team-a"), NotFound},
		{"rate-limit", apierrors.NewTooManyRequests("slow down", 1), RateLimited},
		{"unexpected", errors.New("boom"), UnexpectedResponse},
	}
	for _, test := range tests {
		if got := Sanitize(test.err); got == nil {
			t.Fatalf("%s did not return error", test.name)
		} else if typed, ok := got.(*AdapterError); !ok || typed.Kind != test.kind {
			t.Fatalf("%s: %#v", test.name, got)
		}
	}
}

func TestExpiredNamespaceContinuationIsClassified(t *testing.T) {
	client := fake.NewSimpleClientset()
	client.PrependReactor("list", "namespaces", func(ktesting.Action) (bool, runtime.Object, error) {
		return true, nil, apierrors.NewResourceExpired("continuation expired")
	})
	adapter := newAdapterForTest(client, time.Second)
	if _, err := adapter.ListNamespacePage(context.Background(), 25, "expired-continuation"); err == nil {
		t.Fatal("expired namespace continuation succeeded")
	} else if typed, ok := err.(*AdapterError); !ok || typed.Kind != InvalidPageToken {
		t.Fatalf("expired namespace continuation was not classified explicitly: %#v", err)
	}
}
