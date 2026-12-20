package initcmd

import (
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Inengs/vitals/internal/config"
)

func TestDetectAndRenderRoundTrip(t *testing.T) {
	fsys := fstest.MapFS{
		"go.mod":             {Data: []byte("module example\ngo 1.22.3\n")},
		".env.example":       {Data: []byte("TOKEN=secret-value\nPORT=5432\n")},
		"docker-compose.yml": {Data: []byte("services:\n  db:\n    ports:\n      - \"5432:5432\"\n")},
	}
	entries, err := Detect(fsys)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Render(entries)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "secret-value") || strings.Contains(string(b), "command") {
		t.Fatalf("unsafe output: %s", b)
	}
	cfg, err := config.ParseBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.BuildChecks(); err != nil {
		t.Fatal(err)
	}
}
