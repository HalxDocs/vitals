# Configuration reference

Vitals reads `vitals.yaml` from the current directory by default. Use `vitals check --config PATH` or the corresponding `fix --config PATH` to select another file. The top-level document contains a `checks` list. Each item has a `type` and fields accepted by that type's factory; unknown fields are not comprehensively schema-validated, so use the documented names.

## `binary`

Checks that an executable can be found on `PATH` and optionally meets a semantic version constraint.

| Field | Required | Details |
|---|---|---|
| `name` | yes | Executable name, non-empty string |
| `version` | no | Masterminds semver constraint, e.g. `">=1.22"` |
| `version_args` | no | List of strings passed to the executable; defaults to `--version` |

Without `version`, presence on `PATH` passes. With a version constraint, Vitals runs the executable and extracts a version from combined output. Unrecognized output produces a warning. The executable is launched directly with argv, not through a shell.

```yaml
- type: binary
  name: go
  version: ">=1.22"
```

## `command`

Runs a shell command and passes when it exits successfully.

| Field | Required | Details |
|---|---|---|
| `run` | yes | Non-empty shell command string |

Commands execute through `sh -c` only when `vitals check --allow-exec` (or `vitals fix --allow-exec`) is passed; otherwise the check warns and skips. Review config before opting in: commands run with the user's permissions. Output is capped at 2048 bytes and checks have the runner's timeout.

```yaml
- type: command
  run: "test -f go.mod"
```

## `docker_running`

Checks that `docker` is on `PATH` and `docker info` succeeds. No fields are required or consumed.

```yaml
- type: docker_running
```

## `env_var`

Checks whether a named variable is non-empty in the current process environment, or in an optional dotenv file.

| Field | Required | Details |
|---|---|---|
| `name` | yes | Environment variable name |
| `file` | no | dotenv file path to inspect if the process variable is unset/empty |
| `from` | no | Used in the missing-variable fix hint; does not load values from this path |

Values are not printed; results report presence and character count. A missing/unreadable file or absent variable yields a warning.

```yaml
- type: env_var
  name: DATABASE_URL
  file: .env
  from: .env.example
```

## `file_exists`

Checks that `path` exists and is not a directory.

| Field | Required | Details |
|---|---|---|
| `path` | yes | Path to check |
| `fix` | no | Shell command shown as a hint; does not provide an automatic fixer in the current implementation |
| `copy_from` | no | Source file copied to `path` by `vitals fix` when the destination is missing |

When both optional fields are present, `copy_from` is used for the fix hint and the built-in fixer. Copying requires relative paths, refuses overwrite, and creates the destination with mode `0600`. The source is limited to 1 MiB and must be a regular non-symlink file.

```yaml
- type: file_exists
  path: .env
  copy_from: .env.example
```

## `port_free`

Attempts a TCP connection to the host and port. A successful connection means occupied/fail; any connection error is currently treated as “appears free”/pass, so unreachable hosts can produce false positives.

| Field | Required | Details |
|---|---|---|
| `port` | yes | Integer from 1 through 65535 |
| `host` | no | Hostname or address; defaults to `localhost` |

```yaml
- type: port_free
  host: 127.0.0.1
  port: 5432
```

## `tcp_reachable`

Attempts a TCP connection and passes when it succeeds.

| Field | Required | Details |
|---|---|---|
| `host` | yes | Hostname or address |
| `port` | yes | Integer from 1 through 65535 |

The check uses a five-second dial timeout. Configured hosts may include private services reachable from the machine.

```yaml
- type: tcp_reachable
  host: localhost
  port: 5432
```
