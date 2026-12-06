# CLOUDMESH — Phase 9 Mapping Configuration Specification

## Status

Newly proposed Phase 9 format and lifecycle, preserving the previously approved operator-managed authority.

## 1. Format recommendation

Use a local operator-managed YAML file, read only by the BFF, with atomic replacement by the local operator. YAML provides reviewable structure and is already a practical Kubernetes-oriented format.

Proposed conceptual shape:

```yaml
version: 1
entries:
  - issuer: "https://localhost:<KEYCLOAK_PORT>/realms/cloudmesh-local"
    subject: "opaque-subject"
    visibleNamespaces:
      - "team-a"
    workloadNamespaces:
      - "team-a"
```

This is not a deployed database schema and contains no production credentials.

## 2. Identity key

The exact composite key is:

```text
(issuer, subject)
```

Issuer and subject are exact strings. No normalization or account linking is allowed.

## 3. Entry semantics

- `issuer`: non-empty exact configured issuer
- `subject`: non-empty exact OIDC subject
- `visibleNamespaces`: unique Kubernetes namespace names
- `workloadNamespaces`: unique Kubernetes namespace names

No role claims are accepted. Namespace visibility does not imply workload access.

## 4. Validation

The provider validates the entire document before activation:

- YAML or JSON parse success
- exact supported `version`
- no unknown top-level fields
- required fields present
- issuer matches configured issuer
- subject non-empty
- no duplicate `(issuer, subject)` entries
- no duplicate namespace within each set
- no namespace mixed as Unicode or non-DNS-1123 label
- namespace length 1–63
- workload and visibility lists are arrays of strings
- no null or empty entries

Unknown top-level fields and unknown entry fields should reject the source. Silently ignoring malformed policy is unsafe.

## 5. Duplicate detection

Duplicate principal entries invalidate the entire mapping source. The implementation must not merge or choose the first entry.

Duplicate namespace entries within a set should also invalidate that source.

## 6. Reload and freshness

The provider loads and validates the source on every protected request. No authorization cache is allowed.

A future provider may keep a last-known-good snapshot after startup, but an unreadable or invalid new file must deny requests, not silently activate partial policy. The safest Phase 9 behavior is to treat source read/parse/validation failure as unavailable and fail closed for all authorization decisions.

## 7. Atomic updates

Operator updates should:

1. write a complete temporary file
2. validate locally
3. atomically rename to the active path
4. return on success

Application startup should not partially apply a mapping source.

## 8. Missing entry behavior

A valid source with no entry for the principal returns:

- empty namespace visibility
- no workload grants

This is ordinary no-access behavior, not source failure.

## 9. Configuration failure behavior

Missing file, unreadable file, parse failure, validation failure, duplicate entry, or source outage returns `authorization-source-unavailable` and prevents adapter calls.

No internal path, contents, or namespace values should appear in logs or Problem Details.

## 10. Operational documentation

Document a local restricted directory and file permissions. The application runtime should not modify or write the mapping. Keep example subjects and namespace names synthetic. Do not use environment variables for the complete policy.

## 11. Alternatives

- PostgreSQL: rejected until a demonstrated durable metadata requirement exists.
- Environment-variable JSON/YAML: rejected because it is less maintainable and risks secret/config tooling exposure.
- Database-backed authority: rejected because it would replace the approved operator-managed file source.
- Authorization cache: rejected.
