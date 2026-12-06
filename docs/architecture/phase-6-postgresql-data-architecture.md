# CLOUDMESH — Phase 6 PostgreSQL Data Architecture

## Status

Design-only metadata architecture for the approved MVP. This document defines the logical data model and recommended persistence boundaries only. It does not implement PostgreSQL, create database objects, or claim runtime persistence is active.

## 1. Purpose and design intent

The approved CLOUDMESH architecture explicitly does not require a database for the MVP unless a specific metadata category genuinely needs persistence. PostgreSQL should be introduced only if it satisfies a documented product or operational need and remains compatible with the single-cluster, local-only, read-only design.

The Phase 6 data architecture therefore follows the least-surprise rule:

- keep Kubernetes runtime data in the Kubernetes API and the adapter boundary
- keep application metadata local and intentional
- avoid storing raw Kubernetes resources, Secrets, or tokens
- treat PostgreSQL as a metadata store only, not as a mirror of cluster state

## 2. Data persistence principles

1. Persist only data with a clear, justified operational purpose.
2. Never persist OIDC tokens, refresh tokens, access tokens, session secrets, API keys, or kubeconfig data.
3. Never persist Kubernetes Secret content or raw resource payloads.
4. Keep the identity key as the exact validated `(issuer, subject)` pair.
5. Do not use email, username, or display name as identity keys.
6. Distinguish metadata persistence from live cluster state retrieval.
7. Treat authorization mapping data as authoritative local operator-managed configuration, not as a database-backed replacement for the server-managed mapping source.
8. Prefer local file-based config for the MVP authority source, unless a specific justification later requires DB-backed metadata.
9. Do not introduce a database merely because PostgreSQL is available or assumed to be necessary.

## 3. Metadata categories analysis

### 3.1 Needed persistence categories

The following categories may justify persistence in PostgreSQL, but only if a later product need is explicitly accepted:

- application user identity records for the validated OIDC principal
- server-managed authorization mapping records
- namespace visibility grants
- workload grant records
- audit/event metadata for approved local operational oversight
- configuration metadata for approved local admin settings

### 3.2 Not justified for MVP persistence

The following categories are explicitly not justified for PostgreSQL in the approved MVP scope:

- Kubernetes resource objects
- Pod manifests or live deployment specs
- Secret contents or Secret references
- kubeconfig data
- raw OIDC tokens or generated browser session values
- session records or cookie identifiers if the approved MVP retains in-memory server sessions
- raw metadata from upstream Kubernetes API objects beyond the allowlisted DTO model

Session metadata is not persisted by default: the approved architecture permits an in-memory session store, and PostgreSQL would not improve its cryptographic or OIDC trust properties. If a shared or durable session store becomes an explicit later requirement, it requires a separate security and retention design covering opaque identifiers and revocation; it must not store OIDC tokens or cookie values as secrets in application logs or Kubernetes metadata.

## 4. Recommended default for MVP

Recommended default posture:

- keep the authoritative server-managed mapping in a local, operator-managed file or equivalent configuration source
- keep PostgreSQL out of the critical path unless a later phase proves a durable metadata need
- avoid a database-backed authorization schema unless the later implementation explicitly requires it

This default preserves the Phase 5 authorization design and avoids adding complexity to the MVP.

## 5. Logical model

The following entities are proposed metadata structures only, not implemented database objects and not a replacement for the Phase 5 operator-managed mapping authority. The MVP should not create or depend on them until a concrete persistence need is separately approved. Any future authorization use must retain the file-based authority unless that authority decision is explicitly changed.

The recommended logical model is minimal and intentionally metadata-focused.

### 5.1 `identity_principal`

Purpose:

- represent the exact validated OIDC principal used for application access

Attributes:

- `principal_id` UUID or stable surrogate key
- `issuer` TEXT NOT NULL
- `subject` TEXT NOT NULL
- `created_at` TIMESTAMPTZ NOT NULL
- `updated_at` TIMESTAMPTZ NOT NULL

Constraints:

- unique `(issuer, subject)`
- `issuer` and `subject` non-empty
- no email, username, display name as alternate identity keys

Indexes:

- unique index on `(issuer, subject)`

Sensitive classification:

- medium; not a secret, but identity metadata still requires protection

### 5.2 `namespace_visibility_mapping`

Purpose:

- store authorized visible namespace candidates per principal

Attributes:

- `mapping_id` UUID
- `principal_id` UUID NOT NULL
- `namespace_name` TEXT NOT NULL
- `created_at` TIMESTAMPTZ NOT NULL
- `updated_at` TIMESTAMPTZ NOT NULL

Constraints:

- foreign key to `identity_principal(principal_id)`
- unique `(principal_id, namespace_name)`
- `namespace_name` must satisfy a validated namespace pattern

Indexes:

- index on `(principal_id, namespace_name)`

Sensitive classification:

- high; it defines access visibility metadata

### 5.3 `workload_access_mapping`

Purpose:

- store authorized workload namespaces per principal

Attributes:

- `mapping_id` UUID
- `principal_id` UUID NOT NULL
- `namespace_name` TEXT NOT NULL
- `created_at` TIMESTAMPTZ NOT NULL
- `updated_at` TIMESTAMPTZ NOT NULL

Constraints:

- foreign key to `identity_principal(principal_id)`
- unique `(principal_id, namespace_name)`
- `namespace_name` validated as namespace name

Indexes:

- index on `(principal_id, namespace_name)`

Sensitive classification:

- high; it authorizes workload requests

