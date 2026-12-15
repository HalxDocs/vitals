package check

import (
	"context"
	"os/exec"
	"testing"
)

func TestDockerCheck(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("Docker is not installed; skipping integration test")
	}

	c := &dockerCheck{}
	got := c.Run(context.Background())

	if got.Name != "docker_running" {
		t.Errorf("Name = %q, want docker_running", got.Name)
	}

	if got.Status != Pass && got.Status != Fail {
		t.Errorf("unexpected status: %v", got.Status)
	}
}
