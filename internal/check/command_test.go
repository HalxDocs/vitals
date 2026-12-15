package check

import (
	"context"
	"testing"
)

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
			got := c.Run(context.Background())

			if got.Status != tt.status {
				t.Errorf("Status = %v, want %v", got.Status, tt.status)
			}
		})
	}
}

func TestCommandCheckWithShellSyntax(t *testing.T) {
	c := &commandCheck{run: "echo hello | grep hello"}
	got := c.Run(context.Background())

	if got.Status != Pass {
		t.Errorf("expected Pass, got %v: %s", got.Status, got.Message)
	}
}
