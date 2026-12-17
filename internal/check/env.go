package check

import (
	"context"
	"fmt"
	"os"
	"sync"

	"github.com/joho/godotenv"
)

type envCheck struct {
	name string // environment variable name, e.g. "DATABASE_URL"
	from string // optional: example file containing a default
	file string // optional: .env file to inspect
}

// envCache holds parsed .env files, keyed by path, so N env_var checks
// pointing at the same file only parse it once per run.
var (
	envCache   = map[string]map[string]string{}
	envCacheMu sync.Mutex
)

func readEnvFile(path string) (map[string]string, error) {
	envCacheMu.Lock()
	defer envCacheMu.Unlock()

	if env, ok := envCache[path]; ok {
		return env, nil
	}

	env, err := godotenv.Read(path)
	if err != nil {
		return nil, err // errors are not cached, so a retry can succeed
	}

	envCache[path] = env
	return env, nil
}

func init() {
	Register("env_var", func(cfg map[string]any) (Check, error) {
		name, _ := cfg["name"].(string)
		if name == "" {
			return nil, fmt.Errorf("env_var: missing %q", "name")
		}

		from, _ := cfg["from"].(string)
		file, _ := cfg["file"].(string)

		return &envCheck{
			name: name,
			from: from,
			file: file,
		}, nil
	})
}

func (e *envCheck) Run(ctx context.Context) Result {
	// Check the current process environment first.
	if value, ok := os.LookupEnv(e.name); ok && value != "" {
		return Result{
			Name:    e.name,
			Status:  Pass,
			Message: fmt.Sprintf("set (%d chars)", len(value)),
		}
	}

	// If a .env file was specified, inspect it.
	if e.file != "" {
		env, err := readEnvFile(e.file)
		if err != nil {
			return Result{
				Name:    e.name,
				Status:  Warn,
				Message: fmt.Sprintf("could not read %s: %v", e.file, err),
				FixHint: fmt.Sprintf("check %s in %s", e.name, e.file),
			}
		}

		if value, ok := env[e.name]; ok && value != "" {
			return Result{
				Name:    e.name,
				Status:  Pass,
				Message: fmt.Sprintf("set in %s (%d chars)", e.file, len(value)),
			}
		}
	}

	return Result{
		Name:    e.name,
		Status:  Warn,
		Message: "not set or empty",
		FixHint: fmt.Sprintf("check %s in %s", e.name, e.from),
	}
}
