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

## 2. Sweep a package with Gremlins

[Gremlins](https://github.com/go-gremlins/gremlins) mutates the package and runs its tests
once per mutant. The Makefiles run the pinned version (`v0.10.2`) with `go run`, so
nothing needs to be installed.

From the project root:

```bash
make mutation-test MODULE=pkg PKG=./security/pki
make mutation-test MODULE=pkg PKG="./security/pki ./security/devcerts"
make mutation-test MODULE=app/inventory PKG=./internal/vehicle/command
```

From a module, without `MODULE`: `make mutation-test PKG=./security/pki`.

`PKG` is relative to the module and accepts several packages and `/...` patterns. The
target generates mocks (and goa code in `app/inventory`) first.

### Integration scopes

Packages covered by integration tests (`database/`, `tlsconfig`) are mutated while the
tests in `test/integration/...` run. Start the [infrastructure](dev-environment.md) first:

```bash
make mutation-test MODULE=pkg PKG=./security/tlsconfig MUTATION_TAGS=integration
make mutation-test MODULE=app/inventory PKG=./internal/vehicle/database/gorm MUTATION_TAGS=integration
```

With `MUTATION_TAGS=integration`, the tests of the packages that depend on `PKG` also run
(`--cross-package`) and coverage is measured on `PKG` (`--coverpkg`). Unit runs don't do
this: a mutant of `pki` must be killed by the `pki` tests, not by the `devcerts` ones.

List only packages that integration tests cover. Their unit tests don't run with the
`integration` tag, so a package swept this way only by accident (e.g. `pki`, used by the
`tlsconfig` integration tests to build certificates) reports `LIVED` mutants that its unit
tests do kill.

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

