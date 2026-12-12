package k8s

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

type ErrorKind string

const (
	ConfigurationError     ErrorKind = "configuration-error"
	PermissionDenied       ErrorKind = "kubernetes-permission-denied"
	UnauthorizedCredential ErrorKind = "kubernetes-credentials-rejected"
	NotFound               ErrorKind = "not-found"
	Timeout                ErrorKind = "upstream-timeout"
	Canceled               ErrorKind = "canceled"
	Unavailable            ErrorKind = "cluster-unavailable"
	RateLimited            ErrorKind = "rate-limited"
	InvalidPageToken       ErrorKind = "invalid-page-token"
	TLSValidation          ErrorKind = "tls-validation"
	ConnectionFailure      ErrorKind = "connection-failure"
	UnexpectedResponse     ErrorKind = "unexpected-response"
)

type AdapterError struct {
	Kind ErrorKind
	Err  error
}

func (e *AdapterError) Error() string { return "kubernetes adapter: " + string(e.Kind) }
func (e *AdapterError) Unwrap() error { return e.Err }

func Sanitize(err error) error {
	if err == nil {
		return nil
	}
	var adapterErr *AdapterError
	if errors.As(err, &adapterErr) {
		return adapterErr
	}
	if errors.Is(err, context.Canceled) {
		return &AdapterError{Kind: Canceled, Err: context.Canceled}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return &AdapterError{Kind: Timeout, Err: context.DeadlineExceeded}
	}
	if apierrors.IsForbidden(err) {
		return &AdapterError{Kind: PermissionDenied, Err: err}
	}
	if apierrors.IsUnauthorized(err) {
		return &AdapterError{Kind: UnauthorizedCredential, Err: err}
	}
	if apierrors.IsNotFound(err) {
		return &AdapterError{Kind: NotFound, Err: err}
	}
	if apierrors.IsTimeout(err) || apierrors.IsServerTimeout(err) {
		return &AdapterError{Kind: Timeout, Err: err}
	}
	if apierrors.IsTooManyRequests(err) {
		return &AdapterError{Kind: RateLimited, Err: err}
	}
	if apierrors.IsResourceExpired(err) {
		return &AdapterError{Kind: InvalidPageToken, Err: err}
	}
	if apierrors.IsServiceUnavailable(err) || apierrors.IsInternalError(err) {
		return &AdapterError{Kind: Unavailable, Err: err}
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		kind := ConnectionFailure
		if netErr.Timeout() {
			kind = Timeout
		}
		return &AdapterError{Kind: kind, Err: netErr}
	}
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		kind := ConnectionFailure
		var tlsErr interface{ Timeout() bool }
		if errors.As(err, &tlsErr) {
			kind = TLSValidation
		}
		if urlErr.Err != nil && (contains(urlErr.Err.Error(), "tls:") || contains(urlErr.Err.Error(), "x509:")) {
			kind = TLSValidation
		}
		return &AdapterError{Kind: kind, Err: fmt.Errorf("transport failure")}
	}
	return &AdapterError{Kind: UnexpectedResponse, Err: fmt.Errorf("unexpected Kubernetes API failure")}
}

func contains(value, part string) bool {
	for i := 0; i+len(part) <= len(value); i++ {
		if value[i:i+len(part)] == part {
			return true
		}
	}
	return false
}
