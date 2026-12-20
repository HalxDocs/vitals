# Usage

Run `vitals help` for the built-in summary. Commands are:

## `vitals init`

```sh
vitals init [--force] [--stdout] [--dir .]
```

Scans known top-level project files and creates `vitals.yaml` in `--dir`. It refuses to replace an existing file unless `--force` is set. `--stdout` prints the generated YAML instead of writing a file. Review generated configuration before use.

## `vitals check`

```sh
vitals check [--json] [--config vitals.yaml] [--only types] [--allow-exec]
```

`--json` writes a JSON report. `--config` selects a config path. `--only` filters by comma-separated check type, for example:

```sh
vitals check --only binary,port_free
```

Command checks are skipped by default. `--allow-exec` enables shell commands configured under `type: command`; use it only after reviewing and trusting the configuration.

## `vitals fix`

```sh
vitals fix [--yes] [--config vitals.yaml] [--only types] [--allow-exec]
```

Checks first, applies the available `file_exists` copy fix when configured, then reruns checks and prints the final text report. Each fix is confirmed unless `--yes` is specified. In CI or with non-terminal stdin, `--yes` is required to avoid hanging or approving implicitly.

## `vitals list`

Prints all registered check types.

## Exit codes

`0` means pass without warnings; `1` means at least one failure; `2` means warnings and no failures; `3` means usage, config, or internal error. A failure takes priority over warnings.
