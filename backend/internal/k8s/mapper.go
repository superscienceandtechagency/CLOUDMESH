package k8s

import (
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
)

func mapNamespace(namespace corev1.Namespace) NamespaceSummary {
	return NamespaceSummary{Name: namespace.Name}
}

func mapPod(pod corev1.Pod) PodSummary {
	phase := pod.Status.Phase
	switch phase {
	case corev1.PodPending, corev1.PodRunning, corev1.PodSucceeded, corev1.PodFailed:
	default:
		phase = corev1.PodUnknown
	}
	ready, total := int32(0), int32(len(pod.Spec.Containers))
	for _, status := range pod.Status.ContainerStatuses {
		if status.Ready && ready < total {
			ready++
		}
	}
	return PodSummary{Name: pod.Name, Namespace: pod.Namespace, Phase: string(phase), ReadyContainers: ready, TotalContainers: total}
}

func mapDeployment(deployment appsv1.Deployment) DeploymentSummary {
	desired := int32(1)
	if deployment.Spec.Replicas != nil {
		desired = *deployment.Spec.Replicas
	}
	return DeploymentSummary{Name: deployment.Name, Namespace: deployment.Namespace, DesiredReplicas: desired, ReadyReplicas: deployment.Status.ReadyReplicas, AvailableReplicas: deployment.Status.AvailableReplicas, UpdatedReplicas: deployment.Status.UpdatedReplicas}
}

func mapService(service corev1.Service) ServiceSummary {
	serviceType := "ClusterIP"
	if service.Spec.Type != "" {
		if service.Spec.Type == corev1.ServiceTypeNodePort || service.Spec.Type == corev1.ServiceTypeLoadBalancer || service.Spec.Type == corev1.ServiceTypeExternalName {
			serviceType = string(service.Spec.Type)
		} else if service.Spec.Type != corev1.ServiceTypeClusterIP {
			serviceType = "Other"
		}
	}
	ports := make([]ServicePortSummary, 0, len(service.Spec.Ports))
	for _, port := range service.Spec.Ports {
		protocol := string(port.Protocol)
		if protocol == "" {
			protocol = "TCP"
		}
		if protocol != "TCP" && protocol != "UDP" && protocol != "SCTP" {
			protocol = "TCP"
		}
		ports = append(ports, ServicePortSummary{Name: port.Name, Port: port.Port, Protocol: protocol})
	}
	return ServiceSummary{Name: service.Name, Namespace: service.Namespace, Type: serviceType, Ports: ports}
}
