package check

import (
	"context"
	"fmt"
	"os"
)

type envCheck struct {
	name string // env var name, e.g. "DATABASE_URL"
	from string // optional: file to copy a default from, e.g. ".env.example"
}

func init() {
	Register("env_var", func(cfg map[string]any) (Check, error) {
		name, _ := cfg["name"].(string) // assert name is a string
		if name == "" {
			// if the user forgot to put name in their Yaml, return an error
			return nil, fmt.Errorf("env_var: missing %q", "name")
		}
		from, _ := cfg["from"].(string) // assert from as a string
		return &envCheck{name: name, from: from}, nil
	})
}

func (e *envCheck) Run(ctx context.Context) Result {
	v, ok := os.LookupEnv(e.name)

	if !ok || v == "" {
		return Result{
			Name:    e.name,
			Status:  Warn,
			Message: "not set or empty",
			FixHint: fmt.Sprintf("check %s in %s", e.name, e.from),
		}
	}

	return Result{
		Name:    e.name,
		Status:  Pass,
		Message: fmt.Sprintf("set (%d chars)", len(v)),
	}
}
