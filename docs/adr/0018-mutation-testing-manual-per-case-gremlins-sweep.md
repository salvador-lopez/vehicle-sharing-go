# 0018. Mutation testing: a manual check per case and a Gremlins sweep per package

- Status: Accepted
- Date: 2026-12-27

## Context

`AGENTS.md` requires a mutation check for every regression case: break the production
code that provides the behaviour, see the case fail on its assertion, restore the code.
These checks were done with throwaway shell commands (`sed`, ad-hoc scripts) that were
not recorded anywhere, so they couldn't be reviewed or repeated.

We evaluated [Gremlins](https://github.com/go-gremlins/gremlins) `v0.10.2` on `pkg`:

- It runs from `go run` with no install, works with `go.work`, build tags and generated
  mocks, and takes seconds per package. Integration tests in `test/integration/...` can
  kill mutants of the package they test (`--cross-package --coverpkg`).
- Mutants that don't compile are reported as `NOT VIABLE` instead of counted.
- It reports, per mutant, whether **any** test kills it, and can't run a single test.
  Removing the `WriteChain` regression case "server key cannot be written", and even
  every write-failure case of `WriteChain`, left all mutants `KILLED`: the write loop is
  private code shared with `WriteSelfSigned`, whose tests kill the same mutants. That is
  the situation `AGENTS.md` excludes ("never rely on another function's tests").
- Its mutators change conditions, arithmetic and assignments; they can't change an error
  message or remove a statement.
- A first sweep of the rest of `pkg` found a `LIVED` mutant (`pkg/cmd/root.go`, the
  "Using config file" message) and two mutants that make the binlog source tests hang.

Other tools (go-mutesting forks, ooze) share the per-mutant granularity, and the
original go-mutesting is archived.

## Decision

- **Per-case check: manual, with a fixed procedure and no scripts.** Make the mutation
  with an editor edit, show `git diff`, run only that case
  (`go test -tags=unit -run 'TestX/case' ./path`), show its assertion failure, revert
  the edit the same way and show an empty `git diff`. `git checkout` is not enough: while
  evaluating Gremlins, an editor buffer that still held a mutation wrote it back after
  the checkout. The diff and the failure are part of the review step.
- **Package sweep: Gremlins, pinned to `v0.10.2`**, through `make mutation-test`
  (`MODULE` and `PKG` from the root; `MUTATION_TAGS=integration` for integration
  scopes). It runs at the Refactor stop on the packages the cycle changed, and at the
  end of each phase on every module, like `make unit-test`: a unit run of `./...` and an
  integration run of the packages listed in each module's `MUTATION_INTEGRATION_PKGS`.
  Generated code, test helpers, cobra glue and `main` packages are never mutated.
- Every `LIVED` or `NOT COVERED` mutant gets a test, or is listed with the reason it
  stays (as unreachable `return err` branches are listed for coverage). `TIMED OUT` and
  `RUN TIMED OUT` mutants are reported too: the tests caught them by hanging, which is
  worth checking.
- No efficacy threshold: the report is read, not gated.

## Consequences

- Per-case mutations are visible in the review and can be repeated from their diff.
- The sweep finds behaviour no test checks, including cases nobody thought of, at a
  cost of seconds per package.
- Gremlins' `KILLED` doesn't prove that the function under review tests the behaviour
  itself; that still needs the per-case check.
- Upgrading Gremlins means changing the version in both module Makefiles, and adding an
  integration suite means adding its package to `MUTATION_INTEGRATION_PKGS`.
- A whole-module sweep takes about a minute per tag. Without the exclusions, 199 of the
  218 `app/inventory` mutants were `NOT COVERED` noise (goa generated code, cobra glue,
  integration-only packages).
- Open follow-ups from the first full sweeps. Two findings are fixed: the `LIVED`
  mutant in `pkg/cmd/root.go` (the "Using config file" message), and the three
  `RUN TIMED OUT` mutants in `pkg/message-relay/source/binlog/mysql/source.go`. For the
  latter, the checkpoint-error unit test now runs in `testing/synctest`, and the
  integration test fails as soon as `Run` returns before streaming.
  - Accepted in the integration sweep of `source.go`: the checkpoint-error branches
    (`:94` `NOT COVERED`, `:123` `LIVED`). The in-memory state handler never fails, and
    the unit sweep kills both.
  - `NOT COVERED` by unit tests in `app/inventory`: `cmd/vehicle/message-relay/relay`
    (`EventHandler`, `EventMapper`, 16 mutants), `cmd/vehicle/message-relay/dispatcher/kafka`
    (3) and `internal/vehicle/domain/vin.go` (1).

