package config

import (
	"strings"
	"testing"
)

func TestParseBytes(t *testing.T) {
	input := []byte(`
checks:
  - type: binary
    name: go
  - type: port_free
    port: 5432
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}

	if len(cfg.Checks) != 2 {
		t.Fatalf("got %d checks, want 2", len(cfg.Checks))
	}

	if cfg.Checks[0]["type"] != "binary" {
		t.Errorf("first check type = %v, want binary", cfg.Checks[0]["type"])
	}
}

func TestParseBytesMissingType(t *testing.T) {
	input := []byte(`
checks:
  - name: go
`)

	_, err := ParseBytes(input)
	if err == nil {
		t.Fatal("expected validation error")
	}

	if !strings.Contains(err.Error(), "type") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestParseBytesInvalidYAML(t *testing.T) {
	input := []byte(`checks: [invalid`)

	_, err := ParseBytes(input)
	if err == nil {
		t.Error("expected YAML parsing error")
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("file_that_does_not_exist.yaml")
	if err == nil {
		t.Error("expected file read error")
	}
}
