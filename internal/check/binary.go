package check

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// binaryCheck verifies a binary is on PATH and optionally meets a version constraint.
type binaryCheck struct {
	name        string
	version     string
	versionArgs []string
}

func init() {
	Register("binary", func(cfg map[string]any) (Check, error) {
		name, _ := cfg["name"].(string)
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("binary: missing or invalid name")
		}

		version, _ := cfg["version"].(string)

		if version != "" {
			if _, err := semver.NewConstraint(version); err != nil {
				return nil, fmt.Errorf("binary: invalid version constraint %q: %w", version, err)
			}
		}

		var versionArgs []string

		if args, ok := cfg["version_args"].([]any); ok {
			for _, arg := range args {
				value, ok := arg.(string)
				if !ok {
					return nil, fmt.Errorf("binary: version_args must contain strings")
				}

				versionArgs = append(versionArgs, value)
			}
		}

		// Use default arguments if none were configured.
		if len(versionArgs) == 0 {
			versionArgs = []string{"--version"}
		}

		return &binaryCheck{
			name:        name,
			version:     version,
			versionArgs: versionArgs,
		}, nil
	})
}

func (b *binaryCheck) Run(ctx context.Context) Result {
	// 1. Validate the version constraint.
	var constraint *semver.Constraints

	if b.version != "" {
		var err error

		constraint, err = semver.NewConstraint(b.version)
		if err != nil {
			return Result{
				Name:    b.name,
				Status:  Fail,
				Message: fmt.Sprintf("invalid version constraint %q: %v", b.version, err),
			}
		}
	}

	// 2. Find the binary on PATH.
	path, err := exec.LookPath(b.name)
	if err != nil {
		return Result{
			Name:    b.name,
			Status:  Fail,
			Message: "not installed (not on PATH)",
		}
	}

	// 3. No version constraint means installation is sufficient.
	if b.version == "" {
		return Result{
			Name:    b.name,
			Status:  Pass,
			Message: fmt.Sprintf("installed at %s", path),
		}
	}

	// 4. Execute the configured version command.
	cmd := exec.CommandContext(ctx, path, b.versionArgs...)
	out, err := cmd.CombinedOutput()

	if err != nil && len(strings.TrimSpace(string(out))) == 0 {
		return Result{
			Name:    b.name,
			Status:  Warn,
			Message: fmt.Sprintf("could not determine version: %v", err),
		}
	}

	// 5. Extract the version from the command output.
	parsedVersion, err := extractVersion(string(out))
	if err != nil {
		return Result{
			Name:    b.name,
			Status:  Warn,
			Message: err.Error(),
		}
	}

	// 6. Parse the extracted semantic version.
	ver, err := semver.NewVersion(parsedVersion)
	if err != nil {
		return Result{
			Name:    b.name,
			Status:  Warn,
			Message: fmt.Sprintf("could not parse version %q: %v", parsedVersion, err),
		}
	}

	// 7. Compare the installed version against the constraint.
	if constraint.Check(ver) {
		return Result{
			Name:    b.name,
			Status:  Pass,
			Message: fmt.Sprintf("%s (satisfies %s)", parsedVersion, b.version),
		}
	}

	return Result{
		Name:    b.name,
		Status:  Fail,
		Message: fmt.Sprintf("%s (wanted %s)", parsedVersion, b.version),
	}
}

func extractVersion(output string) (string, error) {
	re := regexp.MustCompile(`(?i)v?(\d+\.\d+(?:\.\d+)?(?:[-+][0-9a-z.-]+)?)`)

	match := re.FindStringSubmatch(output)

	if match == nil {
		return "", fmt.Errorf("no recognizable version found in %q", strings.TrimSpace(output))
	}

	return match[1], nil
}
