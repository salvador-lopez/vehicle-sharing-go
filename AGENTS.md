# Agent Guidelines

## TDD Workflow

All development **must** follow a strict Red → Green → Refactor cycle. Never write production code before a failing test exists.

### Steps (in order, no skipping)

1. **Red** — Write **one** failing test that captures the intended behaviour (see [One test per Red step](#one-test-per-red-step)). Run the tests and confirm the new test fails (and only the new test fails). **Stop and ask the user to review the failing test before proceeding.**

2. **Green** — Write the *minimum* code required to make the failing test pass. No gold-plating. Run the tests and confirm all tests are green. **Stop and ask the user to review the implementation before proceeding.**

3. **Refactor** — Clean up both the production code and the test code (remove duplication, improve naming, simplify logic). Tests must remain green throughout. Run the mutation sweep on the packages the cycle changed (see [Mutation testing](#mutation-testing)). **Stop and ask the user to review the refactored code before considering the task done.**

> At every stage, wait for explicit user approval before moving to the next step.

### One test per Red step

- Each cycle adds exactly **one** new test function (or one new case in an existing table-driven test). Never write several tests, or a whole table of cases, in one Red step.
- Pick the next test so that it fails for a reason the current production code doesn't cover yet. A test that would pass as soon as it's written doesn't belong in a Red step.

### Every exported function is tested with all its cases

- Tests always go through the exported API. Each exported function must be tested with **all** its cases (success and every error), even when the behaviour lives in private code shared with other exported functions **of the same package**. Never rely on another function's tests to cover it.
- This doesn't extend to other packages. Behaviour that a function gets from another package (e.g. `pki` validating a common name) is tested in that package. The calling function only tests what it adds: that the error is propagated with its own context, with **one** case, not one per error of the other package.
- Cases already provided by shared code would pass as soon as they are written, so they are not Red steps. Add them as **regression cases** once the function's own Red → Green → Refactor cycles are done: run them, confirm they pass, and stop for review like any other step.
- Every regression case needs a **mutation check**, which replaces the Red step: break the production code that provides the behaviour, run the case and confirm it fails for that reason, then restore the code and confirm everything is green again. Follow the manual procedure in [Mutation testing](#mutation-testing). Never commit a mutation.
- The mutated code must still compile and the case must fail on its assertion. A build error (e.g. an import left unused by the mutation) proves nothing about the test: pick a mutation that keeps the code building, such as changing a message or a condition.

### Never write code that no test requires

- Every piece of **logic** must be required by a test that is currently failing. Logic means validation, branches, fallbacks and features.
- Do **not** add logic "for later". It is added only in the Green step of the cycle whose failing test exercises it.
- **Errors returned by calls are the exception.** Never ignore them (`x, _ := f()`, `_ = f()`).
  - Always propagate them, wrapped with context: `return fmt.Errorf("issuing root CA: %w", err)`.
  - This applies even when the error cannot happen today, for example a call with constant input or a `crypto/rand` failure. An ignored error is a hidden assumption about another package, and it turns into a silent bug or a nil-pointer panic if that package changes.
  - Reachable error paths still go through Red → Green like any other behaviour.
- Coverage must be 100% except for these unreachable `return err` branches. List them explicitly whenever coverage is reported.
- **Config pass-through is the other exception.** Copying a config field into a dependency's config without any branch is allowed without a dedicated test when its effect can't be observed without adding test-only API. An example is `bootstrap.Config.LogQueries` mapped to `gormpkg.Config.LogQueries`. The behaviour it enables must be tested where the branch lives, and the pass-through is verified manually.
- Work in progress is expected to be incomplete. The remaining behaviour appears as its test cases are added.

### Mutation testing

Two complementary checks ([ADR 0018](docs/adr/0018-mutation-testing-manual-per-case-gremlins-sweep.md), how-to in [`docs/howto/mutation-testing.md`](docs/howto/mutation-testing.md)):

- **Per-case check (manual)** — proves that one regression case catches its mutation. Never use scripts, `sed` or other hidden edits; every step must be visible in the review:
  1. Make the mutation with a normal file edit.
  2. Show it with `git --no-pager diff`.
  3. Run only that case: `CGO_ENABLED=1 go test -tags=unit -count=1 -run 'TestX/case_name' ./path`, and show its assertion failure.
  4. Restore by reverting the edit the same way it was made (a file edit, not `git checkout`: an editor that still holds the mutation in its buffer can write it back after a checkout). Show an empty `git --no-pager diff <file>`, run the package tests green, and check `git status --short` again before committing.
  5. Report the diff and the failure in the review step.
- **Package sweep (Gremlins)** — finds behaviour no test checks.
  - At the Refactor stop, sweep the packages the cycle changed: `make mutation-test MODULE=pkg|app/inventory PKG=...` (add `MUTATION_TAGS=integration` for packages covered by integration tests).
  - At the end of each phase, sweep every module: `make mutation-test` and `make mutation-test MUTATION_TAGS=integration`.
  - Every `LIVED` or `NOT COVERED` mutant gets a test (through the TDD workflow), or is listed in the review with the reason it stays.
  - Report `TIMED OUT` / `RUN TIMED OUT` mutants too: the tests only caught them by hanging.
  - A `KILLED` mutant only means *some* test caught it. It never replaces the per-case check, because the killing test may belong to another function.
- Gremlins is pinned in the module Makefiles; never install or run another version.
- When an integration suite is added for a package, add the package to `MUTATION_INTEGRATION_PKGS` in its module's `Makefile`.

---

## Testing Strategy by Package

The project is organized by application contexts under `app/` (one app per context, e.g. `inventory`) and shared reusable packages under `pkg/` (e.g. `database`, `domain`, `message-relay`). Each layer has a dedicated testing approach:

### Coverage Enforcement for Existing Code
- When adding or updating tests for existing production code, run the relevant test command with coverage enabled (e.g. `go test ./... -cover` or a package-scoped equivalent with `-cover`).
- 100% coverage remains mandatory for the impacted `command/` and `projection/` packages. Do not consider the task done until coverage confirms this threshold.

### Synchronising goroutines in tests
- Use `sync.WaitGroup` for signals that carry no data. Use `wg.Go(func() { ... })` + `wg.Wait()` rather than manual `Add`/`Done`.
- When a wait could block forever in the failing case (e.g. "returns when the context is done"), run the test inside `testing/synctest.Test`. If every goroutine in the bubble is blocked, it fails immediately with a deadlock instead of hanging or needing `time.After` timeouts.
- Use channels only when a value or an error has to be passed.

### `pkg/`
- **Unit tests are mandatory for shared libraries under `pkg/`.**
- Test files live alongside the production code (e.g. `pkg/message-relay/source/binlog/redis/state_test.go`).
- Mock external dependencies in unit tests so they do not require running databases, caches, or other services.
- Integration tests are optional for libraries that integrate with databases, caches, or other persistence systems. When added, they exercise the real (or containerised) dependency and complement, rather than replace, unit tests.
- These rules take precedence over the `domain/` and `database/` guidance below for packages under `pkg/`.

### `command/`
- **Coverage target: 100% unit tests.**
- These packages orchestrate domain logic. Test them with unit tests only.
- **Do not mock the `domain/` layer.** Use real domain objects so the unit tests implicitly validate domain behaviour too.
- Test files live alongside the production code (e.g. `command/create_vehicle_test.go`).

### `projection/`
- **Coverage target: 100% unit tests.**
- Projections handle the read side of the CQRS model and do not orchestrate domain logic.
- Test them with unit tests only.
- Test files live alongside the production code (e.g. `projection/get_vehicle_test.go`).

### `domain/`
- No dedicated test suite required.
- Domain behaviour is verified implicitly through the `command/` and `projection/` unit tests.
- Add domain-level tests only when a piece of logic cannot be reached from the layers above.

### `database/`
- Holds persistence implementations (repositories, etc.).
- **Covered by integration tests** that exercise a real (or containerised) database.
- Unit-test only when a piece of logic is clearly independent of the database (e.g. pure query-building helpers).
- **Packages under `database/in-memory/` must be covered by unit tests.** These tests should exercise the in-memory implementation without requiring an external database.

### `handler/`
- Holds HTTP controllers/handlers.
- **Covered by unit tests** that mock the underlying use-case/command/projection dependencies.
- E2E tests may be added in the future but are not required today.
- Test files live alongside the production code (e.g. `handler/create_vehicle_handler_test.go`).

## Integration Tests Policy

- Integration tests are mandatory for integration behavior under `app/`, including but not limited to database persistence and Redis-backed state.
- Under `pkg/`, integration tests are optional for libraries that integrate with databases, caches, or other persistence systems; unit tests remain mandatory.
- Integration tests live in:
  - `app/{context}/test/integration/{bc}/...`, split by bounded context and mirroring the tested package path below `cmd/{bc}` or `internal/{bc}`. For example:
    - `app/inventory/test/integration/vehicle/rest-api/bootstrap` tests `cmd/vehicle/rest-api/bootstrap`;
    - `app/inventory/test/integration/vehicle/database/gorm` tests `internal/vehicle/database/gorm`.
  - `pkg/{name}/test/integration` (for example, `pkg/database/test/integration`, `pkg/message-relay/test/integration`, `pkg/security/test/integration`)
- Test helpers:
  - Generic helpers that don't depend on any context go in `pkg` (for example, `pkg/database/test/integration/gorm.DatabaseSuite`).
  - Helpers tied to one context go in `app/{context}/test/support`. Create it only when a second test needs the helper.
- System tests run the built binaries. They live in `app/{context}/test/system`:
  - `system/{bc}` runs each binary of a bounded context on its own, and also the binaries of that bounded context working together;
  - cross-bounded-context flows go directly under `system/`.
- Coverage target for integration tests is **100%** for the impacted integration package/scope.
- When adding or updating integration tests, run them with coverage enabled and do not consider the task complete until the required 100% coverage is confirmed.

---

## CLI Commands (cobra)

Every executable is a [cobra](https://github.com/spf13/cobra) command.

### Location
- Commands live in the application that runs them: `app/{context}/cmd/...` (e.g. `app/inventory/cmd/vehicle/message-relay`, `app/inventory/cmd/devcerts`).
- `pkg/` only holds reusable libraries, never `main` packages. Shared CLI helpers (e.g. `pkg/cmd.InitConfig`) are the exception because they are libraries too.

### Layout
```
app/{context}/cmd/{name}/
├── main.go        // package main: only calls cmd.Execute()
└── cmd/
    ├── root.go    // rootCmd, Execute(), flags and config initialisation
    └── {sub}.go   // one file per subcommand (e.g. message_relay.go with runCmd)
```
- `Execute()` runs `rootCmd.Execute()` and calls `os.Exit(1)` on error.
- Use `RunE` and return errors; never call `os.Exit` or `log.Fatal` inside a command.
- Set `SilenceUsage: true` on commands whose `RunE` can fail at runtime, so the error is not buried under the usage text.
- Use long flags (`--out`, `--cn`) and call them that way from Makefiles.

### Configuration
- Commands that need configuration files use viper through `pkg/cmd`: `cobra.OnInitialize` + `cmd.InitConfig(cmd.NewConfigYaml(path, name))`, with a committed `{name}.yaml.dist` and a gitignored `{name}.yaml`.
- Commands driven only by flags (e.g. `devcerts`) skip viper and subcommands: a single `rootCmd` with flags and `RunE`.

### Testing
- Commands are thin glue: parse flags/config, build dependencies, call a library. They are not unit tested.
- All logic (parsing, validation, generation) lives in a library package and follows the TDD workflow above (e.g. `devcerts.ParseDNSNames`, `devcerts.WriteChain`).
- Verify commands manually (run them, check exit codes and output) and report how they were verified.

---

## Documentation

- Project documentation lives in [`docs/`](docs/README.md): `architecture/`, `adr/`, `howto/` and `security/`. The root `README.md` only holds the overview, the current status, a quick start and links.
- A significant decision (structure, conventions, technology, security design) gets a new ADR in `docs/adr` in the same change that applies it, and a row in `docs/adr/README.md`. Superseded ADRs are kept with status `Superseded by NNNN`.
- Keep the docs in sync in the same change: architecture pages when components or flows change, how-tos when commands, flags or Makefile targets change, and the status table, progress checklist and `phase-N-*.md` notes in `docs/security` when a security learning phase advances.
- Every service, every suite-level test target (unit, integration, mutation) and every task target (generators, checks) of the root `Makefile` has a GoLand run configuration in `.run/`, listed in `.run/README.md`. Use a native Go configuration (Go Test, Go Application) only when GoLand adds something `make` can't (test tree, Coverage, Debug), and keep its flags and environment in sync with the `make` target; otherwise use a Makefile target configuration.
- Diagrams are Mermaid code blocks inside the Markdown (see `docs/adr/0013-mermaid-for-diagrams.md`); never ASCII art. Directory trees stay as plain text.
- `AGENTS.md` stays the source of truth for development rules; the docs link to it instead of duplicating it.
- After changing any Markdown file, run `make docs-check` from the project root (needs Docker). It must pass: every Mermaid diagram renders and every relative link and anchor resolves.