### 5.4 `app_config_record`

Purpose:

- store approved operational metadata for the application, if justified later

Attributes:

- `config_key` TEXT PRIMARY KEY
- `config_value` JSONB or TEXT
- `updated_at` TIMESTAMPTZ

Constraints:

- no secrets or connection strings stored as plain config
- no kubeconfig, tokens, or lifecycle secrets retained

Sensitive classification:

- medium to high depending on value

### 5.5 `app_audit_event`

Purpose:

- persist local admin/audit metadata only if approved and necessary

Attributes:

- `event_id` UUID
- `principal_id` UUID NULL
- `event_type` TEXT NOT NULL
- `event_summary` TEXT
- `occurred_at` TIMESTAMPTZ NOT NULL

Constraints:

- `principal_id` nullable to allow system events
- no raw tokens, cookies, or secret values stored

Indexes:

- index on `(occurred_at, event_type)`

Sensitive classification:

- medium; redact all client-supplied or secret-bearing data

## 6. Proposed physical PostgreSQL schema

This is a logical design; it is not an implemented schema. The physical schema should use the PostgreSQL types below.

```sql
CREATE TABLE identity_principal (
    principal_id UUID PRIMARY KEY,
    issuer TEXT NOT NULL,
    subject TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_identity_principal UNIQUE (issuer, subject),
    CONSTRAINT chk_identity_issuer_nonempty CHECK (length(trim(issuer)) > 0),
    CONSTRAINT chk_identity_subject_nonempty CHECK (length(trim(subject)) > 0)
);

CREATE TABLE namespace_visibility_mapping (
    mapping_id UUID PRIMARY KEY,
    principal_id UUID NOT NULL REFERENCES identity_principal(principal_id) ON DELETE CASCADE,
    namespace_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_visibility UNIQUE (principal_id, namespace_name),
    CONSTRAINT chk_visibility_ns CHECK (
        length(namespace_name) BETWEEN 1 AND 63
        AND namespace_name ~ '^[a-z0-9]([-a-z0-9]*[a-z0-9])?$'
    )
);

CREATE TABLE workload_access_mapping (
    mapping_id UUID PRIMARY KEY,
    principal_id UUID NOT NULL REFERENCES identity_principal(principal_id) ON DELETE CASCADE,
    namespace_name TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_workload UNIQUE (principal_id, namespace_name),
    CONSTRAINT chk_workload_ns CHECK (
        length(namespace_name) BETWEEN 1 AND 63
        AND namespace_name ~ '^[a-z0-9]([-a-z0-9]*[a-z0-9])?$'
    )
);

CREATE TABLE app_config_record (
    config_key TEXT PRIMARY KEY,
    CONSTRAINT chk_app_config_key_nonempty CHECK (length(trim(config_key)) > 0),
    config_value JSONB,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE app_audit_event (
    event_id UUID PRIMARY KEY,
    principal_id UUID NULL REFERENCES identity_principal(principal_id) ON DELETE SET NULL,
    event_type TEXT NOT NULL,
    event_summary TEXT,
    CONSTRAINT chk_app_audit_event_type_nonempty CHECK (length(trim(event_type)) > 0),
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

## 7. Indexing and retention strategy

Recommended indexes:

- unique index on `(issuer, subject)`
- index on `namespace_visibility_mapping(principal_id, namespace_name)`
- index on `workload_access_mapping(principal_id, namespace_name)`
- index on `app_audit_event(occurred_at, event_type)`

Retention:

- keep application metadata bounded to the approved MVP access and local-only context
- set audit retention policy only if a real operational need is accepted
- remove or archive stale grant rows via a documented admin process
- never keep raw tokens or Secrets in metadata tables

## 8. Security and integrity requirements

- all queries must be parameterized
- no dynamic SQL unless strictly justified and validated
- no raw trusted input values included in SQL strings
- no email, username, or display name used as an identity key
- no raw credentials or connection strings logged
- duplicate access records rejected by unique constraints
- namespace values validated before insertion
- referential integrity enforced with foreign keys
- all writes should occur through explicit repository boundaries

## 9. ER diagram

```mermaid
erDiagram
    IDENTITY_PRINCIPAL ||--o{ NAMESPACE_VISIBILITY_MAPPING : has
    IDENTITY_PRINCIPAL ||--o{ WORKLOAD_ACCESS_MAPPING : has
    IDENTITY_PRINCIPAL ||--o{ APP_AUDIT_EVENT : triggers
```

## 10. Runtime implementation status

This architecture is design-only and not implemented in the current repository. It remains a specification and expected phase boundary for a future runtime implementation.

## 11. Alternatives considered

### Option A: Store authorization mapping directly in PostgreSQL as the source of truth

Rejected as the initial default because the approved Phase 5 architecture already treats the server-managed mapping as an authoritative local configuration source, and a database is not required for the MVP.

### Option B: Store live Kubernetes objects in PostgreSQL

Rejected because the design requires live Kubernetes data to be retrieved via direct API adapter access rather than mirrored into a metadata store.

### Option C: Store tokens or kubeconfig in PostgreSQL

Rejected because this would violate the approved security model and would expose sensitive data outside the required security boundary.

## 12. Summary

The correct default for CLOUDMESH Phase 6 is a minimal metadata model that stores only identity and access metadata when a real product need is identified. The design intentionally avoids storing live cluster objects, tokens, or secret-bearing data.

This keeps the architecture aligned with the approved read-only single-cluster MVP and avoids overengineering the data layer before implementation is actually approved.
