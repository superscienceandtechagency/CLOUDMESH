# CLOUDMESH - Phase 11 Test Matrix

## Executed Coverage

The HTTP suite covers authorized Deployment and Service DTO responses, cross-resource cursor rejection, authorization denial, mapping failure, Kubernetes Forbidden, and invalid pagination. Kubernetes adapter tests cover Deployment and Service continuation propagation.

## Authentication

- Missing Deployment session;
- missing Service session;
- invalid or expired session;
- valid cookie session;
- Bearer-only request.

All unauthenticated or invalid sessions must stop before authorization and adapter calls.

## Authorization

- authorized namespace for Deployment;
- authorized namespace for Service;
- unauthorized namespace for each endpoint;
- unmapped principal;
- malformed mapping;
- unavailable mapping;
- authorization revocation between pages.

Every denied request must leave the corresponding adapter call count unchanged.

## Deployment Collection

- successful collection;
- empty collection;
- multiple deployments;
- desired/ready/available/updated replica mapping;
- desired replicas default behavior;
- Kubernetes Forbidden;
- Kubernetes credential rejection;
- API unavailable;
- timeout;
- context cancellation;
- DTO leakage prevention.

## Service Collection

- successful collection;
- empty collection;
- multiple services;
- ClusterIP mapping;
- NodePort mapping;
- LoadBalancer mapping;
- ExternalName mapping;
- unknown service type mapping to `Other`;
- port name, port, and protocol mapping;
- Kubernetes Forbidden;
- Kubernetes credential rejection;
- API unavailable;
- timeout;
- context cancellation;
- DTO leakage prevention.

## Pagination

- default limit 50;
- maximum limit 200;
- limit above 200;
- invalid or duplicate limit;
- first Deployment page;
- subsequent Deployment page;
- first Service page;
- subsequent Service page;
- Deployment cursor rejected by Service endpoint;
- Service cursor rejected by Deployment endpoint;
- malformed, expired, and tampered cursor;
- namespace mismatch;
- cluster mismatch;
- principal/session mismatch;
- limit mismatch;
- authorization revoked between pages;
- no successful empty response for pagination errors.

## DTO Security

Deployment tests must prove absence of Pod templates, selectors, raw status/spec, container commands, environment values, Secret references, labels, annotations, and raw metadata.

Service tests must prove absence of raw selectors, ClusterIP or external networking details not in the allowlist, raw spec/status, labels, annotations, and internal metadata.

## HTTP Contract

Tests must verify:

- exact HTTP method and path;
- only `limit` and `pageToken` query parameters;
- `items` always present;
- `nextPageToken` omitted on final pages;
- `application/json` success content;
- `application/problem+json` failures;
- cookie-only security;
- exactly four approved routes.
