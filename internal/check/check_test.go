package check

import (
	"context"
	"strings"
	"testing"
)

func TestStatusString(t *testing.T) {
	tests := []struct {
		status Status
		want   string
	}{
		{Pass, "Pass"},
		{Warn, "Warn"},
		{Fail, "Fail"},
		{Status(99), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q",
				tt.status, got, tt.want)
		}
	}
}

func TestRegisterAndBuild(t *testing.T) {
	const name = "test_check"

	Register(name, func(cfg map[string]any) (Check, error) {
		return &testCheck{}, nil
	})

	_, err := Build(name, nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
}

func TestBuildUnknownCheck(t *testing.T) {
	_, err := Build("does_not_exist", nil)
	if err == nil {
		t.Fatal("Build() expected an error for unknown check")
	}
	if !strings.Contains(err.Error(), "unknown check type") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNamesSorted(t *testing.T) {
	Register("z_test", func(map[string]any) (Check, error) {
		return &testCheck{}, nil
	})
	Register("a_test", func(map[string]any) (Check, error) {
		return &testCheck{}, nil
	})

	names := Names()
	if !strings.Contains(names, "a_test") ||
		!strings.Contains(names, "z_test") {
		t.Errorf("Names() missing registered checks: %s", names)
	}

	if strings.Index(names, "a_test") > strings.Index(names, "z_test") {
		t.Errorf("Names() is not sorted: %s", names)
	}
}

type testCheck struct{}

func (*testCheck) Run(context.Context) Result {
	return Result{Status: Pass}
}
