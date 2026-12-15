package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type commandCheck struct {
	run string // the shell command to execute
}

func init() {
	Register("command", func(cfg map[string]any) (Check, error) {
		run, _ := cfg["run"].(string)

		if strings.TrimSpace(run) == "" {
			return nil, fmt.Errorf("command: missing %q", "run")
		}

		return &commandCheck{run: run}, nil
	})
}

func (c *commandCheck) Run(ctx context.Context) Result {
	// Execute the command through the system shell.
	cmd := exec.CommandContext(ctx, "sh", "-c", c.run)

	// Capture both stdout and stderr.
	out, err := cmd.CombinedOutput()

	output := strings.TrimSpace(string(out))

	if err != nil {
		message := fmt.Sprintf("command failed: %v", err)

		if output != "" {
			message += " — " + output
		}

		if ctx.Err() != nil {
			message = fmt.Sprintf("command stopped: %v", ctx.Err())
		}

		return Result{
			Name:    c.run,
			Status:  Fail,
			Message: message,
		}
	}

	return Result{
		Name:    c.run,
		Status:  Pass,
		Message: "ok",
	}
}
