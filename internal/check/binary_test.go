package check

import (
	"context"
	"testing"
)

func TestBinaryCheckInstalled(t *testing.T) {
	c := &binaryCheck{name: "go"}
	got := c.Run(context.Background())

	if got.Status != Pass {
		t.Errorf("expected Go binary to pass, got %v: %s",
			got.Status, got.Message)
	}
}

func TestBinaryCheckMissing(t *testing.T) {
	c := &binaryCheck{name: "vitals_binary_that_does_not_exist"}
	got := c.Run(context.Background())

	if got.Status != Fail {
		t.Errorf("expected Fail, got %v", got.Status)
	}
}

func TestBinaryCheckInvalidVersionConstraint(t *testing.T) {
	_, err := Build("binary", map[string]any{
		"name":    "go",
		"version": "not-a-valid-constraint",
	})

	if err == nil {
		t.Error("expected invalid version constraint error")
	}
}
