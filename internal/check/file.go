package check

import (
	"context"
	"fmt"
	"os"
)

type fileCheck struct {
	path string // the file path to verify
	fix  string // optional shell command to create the file
}

func init() {
	Register("file_exists", func(cfg map[string]any) (Check, error) {
		path, _ := cfg["path"].(string)
		if path == "" {
			return nil, fmt.Errorf("file_exists: missing %q", "path")
		}

		fix, _ := cfg["fix"].(string)

		return &fileCheck{
			path: path,
			fix:  fix,
		}, nil
	})
}

func (f *fileCheck) Run(ctx context.Context) Result {
	// Stop immediately if the context has been cancelled.
	if err := ctx.Err(); err != nil {
		return Result{
			Name:    f.path,
			Status:  Fail,
			Message: err.Error(),
		}
	}

	info, err := os.Stat(f.path)

	if err == nil {
		if info.IsDir() {
			return Result{
				Name:    f.path,
				Status:  Fail,
				Message: "expected file, found directory",
			}
		}

		return Result{
			Name:    f.path,
			Status:  Pass,
			Message: "exists",
		}
	}

	if os.IsNotExist(err) {
		return Result{
			Name:    f.path,
			Status:  Fail,
			Message: "missing",
			Fixable: false,
			FixHint: f.fix,
		}
	}

	return Result{
		Name:    f.path,
		Status:  Fail,
		Message: fmt.Sprintf("could not access path: %v", err),
	}
}
