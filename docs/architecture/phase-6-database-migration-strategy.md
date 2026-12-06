# CLOUDMESH — Phase 6 Database Migration Strategy

## Status

This document defines the migration strategy for a future PostgreSQL metadata layer only. It does not install dependencies or execute migrations.

## 1. Design goal

The migration strategy must support a small, maintainable PostgreSQL metadata layer while preserving the approved architecture boundary:

- no production deployment
- no automatic destructive synchronization
- no metadata duplication beyond the justified minimum
- no secrets or Kubernetes material stored in the database
- no implementation claims before the required runtime phase

## 2. Recommended migration tool

Recommended tool: `golang-migrate/migrate` (Go-compatible, widely used, and appropriate for a Go BFF implementation).

Rationale:

- works well with Go projects
- versioned migration files are straightforward to review
- supports rolling forward migration workflows
- maintains explicit migration ownership and reviewability

Alternative considered: ORM migration tooling. Rejected because it adds abstraction overhead and is not necessary for the approved MVP metadata boundary.

## 3. Migration principles

- migrations are versioned and explicit
- each migration is small and reviewable
- migrations are designed for forward-only controlled upgrades
- destructive operations require explicit owner review and are not the default strategy
- migrations are never executed against a production or external environment in this phase
- startup failure should occur when the application requires a newer schema and the database is incompatible

## 4. Migration naming and organization

Suggested structure:

```text
internal/db/migrations/
  000001_create_identity_principal.up.sql
  000001_create_identity_principal.down.sql
  000002_create_namespace_visibility_mapping.up.sql
  000002_create_namespace_visibility_mapping.down.sql
  000003_create_workload_access_mapping.up.sql
  000003_create_workload_access_mapping.down.sql
```

Naming rules:

- migration IDs are monotonically increasing and explicit
- use the library's pair convention, for example `000001_create_identity_principal.up.sql` and `000001_create_identity_principal.down.sql`
- names describe schema purpose, not implementation history
- each file is small and focused on a single change
- reversible migration support is included for local recovery only, not as a default production workflow

## 5. Migration ordering

The migration ordering should follow schema dependency order:

1. identity tables
2. namespace visibility tables
3. workload grant tables
4. optional audit/config tables

This prevents orphaned relations and keeps the database schema consistent with the logical model. Down migrations should run in strict reverse dependency order: optional audit/config tables first, then workload grants, namespace visibility, and identity last. Never run an identity down migration before dependent grant mappings are removed.

## 6. Transaction behavior

Each migration should execute in a transaction where supported by the database engine. For PostgreSQL, transactional migration support is appropriate for additive schema changes.

Migration rules:

- no partial schema changes when a migration fails
- avoid destructive actions unless an explicit rollback path is prepared and reviewed
- use `CREATE INDEX CONCURRENTLY` only with a deliberate operational plan outside the default local MVP flow

## 7. Rollback and recovery policy

Rollback is a recovery tool, not the normal lifecycle path.

Recommended policy:

- maintain explicit `down` migrations for local development only
- do not rely on automatic rollback for live or shared environment protection
- keep a backup or restore point before any structural change
- require explicit owner approval for destructive schema changes

## 8. Startup behavior and compatibility

The application should fail closed when the required schema is not available or incompatible.

Startup behavior for the future runtime should be:

- read schema version metadata
- verify required tables exist and match the expected version
- reject startup when required migration state is missing or incompatible
- do not silently create tables with automatic schema inference
- do not silently accept an outdated schema for authorization-related tables

This preserves safety and avoids a permissive migration posture.

## 9. Database initialization and safe local development workflow

Database initialization should create an empty database and apply the versioned migration set explicitly. The application must not infer or create tables at startup. Each local database should be isolated and reset through an owner-approved local workflow, never by automatic destructive synchronization.

Local development should:

- use an isolated local PostgreSQL instance
- keep credentials in secure local environment settings only
- not store secrets in repository files
- track schema change history in versioned SQL files
- run migration validation before integration tests
- use a freshly created disposable PostgreSQL test database for migration and repository tests
- run migrations up, execute schema/constraint assertions, and optionally run down migrations
- never point test credentials or test scripts at an external or production database

The design explicitly prohibits destructive automatic sync as a production migration strategy.

## 10. Testing requirements for migration design

The future implementation should test:

- migration up path
- migration down path where applicable
- duplicate constraint behavior
- referential integrity
- migration ordering
- schema compatibility failure startup behavior
- database outage/startup fail-closed behavior
- repository transaction rollback behavior
- SQL injection resistance with deliberately malicious string inputs

These are design-test requirements, not runtime claims.

## 11. Security requirements

Migration and runtime database privileges should be separated where practical:

- migration role: schema creation, index creation, DDL changes
- application role: read/write only for required tables
- no application role should have broad administrative privileges

In addition:

- always use TLS for non-local database traffic
- keep connection strings out of logs
- never log raw sensitive metadata values
- never permit unparameterized SQL or raw string interpolation for user-supplied values
- fail closed when the database is unavailable or unreadable

## 12. Operational failure handling

When PostgreSQL is unavailable:

- do not convert a database outage into a successful empty response
- do not bypass authentication or authorization
- do not leak database error details
- return a sanitized Problem Details failure

This design must not weaken the authorization and session boundaries already approved in Phase 1, Phase 4, and Phase 5.

## 13. Deferred decisions

The following remain deferred until a later implementation milestone with explicit approval:

- whether PostgreSQL is actually required for the MVP metadata layer
- exact local instance name, port, and environment configuration
- whether audit metadata will be retained beyond local development
- whether the mapping authority remains file-based or transitions to a DB-backed metadata source
- retention policy for audit rows and grant records

## 14. Summary

This migration strategy favors explicit, versioned, reviewable schema changes and intentionally avoids destructive or automatic schema synchronization. It remains compatible with the approved architecture and protects the system from silent fail-open conditions while preserving the narrow local-only MVP scope.
