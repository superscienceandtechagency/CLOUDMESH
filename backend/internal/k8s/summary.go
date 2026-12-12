package k8s

type NamespaceSummary struct{ Name string }

type NamespacePage struct {
	Items            []NamespaceSummary
	NextContinuation string
}

type PodSummary struct {
	Name            string
	Namespace       string
	Phase           string
	ReadyContainers int32
	TotalContainers int32
}

type PodPage struct {
	Items            []PodSummary
	NextContinuation string
}

type DeploymentSummary struct {
	Name              string
	Namespace         string
	DesiredReplicas   int32
	ReadyReplicas     int32
	AvailableReplicas int32
	UpdatedReplicas   int32
}

type DeploymentPage struct {
	Items            []DeploymentSummary
	NextContinuation string
}

type ServicePortSummary struct {
	Name     string
	Port     int32
	Protocol string
}

type ServiceSummary struct {
	Name      string
	Namespace string
	Type      string
	Ports     []ServicePortSummary
}

type ServicePage struct {
	Items            []ServiceSummary
	NextContinuation string
}
