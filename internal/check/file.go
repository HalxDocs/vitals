package check

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// maxCopyBytes caps the size of a file that copy_from will copy.
const maxCopyBytes = 1 << 20 // 1 MiB

type fileCheck struct {
	path     string // the file path to verify
	fix      string // optional shell command to create the file
	copyFrom string // optional: file to copy from when path is missing
}

func init() {
	Register("file_exists", func(cfg map[string]any) (Check, error) {
		path, _ := cfg["path"].(string)
		if path == "" {
			return nil, fmt.Errorf("file_exists: missing %q", "path")
		}

		fix, _ := cfg["fix"].(string)
		copyFrom, _ := cfg["copy_from"].(string)

		return &fileCheck{
			path:     path,
			fix:      fix,
			copyFrom: copyFrom,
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
		result := Result{
			Name:    f.path,
			Status:  Fail,
			Message: "missing",
			FixHint: f.fix,
		}

		// A built-in copy needs no shell, so it is safe to offer.
		if f.copyFrom != "" {
			result.Fixable = true
			result.FixHint = fmt.Sprintf("cp %s %s", f.copyFrom, f.path)
		}

		return result
	}

	return Result{
		Name:    f.path,
		Status:  Fail,
		Message: fmt.Sprintf("could not access path: %v", err),
	}
}

// Fix creates the missing file by copying copy_from. It never overwrites an
// existing file and only touches paths inside the project directory.
func (f *fileCheck) Fix(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if f.copyFrom == "" {
		return errors.New("no copy_from configured")
	}

	if !filepath.IsLocal(f.path) || !filepath.IsLocal(f.copyFrom) {
		return errors.New("path and copy_from must be relative paths inside the project")
	}

	// Lstat does not follow symlinks, so this rejects symlinks and directories.
	info, err := os.Lstat(f.copyFrom)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", f.copyFrom)
	}
	if info.Size() > maxCopyBytes {
		return fmt.Errorf("%s is larger than %d bytes", f.copyFrom, maxCopyBytes)
	}

	src, err := os.Open(f.copyFrom)
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}

	// O_EXCL fails if the destination already exists, so nothing is overwritten.
	dst, err := os.OpenFile(f.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dst, io.LimitReader(src, maxCopyBytes)); err != nil {
		dst.Close()
		os.Remove(f.path)
		return err
	}

	if err := dst.Close(); err != nil {
		os.Remove(f.path)
		return err
	}

	return nil
}
