package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// dockerCheck verifies that Docker is installed and its daemon is running.
type dockerCheck struct{}

func init() {
	Register("docker_running", func(cfg map[string]any) (Check, error) {
		return &dockerCheck{}, nil
	})
}

func (d *dockerCheck) Run(ctx context.Context) Result {
	// Check whether Docker is installed.
	path, err := exec.LookPath("docker")
	if err != nil {
		return Result{
			Name:    "docker_running",
			Status:  Fail,
			Message: "Docker is not installed or is not available on PATH",
		}
	}

	// Check whether the Docker daemon is running.
	cmd := exec.CommandContext(ctx, path, "info")
	out, err := cmd.CombinedOutput()

	if err != nil {
		return Result{
			Name:   "docker_running",
			Status: Fail,
			Message: fmt.Sprintf(
				"Docker is installed but the daemon is not accessible: %s",
				strings.TrimSpace(string(out)),
			),
		}
	}

	return Result{
		Name:    "docker_running",
		Status:  Pass,
		Message: "Docker daemon is running",
	}
}
