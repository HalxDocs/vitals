
package check

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// result creates a Result with the supplied details.
func result(name string, status Status, message string) Result {
	return Result{
		Name:    name,
		Status:  status,
		Message: message,
	}
}

// fixableResult creates a Result that includes an automatic-fix hint.
func fixableResult(name string, status Status, message, fixHint string) Result {
	return Result{
		Name:    name,
		Status:  status,
		Message: message,
		FixHint: fixHint,
		Fixable: true,
	}
}

// commandExists checks whether a command is available on the system PATH.
func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// fileExists checks whether a file or directory exists.
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// isEmpty checks whether a string is empty or contains only whitespace.
func isEmpty(value string) bool {
	return strings.TrimSpace(value) == ""
}

// commandVersion executes a command and returns its trimmed output.
func commandVersion(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf(
			"failed to execute %s: %w: %s",
			name,
			err,
			strings.TrimSpace(string(output)),
		)
	}

	return strings.TrimSpace(string(output)), nil
}
