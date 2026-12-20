package check

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func execCtx() context.Context {
	return WithExecAllowed(context.Background(), true)
}

func TestCommandCheck(t *testing.T) {
	tests := []struct {
		name   string
		run    string
		status Status
	}{
		{"successful_command", "echo hello", Pass},
		{"failed_command", "exit 1", Fail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &commandCheck{run: tt.run}
			got := c.Run(execCtx())

			if got.Status != tt.status {
				t.Errorf("Status = %v, want %v", got.Status, tt.status)
			}
		})
	}
}

func TestCommandCheckWithShellSyntax(t *testing.T) {
	c := &commandCheck{run: "echo hello | grep hello"}
	got := c.Run(execCtx())

	if got.Status != Pass {
		t.Errorf("expected Pass, got %v: %s", got.Status, got.Message)
	}
}

func TestCommandCheckSkippedByDefault(t *testing.T) {
	for _, ctx := range []context.Context{context.Background(), WithExecAllowed(context.Background(), false)} {
		dir := t.TempDir()
		marker := filepath.Join(dir, "executed")
		got := (&commandCheck{run: "touch " + marker}).Run(ctx)
		if got.Status != Warn || !strings.Contains(got.Message, "--allow-exec") {
			t.Fatalf("unexpected result: %+v", got)
		}
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Fatalf("marker exists or stat failed: %v", err)
		}
	}
}

func TestCommandCheckOutputIsCapped(t *testing.T) {
	got := (&commandCheck{run: "yes x | head -c 100000; exit 1"}).Run(execCtx())
	if got.Status != Fail || len(got.Message) > maxOutputBytes+200 || !strings.Contains(got.Message, "output truncated") {
		t.Fatalf("unexpected result (message length %d): %+v", len(got.Message), got)
	}
}

func TestCommandCheckTimeoutDoesNotHangOnOrphanedChild(t *testing.T) {
	old := commandWaitDelay
	commandWaitDelay = 100 * time.Millisecond
	t.Cleanup(func() { commandWaitDelay = old })
	ctx, cancel := context.WithTimeout(execCtx(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	got := (&commandCheck{run: "sleep 3; true"}).Run(ctx)
	if got.Status != Fail || time.Since(start) >= time.Second {
		t.Fatalf("command did not stop promptly: elapsed=%v result=%+v", time.Since(start), got)
	}
}

func TestExecAllowed(t *testing.T) {
	if ExecAllowed(context.Background()) || !ExecAllowed(WithExecAllowed(context.Background(), true)) || ExecAllowed(WithExecAllowed(context.Background(), false)) {
		t.Fatal("ExecAllowed did not respect context permission")
	}
}
