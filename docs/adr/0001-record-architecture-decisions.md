# 0001. Record architecture decisions

- Status: Accepted
- Date: 2026-12-22

## Context

Decisions about structure, conventions and security were spread across the security
plan, `AGENTS.md`, commit messages and conversations. It was hard to know *why* things
are the way they are.

## Decision

Record each significant decision as a short Architecture Decision Record in `docs/adr`,
numbered sequentially, with the sections Status, Context, Decision and Consequences.
A superseded ADR is not deleted: its status changes to `Superseded by NNNN`.

## Consequences

- New decisions get an ADR in the same change that applies them.
- `AGENTS.md` stays the source of truth for day-to-day rules; ADRs explain why.
