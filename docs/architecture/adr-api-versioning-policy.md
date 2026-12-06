# ADR: API Versioning Policy for the Initial Contract

**Status:** Accepted by the user

## Context

The approved architecture uses REST + OpenAPI for the local-development MVP. The current approved documents establish no concrete need for independent API consumers or parallel contract versions.

## Decision

The initial REST + OpenAPI contract will use no explicit API versioning.

## Scope and rationale

This decision applies to the initial local-development MVP. Omitting explicit versioning keeps the initial contract simpler while no concrete compatibility requirement has been identified.

## Consequences

If a concrete compatibility requirement emerges, API versioning may be reconsidered. This decision does not claim that versioning will never be needed.

## Unchanged constraints

This decision does not alter authentication, authorization, namespace boundaries, the single-cluster MVP, the approved read-only resource scope, the prohibition on Kubernetes Secret content access or resource mutations, or the local-only/no-production-deployment constraint.

The roadmap remains exactly 16 phases; no phase is added.
