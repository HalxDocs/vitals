package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Inengs/vitals/internal/check"
)

func TestResultExitCode(t *testing.T) {
	tests := []struct {
		name    string
		results []check.Result
		want    int
	}{
		{"pass", []check.Result{{Status: check.Pass}}, exitOK},
		{"warnings", []check.Result{{Status: check.Warn}}, exitWarning},
		{"failures", []check.Result{{Status: check.Fail}}, exitFail},
		{"failure takes priority", []check.Result{{Status: check.Warn}, {Status: check.Fail}}, exitFail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resultExitCode(tt.results); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCLIUsageAndConfigErrors(t *testing.T) {
	if got := run(); got != exitError {
		t.Fatalf("missing command: got %d", got)
	}
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	os.Args = []string{"vitals", "nonesuch"}
	if got := run(); got != exitError {
		t.Fatalf("unknown command: got %d", got)
	}
	if got := runCheck([]string{"--unknown"}); got != exitError {
		t.Fatalf("invalid flag: got %d", got)
	}
	if got := runCheck([]string{"--config", filepath.Join(t.TempDir(), "missing.yaml")}); got != exitError {
		t.Fatalf("missing config: got %d", got)
	}
	bad := filepath.Join(t.TempDir(), "vitals.yaml")
	if err := os.WriteFile(bad, []byte("checks: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if got := runCheck([]string{"--config", bad}); got != exitError {
		t.Fatalf("invalid config: got %d", got)
	}
}
