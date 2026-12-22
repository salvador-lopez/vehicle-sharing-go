# 0003. Cobra for every executable

- Status: Accepted
- Date: 2026-12-21

## Context

The binaries mixed the standard `flag` package and cobra, with different conventions
for flags, configuration files and error handling.

## Decision

Every executable is a [cobra](https://github.com/spf13/cobra) command in
`app/{context}/cmd/{name}` with `main.go` + `cmd/root.go` + one file per subcommand.
Commands use `RunE`, long flags and `SilenceUsage`. Commands that need configuration
files use viper through `pkg/cmd` with a committed `{name}.yaml.dist`; flag-only
commands (e.g. `devcerts`) skip viper.

## Consequences

- Consistent `--help`, flags and exit codes.
- Commands are thin glue verified manually; their logic lives in tested libraries.
- Details in `AGENTS.md` (CLI Commands).
