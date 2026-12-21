# Changelog

## Unreleased

- **Added `vitals init`:** Detects common project files and generates a starter `vitals.yaml` configuration.
- **Added `vitals fix`:** Runs configured environment checks and prompts to apply available automatic fixes, then re-runs the checks.
- **Backward-incompatible:** usage and configuration errors now exit with code `3` instead of `2`. Exit code `2` now means checks completed with warnings and no failures. Update scripts that previously treated `2` as a CLI/configuration error.
