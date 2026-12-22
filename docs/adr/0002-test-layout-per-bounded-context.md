# 0002. Test layout per bounded context

- Status: Accepted
- Date: 2026-12-22

## Context

`app/inventory/test/integration` held the integration tests of the whole inventory
context. Binaries and internal code are already split by bounded context
(`cmd/vehicle/...`, `internal/vehicle/...`), so adding a second bounded context would
make tests collide (for example two `bootstrap` tests). System tests that run the built
binaries are also planned.

## Decision

Keep one `test/` folder per context and split it by bounded context:
- `app/{context}/test/integration/{bc}/...`, mirroring the tested package path below
  `cmd/{bc}` or `internal/{bc}`;
- `app/{context}/test/support` for helpers tied to the context, created only when a
  second test needs them; generic helpers go to `pkg`;
- `app/{context}/test/system/{bc}` for each bounded context's binaries, alone and
  together, and `app/{context}/test/system` for cross-bounded-context flows.

## Consequences

- Test paths are predictable from the code path.
- Context-specific helpers don't leak into `pkg`.
- The rule is documented in `AGENTS.md` (Integration Tests Policy).
