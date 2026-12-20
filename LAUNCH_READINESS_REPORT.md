# Launch Readiness Report

## 1. Executive summary

**Verdict: NOT READY.** The main blocker is that `vitals check` executes arbitrary commands from the repository's `vitals.yaml` with the user's privileges and no trust prompt (`internal/check/command.go:26-31`; `cmd/vitals/main.go:84-92`). A stranger cloning an untrusted repository can be induced to run attacker-controlled code by running the advertised check command.

Top blockers:

1. No trust boundary or opt-in for shell command checks; output is also unbounded (`internal/check/command.go:26-39`).
2. Declared `fix` and `init` subcommands do not exist in CLI dispatch; only `check`, `list`, and help are wired (`cmd/vitals/main.go:30-45`).
3. Exit codes do not implement warning-only code 2: warnings return 0; config/usage failures also return 2 (`cmd/vitals/main.go:24-45, 60-65, 108-115`).
4. No README, user config reference, usage/install docs, or test CI workflow were found (`rg --files` inventory); release workflow only publishes tagged builds.
5. No release validation/attestation/signing or static/security analysis results; `staticcheck` and `govulncheck` unavailable in this environment.

## 2. Tooling results

Commands run in repository root, Go `go1.26.8 darwin/amd64`:

| Command | Result |
|---|---|
| `go build ./...` | Pass |
| `go vet ./...` | Pass |
| `go test ./... -race -count=1` | Pass; check/config/fix/report/runner pass; CLI has no tests |
| `go test ./... -cover` | Pass: check 52.4%, config 81.2%, fix 54.8%, report 95.8%, runner 88.6%; CLI 0% (no test files) |
| `gofmt -l .` | No paths printed; clean |
| `staticcheck ./...` | Not run: command not found |
| `govulncheck ./...` | Not run: command not found |
| `golangci-lint` | Not run: command not found |

## 3. Design versus implementation

| Intended | Actual | Evidence |
|---|---|---|
| `check`, `fix`, `init`, `list` | `check`, `list`, help only; `fix.Apply` exists but is unreachable from CLI; no init implementation | `cmd/vitals/main.go:30-45`; `internal/fix/fix.go:15-22` |
| Registry based check types | init registration for binary, docker_running, port_free, env_var, tcp_reachable, file_exists, command | `internal/check/*.go` init functions; `internal/check/check.go:65-80` |
| Per-check timeout, panic recovery, declaration-order output | Yes for cooperative checks; worker pool fixed at 4 and timeout at 5 sec in CLI | `cmd/vitals/main.go:84-92`; `internal/runner/runner.go:42-80, 102-126` |
| Exit 0 pass, 1 failure, 2 warnings only; separate config/usage error | 1 if any fail, otherwise 0 even with warnings; 2 used for usage/config/filter/report errors | `cmd/vitals/main.go:24-45, 60-82, 108-115` |
| Cross-platform release binaries | GoReleaser config targets Linux/macOS/Windows amd64/arm64; runtime behavior on those targets unverified | `.goreleaser.yaml:5-22` |
| GitHub Action distribution | No action metadata or action implementation found; release workflow builds/releases binaries only | `.github/workflows/release.yml` |

## 4. Findings

