package config

import (
	"testing"

	_ "github.com/Inengs/vitals/internal/check"
)

func TestBuildChecks(t *testing.T) {
	input := []byte(`
checks:
  - type: binary
    name: go
  - type: port_free
    port: 5432
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatal(err)
	}

	configured, err := cfg.BuildChecks()
	if err != nil {
		t.Fatalf("BuildChecks() error = %v", err)
	}

	if len(configured) != 2 {
		t.Fatalf("got %d configured checks, want 2", len(configured))
	}

	for i, item := range configured {
		if item.Check == nil {
			t.Errorf("configured check %d is nil", i)
		}
	}
}

func TestBuildChecksUnknownType(t *testing.T) {
	input := []byte(`
checks:
  - type: unknown_check
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatal(err)
	}

	_, err = cfg.BuildChecks()
	if err == nil {
		t.Error("expected error for unknown check type")
	}
}
