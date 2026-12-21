package check

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestSummarize(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		limit int
		want  string
	}{
		{"empty", "", 10, ""},
		{"first non-empty line", "\n\n  hello \nworld", 10, "hello"},
		{"truncated", "abcdefghij", 4, "abcd…"},
		{"unicode safe", "héllo wörld", 5, "héllo…"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := summarize(tt.in, tt.limit); got != tt.want {
				t.Errorf("summarize() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestExtractVersionErrorIsShort(t *testing.T) {
	_, err := extractVersion(strings.Repeat("usage: lots of help text\n", 200))
	if err == nil {
		t.Fatal("expected an error")
	}
	if len(err.Error()) > 200 {
		t.Errorf("error is %d bytes; it should not echo the whole output", len(err.Error()))
	}
}

func TestCandidateVersionArgs(t *testing.T) {
	tests := []struct {
		name       string
		binary     string
		configured []string
		want       [][]string
	}{
		{"go uses a subcommand", "go", nil, [][]string{{"version"}}},
		{"path and extension are ignored", "/usr/local/go/bin/GO.exe", nil, [][]string{{"version"}}},
		{"unknown tool falls back", "node", nil, fallbackVersionArgs},
		{"configured args win", "go", []string{"env", "GOVERSION"}, [][]string{{"env", "GOVERSION"}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := candidateVersionArgs(tt.binary, tt.configured)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDetectVersionFallsBackToSubcommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}

	script := filepath.Join(t.TempDir(), "faketool")
	body := "#!/bin/sh\nif [ \"$1\" = \"version\" ]; then echo \"faketool version 1.2.3\"; else echo \"unknown flag: $1\"; exit 2; fi\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := detectVersion(context.Background(), script, "faketool", nil)
	if err != nil {
		t.Fatalf("detectVersion() error = %v", err)
	}
	if got != "1.2.3" {
		t.Errorf("detectVersion() = %q, want 1.2.3", got)
	}
}

func TestDetectVersionReportsShortError(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a POSIX shell")
	}

	script := filepath.Join(t.TempDir(), "noisy")
	body := "#!/bin/sh\nfor i in $(seq 1 300); do echo \"usage line $i\"; done\nexit 2\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}

	_, err := detectVersion(context.Background(), script, "noisy", nil)
	if err == nil {
		t.Fatal("expected an error")
	}
	if len(err.Error()) > 200 {
		t.Errorf("error is %d bytes, want it short", len(err.Error()))
	}
}