| ID | Severity | Area | Finding | Evidence | Recommended fix | Effort |
|---|---|---|---|---|---|---|
| B1 | Blocker | Security | `command` checks execute config-provided text through `sh -c`; ordinary `vitals check` runs them without trust acknowledgement. | `internal/check/command.go:26-31`; `cmd/vitals/main.go:84-92` | Make arbitrary execution explicit and trusted per repo; default to disabled or require clear opt-in; offer `--no-exec`; document threat model. | M |
| B2 | High | CLI | `fix` and `init` are missing from command dispatch, so advertised/intended lifecycle is incomplete; `fix.Apply` is not reachable. | `cmd/vitals/main.go:30-45`; `internal/fix/fix.go:15-22` | Wire and document subcommands or remove until implemented; create safe init behavior with overwrite protection. | M |
| B3 | High | Exit codes | Warning-only outcomes return 0, contradicting intended code 2; config/usage also use 2, so callers cannot distinguish warning from invalid invocation. | `cmd/vitals/main.go:24-45, 60-65, 108-115` | Define stable distinct codes, including an internal/config code, and test text/JSON parity. | S |
| B4 | High | Runner | Context timeout is cooperative; a `Check.Run` that ignores context blocks its worker and `Run` forever. Context cancellation also does not stop dispatch or guarantee prompt exit. | `internal/runner/runner.go:59-79, 113-119` | Require/test cooperative checks; isolate untrusted executions and ensure subprocess/process-tree termination; expose signal cancellation. | M |
| B5 | High | UX/docs | No README or docs found in repository inventory; users lack install, config, exit code, and security guidance. | `rg --files` output contained no README/docs; `cmd/vitals/main.go:150-171` only inline usage | Add quickstart, complete schema/reference, threat model, examples, install and exit-code contract before public trial. | M |
| B6 | High | CI/tests | Release workflow runs GoReleaser only; no test/lint/security workflow and no CLI integration tests. | `.github/workflows/release.yml:1-28`; CLI coverage 0% from `go test ./... -cover` | Gate tags/releases on build, vet, tests, lint, vulnerability scan, and OS matrix; add binary-level tests. | M |
| M1 | Medium | Config | Validation only checks that each map has a string `type`; unknown keys/types are mostly silently ignored by factories; empty config is accepted; duplicate checks accepted. | `internal/config/config.go:49-57`; factories in `internal/check/*.go` | Typed per-check schemas, strict unknown-key and value validation, duplicate policy, useful indexed errors; test empty/malformed/type cases. | M |
| M2 | Medium | Port check | Any dial error is reported as free, including DNS failure, unreachable host, and permission/network errors, creating false passes. | `internal/check/port.go:69-79` | Distinguish refused connection from other failures and clarify bind-address semantics. | S |
| M3 | Medium | Resource bounds | Worker count is bounded at four, but number of configured checks and subprocess output are unbounded. | `cmd/vitals/main.go:87-92`; `internal/runner/runner.go:42-45`; `internal/check/command.go:31-39` | Cap config check count and captured output; expose bounded limits where useful. | S |
| M4 | Medium | Platform | Command check hardcodes `sh -c`, unavailable by default on native Windows; no Windows shell strategy. | `internal/check/command.go:28` | Use explicit platform support/validation and document shell requirements, or argv-only execution. Test Windows. | M |
| M5 | Medium | JSON contract | JSON has summary/results but no schema/version field; status is capitalized (`Pass`, `Warn`, `Fail`), making future compatibility harder. | `internal/report/report.go:20-33`; `internal/check/check.go:26-35` | Publish a versioned JSON contract and golden tests. | S |
| M6 | Medium | Signals | CLI uses `context.Background`, so Ctrl-C does not propagate a cancellation context to checks. | `cmd/vitals/main.go:84-86` | Use signal-aware context and test subprocess interruption. | S |
| M7 | Medium | Env file cache | Parsed env files are cached globally by path and never invalidated; repeated checks can observe stale content in long-lived use/tests. | `internal/check/env.go:18-39` | Scope cache to one run or remove it; test file changes and path variants. | S |
| L1 | Low | UX | No color/TTY detection, NO_COLOR, quiet/verbose, progress, version flag, completion, or debug structured errors. | `cmd/vitals/main.go:48-55, 150-171`; `internal/report/report.go:66-111` | Add only after core safety/docs; stable `--version` and non-TTY output are useful early wins. | S |
| L2 | Low | Supply chain | GoReleaser generates checksums, but signing/provenance and dependency vulnerability scan are absent from workflow. | `.goreleaser.yaml:25-31`; `.github/workflows/release.yml:1-28`; `go.mod` | Add provenance/signing and scan dependencies before broad distribution. | M |

## 5. Security and guardrails

### Threat model

`vitals.yaml` is executable policy: a `command` check runs its `run` value as shell code. A user who clones an unfamiliar repository and runs `vitals check` may execute arbitrary code as that user. `CombinedOutput` is appended to failure messages without a size limit, so a configured command can also consume memory and emit sensitive output (`internal/check/command.go:26-49`). `binary` and Docker checks launch tools directly with argv, which avoids shell interpolation, but still execute installed programs (`internal/check/binary.go:97-100`; `internal/check/docker.go:30-32`). Env checks report only whether values exist and their length; they do not print values (`internal/check/env.go:60-88`).

### Concrete guardrail checklist

- [ ] Require explicit trust/opt-in before running command checks; support `--no-exec` and trusted-repo state.
- [ ] Never implicitly run fixes in CI; keep per-fix confirmation and require an explicit `--yes` for noninteractive automation.
- [ ] Prefer executable plus argv config over shell strings; where shell is supported, make interpolation behavior explicit.
- [ ] Cap stdout/stderr and total checks; bound subprocess runtime and terminate process trees on timeout where supported.
- [ ] Keep env values out of all output; test text and JSON with sentinel secrets.
- [ ] Define path policy for `file_exists` and env-file reads; consider symlinks and repository-root containment.
- [ ] Add network timeout and destination policy guidance for `tcp_reachable`; configured hosts can probe internal services.
- [ ] Add dependency scanning, release provenance/signing, and checksum verification instructions.

## 6. Feature roadmap

### Must-have for v0.1

- Safe default for `command` checks: public users need to know before repository config runs code.
- README quickstart, config reference, supported platforms, security model, and exact exit codes: currently there is no discovered README.
- Correct and tested exit-code contract, including warnings and config/usage errors.
- Either implement `init`/`fix` command behavior or clearly scope them out of v0.1; current CLI exposes neither.
- `--version` and reliable `--help`; strangers need to identify downloaded binary and discover supported commands.
- CI tests on Linux/macOS/Windows and a Go version policy; release workflow currently only releases.

