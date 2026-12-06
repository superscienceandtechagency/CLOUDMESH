package authz

import (
	"context"

	sessionpkg "cloudmesh/backend/internal/auth/session"
)

type Principal = sessionpkg.Principal

type Interface interface {
	ResolvePrincipal(ctx context.Context, sessionContext any) (Principal, error)
	AuthorizeWorkloadRequest(ctx context.Context, principal Principal, namespace string) error
	VisibleNamespaces(ctx context.Context, principal Principal) ([]string, error)
	ReauthorizePage(ctx context.Context, principal Principal, cursor, resource, namespace string, limit int) error
}
