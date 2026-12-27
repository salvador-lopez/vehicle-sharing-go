# 0017. Versioning: public API and one release per security phase

- Status: Accepted
- Date: 2026-12-27

## Context

The project is tagged with SemVer (`v1.0.0` … `v1.2.0`, `v2.0.0-rc.1`), but nothing says
what the public API is, so there is no rule to decide whether a change needs a major,
a minor or a patch. The [security plan](../security/plan.md) still has ten phases to go,
and several of them change how clients, operators and event consumers interact with the
services. A release candidate per finished piece of work would also be misleading: an
`rc` says "this is the release unless bugs appear", which isn't true while phases remain.

## Decision

- The public API is:
  - the **REST API**: routes, request and response payloads (the JSON Schemas of
    [ADR 0014](0014-json-schema-rest-contracts.md)), status codes and transport;
  - the **event contract** on Kafka: topic, payload format and headers;
  - **how the services are run**: CLI commands and flags, YAML configuration keys and
    the infrastructure they require (e.g. TLS on MySQL, Redis or Kafka).
- Not part of the public API:
  - the Go API of `pkg/` and `app/`: the module paths (`vehicle-sharing-go/...`) can't
    be fetched with `go get`, and only this repository uses them through `go.work`;
  - dev tooling: Makefile targets, `docker-compose.yml`, dev certificates.
- `v2.0.0` is released when Phase 2 is finished; `v2.0.0-rc.1` stays as it is and no
  more release candidates are cut.
- Every finished security phase is released as a **minor** (`v2.1.0`, `v2.2.0`, …), with
  the phase as the scope of its release notes. Fixes between phases are patches.
- A phase adds its security **opt-in**: new flags or configuration keys whose default
  keeps the current behaviour (e.g. client authentication off, signatures verified in
  `warn` mode, a plaintext listener kept next to the TLS one, YAML secrets as a deprecated
  fallback).
- Turning the secure behaviour into the default, and removing the insecure modes, is
  grouped into a **planned major** (`v3.0.0`) instead of being spread over the phases.
- A change that can't be made opt-in (e.g. encrypting the payload of an existing event
  type) needs a new contract next to the old one (a new event version or topic), or it
  brings that major forward.
- Each phase in the plan states whether it is breaking and how it stays opt-in, before
  it is implemented.
- Root tags (`vX.Y.Z`) are project milestones; they don't version the Go modules.

## Consequences

- Release scope and version number follow from the plan, and the breaking-change
  question is answered when a phase is designed, not when it is released.
- Until `v3.0.0`, the defaults stay insecure; the secure setup has to be enabled
  explicitly, and the how-tos must show how.
- Opt-in modes add flags and branches that are tested like any other behaviour, and
  some of them (e.g. the `warn` mode) are removed again in `v3.0.0`.
- A Go module consumer outside the repository would need module tags (`pkg/vX.Y.Z`) and
  a `/v2` module path; that is out of scope until such a consumer exists.

