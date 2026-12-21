# Changelog

## [0.1.2][0.1.2] - 2026-12-21

### Changed

- Binary version checks now use tool-specific version arguments (including `go version`) and try common fallbacks; configured `version_args` still take precedence.
- `docker_running` checks now query and report the Docker server version, with shorter diagnostic output.

## Released

- **Added `vitals init`:** Detects common project files and generates a starter `vitals.yaml` configuration.
- **Added `vitals fix`:** Runs configured environment checks and prompts to apply available automatic fixes, then re-runs the checks.
- **Backward-incompatible:** usage and configuration errors now exit with code `3` instead of `2`. Exit code `2` now means checks completed with warnings and no failures. Update scripts that previously treated `2` as a CLI/configuration error.

[0.1.2]: https://github.com/Inengs/vitals/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/Inengs/vitals/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/Inengs/vitals/releases/tag/v0.1.0
