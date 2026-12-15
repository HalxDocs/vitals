package check

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFileCheck(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.txt")

	if err := os.WriteFile(file, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		path   string
		status Status
	}{
		{"existing_file", file, Pass},
		{"missing_file", filepath.Join(dir, "missing.txt"), Fail},
		{"directory", dir, Fail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fileCheck{path: tt.path}
			got := c.Run(context.Background())

			if got.Status != tt.status {
				t.Errorf("Status = %v, want %v", got.Status, tt.status)
			}
		})
	}
}
