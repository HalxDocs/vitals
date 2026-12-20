package check

import "context"

type execAllowedKey struct{}

// WithExecAllowed records whether shell command checks may run.
func WithExecAllowed(ctx context.Context, allowed bool) context.Context {
	return context.WithValue(ctx, execAllowedKey{}, allowed) // Store the allowed value in the context using execAllowedKey as the key.
}

// ExecAllowed reports whether shell command checks are explicitly allowed.
func ExecAllowed(ctx context.Context) bool {
	allowed, ok := ctx.Value(execAllowedKey{}).(bool) // Retrieve the allowed value from the context using execAllowedKey and assert it to a boolean.
	return ok && allowed                              // Return true if the value exists and is true, otherwise return false.
}