### Should-have soon after

- Config schema validation and JSON Schema; per-check severity and timeout; `--config` already exists, but discovery walking to repo root does not.
- Stable versioned JSON with lowercase enum values; `NO_COLOR`/TTY handling, quiet/verbose, actionable hints, and debug errors.
- Shell completions, tags/include/exclude, and progress for slow checks.
- Init scaffolding with overwrite protection; fix command with explicit confirmation (confirmation exists in `fix.Apply`, but no CLI wiring).

### Later / out of scope for now

- Docker Compose awareness and broad environment managers; prioritize trustworthy core checks first.
- Automatic installation/update scripts and Homebrew tap until release cadence and compatibility contract are established.
- Config walking/discovery if an explicit path and clear current-directory behavior are sufficient for initial users.

## 7. Test plan

### Current state

Coverage is reported in section 2. Tests exist for config parsing/basic validation, individual checks, runner ordering/panic/timeout/worker limit, fix logic, and report output. `go test ./... -race -count=1` passes. The CLI package has no tests. Existing runner worker-limit test uses sleeps (`internal/runner/runner_test.go:81-112`), so it is timing-dependent. No fuzz or cross-platform integration evidence was found.

### Missing tests to add

| Test | Proves | Target | Effort |
|---|---|---|---|
| Config strictness table: empty, missing checks, wrong root/type, unknown key/type, duplicate | Invalid configuration fails clearly and predictably | `internal/config` | M |
| Port error classification | DNS/unreachable errors are not reported free | `internal/check/port_test.go` | S |
| Command trust/disabled and output cap | Untrusted config cannot silently execute and output stays bounded | command + CLI | M |
| Secret redaction regression | Env values never appear in text/JSON/errors | env/report | S |
| Timeout ignoring context / goroutine lifecycle | Runner limitation is explicit and no leaked worker remains | runner | M |
| Signal cancellation integration | Ctrl-C cancels cooperative checks and terminates subprocesses | CLI/runner | M |
| CLI end-to-end compiled binary | stdout, JSON, config errors, warning/failure exit codes | `cmd/vitals` | M |
| Real temp dir and path edge cases | Relative paths, permissions, symlinks, env-file behavior | check/config | M |
| Golden report files | Text and JSON contract remains stable | report | S |
| Fuzz YAML/config parser | Malformed input never panics and errors safely | config | M |
| Fuzz semver output extraction | Odd tool version strings do not panic or misclassify silently | binary | M |
| Cross-platform check integration | Shell/process/path behavior across OS | CI matrix | L |

## 8. Proposed CI pipeline

On pull requests and default-branch pushes: Go setup from `go.mod`; `gofmt -l` gate; `go vet ./...`; `staticcheck ./...`; `go test ./... -race -count=1`; coverage artifact and an initial package-appropriate threshold after CLI tests exist; `govulncheck ./...`; build on Linux, macOS, and Windows. Run a supported Go-version matrix (minimum supported plus current stable; set the minimum explicitly in project policy). On tags, require all checks, then GoReleaser, checksum generation, signing/provenance, and release artifact verification.

## 9. Launch checklist

Minimum v0.1 tester release, in order:

1. [ ] Gate command checks behind explicit trust/opt-in and bound output/runtime.
2. [ ] Define and test exit codes, including warning-only and configuration/usage cases.
3. [ ] Decide whether `init` and `fix` ship; wire safe CLI behavior or remove them from stated scope.
4. [ ] Add README, config examples/reference, install instructions, security warning, and platform support statement.
5. [ ] Add CLI end-to-end tests and cross-platform CI; require race tests and static/vulnerability checks.
6. [ ] Add versioned JSON output contract, release metadata, provenance/signing plan, and changelog.
7. [ ] Publish only after a tagged release passes the full pipeline; defer completion, compose support, and package-manager installers.

Repository inventory did not show LICENSE, CONTRIBUTING, SECURITY.md, CHANGELOG, issue templates, GitHub Action metadata, or a test workflow. Add a license and security reporting channel before inviting public contributions; templates and changelog can follow the first trial if maintainers are clearly identified.

## 10. Open questions

- Is the intended product contract that warnings return exit code 2, or should warning-only runs be successful for CI? Current behavior is 0.
- Should `command` checks be a core trusted feature or excluded from the first public version? Current behavior is unrestricted shell execution.
- Is Windows command checking expected to work without an installed POSIX shell? Current implementation invokes `sh` directly.
- What Go version is the minimum supported release? `go.mod` declares `1.26.8`, and no policy/docs were found.

**Unverified:** runtime behavior on Linux, Windows, and arm64; actual GitHub Action distribution; staticcheck/golangci-lint/govulncheck findings; and release signing/provenance behavior. These were not available or configured in the inspected environment/repository.
