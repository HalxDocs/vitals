package check

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// knownVersionArgs lists tools that do not answer to --version. Go, for
// example, prints its version through a subcommand, so `go --version` fails
// with a usage dump.
var knownVersionArgs = map[string][][]string{
	"go":        {{"version"}},
	"java":      {{"-version"}},
	"terraform": {{"version"}},
	"kubectl":   {{"version", "--client"}},
}

// fallbackVersionArgs is tried, in order, for every other tool.
var fallbackVersionArgs = [][]string{{"--version"}, {"version"}, {"-version"}}

var versionPattern = regexp.MustCompile(`(?i)v?(\d+\.\d+(?:\.\d+)?(?:[-+][0-9a-z.-]+)?)`)

// candidateVersionArgs returns the argument lists to try, in order. Arguments
// configured with version_args always win.
func candidateVersionArgs(name string, configured []string) [][]string {
	if len(configured) > 0 {
		return [][]string{configured}
	}

	base := strings.TrimSuffix(strings.ToLower(filepath.Base(name)), ".exe")
	if known, ok := knownVersionArgs[base]; ok {
		return known
	}

	return fallbackVersionArgs
}

// detectVersion runs the binary with each candidate argument list and returns
// the first version it can parse.
func detectVersion(ctx context.Context, path, name string, configured []string) (string, error) {
	var lastErr error

	for _, args := range candidateVersionArgs(name, configured) {
		out, _ := exec.CommandContext(ctx, path, args...).CombinedOutput()

		version, err := extractVersion(string(out))
		if err == nil {
			return version, nil
		}

		if ctx.Err() != nil {
			return "", ctx.Err()
		}

		lastErr = err
	}

	return "", lastErr
}

func extractVersion(output string) (string, error) {
	match := versionPattern.FindStringSubmatch(output)
	if match == nil {
		return "", fmt.Errorf("no recognizable version found (output began: %q)", summarize(output, 80))
	}

	return match[1], nil
}
