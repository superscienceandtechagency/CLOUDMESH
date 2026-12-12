# CLOUDMESH — Phase 13 Migration Strategy

## Status

No PostgreSQL migration is required or created.

## 1. Current migration requirement

No database schema exists and no database migration framework is needed for the approved MVP.

Application compatibility is governed by:

- Go source and tests;
- configuration validation;
- authorization mapping file format `version: 1`;
- OpenAPI 3.1.1.

## 2. Conditional future strategy

PostgreSQL migration work must begin only after an explicit future persistence requirement passes the justification criteria in `phase-13-postgresql-justification.md`.

The future strategy should use:

- monotonically ordered SQL migrations;
- forward migrations in transactions;
- explicit migration version records;
- application startup compatibility checks;
- separate migration and application database roles;
- reversible local-development migrations;
- backup or restore points before destructive changes;
- no automatic destructive schema synchronization;
- a disposable PostgreSQL test instance.

## 3. Authorization migration rule

Authorization data must not migrate silently to PostgreSQL and become a second authority.

If a database-backed mapping replaces the file authority, the change requires:

- an approved architecture decision;
- exact `(issuer, subject)` preservation;
- full-source validation;
- atomic publication or transaction;
- revocation behavior;
- fail-closed database outage behavior;
- removal of stale file or database assumptions;
- positive and negative migration tests.

## 4. Session migration rule

If durable sessions are later added:

- migration must not import OIDC tokens or browser secrets;
- opaque identifiers must remain protected;
- idle and absolute expiry must be enforced atomically;
- logout revocation must work across processes;
- database outage must fail closed;
- concurrent resolution and revocation must be transaction-safe.

## 5. Rollback

With no database in the MVP, no rollback migration exists.

For a future implementation, rollback should be recovery-oriented and owner-approved, not an automatic fallback that weakens authorization.

## 6. Prohibited migration behavior

Do not:

- install PostgreSQL in this phase;
- create migration files;
- add database dependencies;
- add organization tables;
- seed authorization grants from an external identity source;
- infer authorization from email or display name;
- execute migrations against a real cluster or production environment.

## 7. MVP migration status

There is no PostgreSQL migration to create or execute. The no-database decision is complete and requires no runtime migration work.
