package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const maxOutputBytes = 2048

var commandWaitDelay = 2 * time.Second

type cappedBuffer struct {
	buffer    strings.Builder
	limit     int
	truncated bool
}

func (b *cappedBuffer) Write(p []byte) (int, error) {
	remaining := b.limit - b.buffer.Len()
	if remaining > 0 {
		if remaining > len(p) {
			remaining = len(p)
		}
		_, _ = b.buffer.Write(p[:remaining])
	}
	if remaining < len(p) {
		b.truncated = true
	}
	return len(p), nil
}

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
	if !ExecAllowed(ctx) {
		return Result{
			Name:    c.run,
			Status:  Warn,
			Message: "skipped: command checks run shell code from vitals.yaml and only execute with --allow-exec",
			FixHint: "review vitals.yaml, then re-run with --allow-exec if you trust this repository",
		}
	}

	// Execute the command through the system shell.
	cmd := exec.CommandContext(ctx, "sh", "-c", c.run)
	cmd.WaitDelay = commandWaitDelay
	output := &cappedBuffer{limit: maxOutputBytes}
	cmd.Stdout = output
	cmd.Stderr = output
	err := cmd.Run()

	messageOutput := strings.TrimSpace(output.buffer.String())

	if err != nil {
		message := fmt.Sprintf("command failed: %v", err)

		if messageOutput != "" {
			message += " — " + messageOutput
		}
		if output.truncated {
			message += " (output truncated)"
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
