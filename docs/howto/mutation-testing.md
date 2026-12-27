# Run mutation tests

Why there are two kinds of mutation check:
[ADR 0018](../adr/0018-mutation-testing-manual-per-case-gremlins-sweep.md). The rules are
in [`AGENTS.md`](../../AGENTS.md#mutation-testing).

## 1. Check one test case by hand

Used for every regression case, in place of its Red step. No scripts and no `sed`: every
step is visible in the review.

1. **Break the behaviour** the case checks with an editor edit. The code must still
   compile: change a message or a condition rather than deleting a line that leaves an
   import unused.
2. **Show the mutation:**

   ```bash
   git --no-pager diff
   ```

3. **Run only that case**, from the module (`pkg` or `app/inventory`):

   ```bash
   CGO_ENABLED=1 go test -tags=unit -count=1 -run 'TestWriteChainFails/server_key_cannot_be_written' ./security/devcerts
   ```

   In `-run`, spaces in a case name become `_`. It must fail on the case's assertion
   (e.g. `require.EqualError`), not with a build error.
4. **Restore and confirm.** Revert the edit the same way it was made, with a file edit.
   Don't rely on `git checkout`: an editor that still holds the mutation in its buffer
   can write it back afterwards (it happened while evaluating Gremlins). Then:

   ```bash
   git --no-pager diff security/devcerts/files.go   # empty
   CGO_ENABLED=1 go test -tags=unit -count=1 ./security/devcerts
   ```

   Check `git status --short` again before committing.

Report the diff, the failure and the empty diff after restoring.

## 2. Sweep packages with Gremlins

[Gremlins](https://github.com/go-gremlins/gremlins) mutates the packages and runs their
tests once per mutant. The Makefiles run the pinned version (`v0.10.2`) with `go run`, so
nothing needs to be installed. Every target generates mocks (and goa code in
`app/inventory`) first.

### Every module (end of a phase)

From the project root, like `make unit-test` and `make integration-test`:

```bash
make mutation-test                            # pkg, then app/inventory, unit tests (~1 min)
make mutation-test MUTATION_TAGS=integration  # integration-covered packages (~1 min, needs the infrastructure)
```

- The unit run mutates `./...` of each module.
- The integration run mutates the packages listed in `MUTATION_INTEGRATION_PKGS` in each
  module's `Makefile`: the packages tested by `test/integration/...`. Add a package there
  when you add an integration suite for it.
- Never mutated: generated code (goa `gen/`, `*_mock.go`), test helpers (`test/`), and in
  `app/inventory` the cobra glue (`cmd/**/cmd/`) and `main.go`, which `AGENTS.md` leaves
  to manual verification.
- The full `app/inventory` unit run also skips `MUTATION_INTEGRATION_PKGS`: those
  packages only have integration tests, so the integration run covers them.

In GoLand, the `mutation-test` and `mutation-test-integration` run configurations run the
same two commands, and `mutation-test[-integration]-pkg` / `-inventory` run them for one
module (see [`.run/README.md`](../../.run/README.md)).

### Some packages (Refactor stop)

```bash
make mutation-test MODULE=pkg PKG=./security/pki
make mutation-test MODULE=pkg PKG="./security/pki ./security/devcerts"
make mutation-test MODULE=app/inventory PKG=./internal/vehicle/command
make mutation-test MODULE=pkg PKG=./security/tlsconfig MUTATION_TAGS=integration
```

`PKG` is relative to the module and accepts several packages and `/...` patterns. From a
module directory, drop `MODULE`: `make mutation-test PKG=./security/pki`.

### Integration runs

With `MUTATION_TAGS=integration`, the tests of the packages that depend on the mutated
ones also run (`--cross-package`), so the tests in `test/integration/...` can kill them,
and coverage is measured on the mutated packages (`--coverpkg`). Unit runs don't do this:
a mutant of `pki` must be killed by the `pki` tests, not by the `devcerts` ones.

- Only mutate packages that integration tests cover. Their unit tests don't run with the
  `integration` tag, so a package swept this way only by accident (e.g. `pki`, used by
  the `tlsconfig` integration tests to build certificates) reports `LIVED` mutants that
  its unit tests do kill.
- In `pkg`, unit tests are mandatory and integration tests optional: read both runs
  together. A mutant `NOT COVERED` by the integration run but `KILLED` by the unit run is
  fine (e.g. `database/gorm` `IsDuplicateEntryErr`).

### Reading the report

```text
        KILLED CONDITIONALS_NEGATION at certificate.go:64:69 [security/pki/certificate.go:issue:CONDITIONALS_NEGATION#2]
         LIVED CONDITIONALS_NEGATION at cmd/root.go:28:38 [cmd/root.go:InitConfig:CONDITIONALS_NEGATION#1]
           not caught by: vehicle-sharing-go/pkg/cmd.TestRootSuite
         -      if err := viper.ReadInConfig(); err == nil {
         +      if err := viper.ReadInConfig(); err != nil {
 RUN TIMED OUT CONDITIONALS_NEGATION at message-relay/source/binlog/mysql/source.go:94:53 [...]

Killed: 11, Lived: 1, Not covered: 0
Timed out: 0, Run timed out: 2, Not viable: 0, Skipped: 0, Errored: 0
```

| Status | Meaning | What to do |
|--------|---------|------------|
| `KILLED` | A test failed with the mutant | Nothing |
| `LIVED` | Every test that runs the line still passed; the diff and the tests are printed | Add a test, or list it with the reason it stays |
| `NOT COVERED` | No test runs the line | Same as `LIVED` |
| `TIMED OUT`, `RUN TIMED OUT` | The tests hung with the mutant | Caught, but check that the test fails on an assertion rather than relying on a hang |
| `NOT VIABLE` | The mutant doesn't compile | Nothing |

`KILLED` only says that *some* test caught the mutant. It doesn't prove that the function
under review tests the behaviour itself: that is what the manual check is for.

To re-run one mutant, pass its ID (the text in brackets) to Gremlins:

```bash
cd pkg
go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2 unleash --tags unit \
  --mutant 'cmd/root.go:InitConfig:CONDITIONALS_NEGATION#1' ./cmd
```

