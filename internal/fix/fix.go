package fix

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
)

// Apply identifies checks with available fixes and applies them.
// Unless yes is true, the user must approve each fix.
func Apply(
	ctx context.Context,
	configured []config.ConfiguredCheck,
	results []check.Result,
	yes bool,
) error {
	reader := bufio.NewReader(os.Stdin)

	var fixErrors []error

	for i, result := range results {
		// Skip checks that don't advertise a fix.
		if !result.Fixable {
			continue
		}

		// Ensure the result has a corresponding configured check.
		if i >= len(configured) {
			fixErrors = append(fixErrors,
				fmt.Errorf("%s: no corresponding configured check", result.Name))
			continue
		}

		// Check whether the implementation supports automatic fixing.
		fixer, ok := configured[i].Check.(check.Fixer)
		if !ok {
			fmt.Printf(
				"%s: a fix hint exists, but no automatic fixer is implemented\n",
				result.Name,
			)
			continue
		}

		// Check whether the operation has been cancelled.
		if err := ctx.Err(); err != nil {
			return errors.Join(append(fixErrors, err)...)
		}

		// Ask for user approval unless --yes was supplied.
		if !yes {
			fmt.Printf("Fix %s? [y/N] ", result.Name)

			answer, err := reader.ReadString('\n')
			if err != nil && !errors.Is(err, io.EOF) {
				fixErrors = append(fixErrors,
					fmt.Errorf("%s: could not read confirmation: %w", result.Name, err))
				continue
			}

			answer = strings.TrimSpace(answer)

			if !strings.EqualFold(answer, "y") &&
				!strings.EqualFold(answer, "yes") {
				fmt.Println("Skipped.")
				continue
			}
		} else {
			fmt.Printf("Fixing %s (--yes)\n", result.Name)
		}

		// Execute the check's own Fix implementation.
		if err := fixer.Fix(ctx); err != nil {
			fmt.Printf("Failed to fix %s: %v\n", result.Name, err)
			fixErrors = append(fixErrors,
				fmt.Errorf("%s: fix failed: %w", result.Name, err))
			continue
		}

		fmt.Printf("Fixed %s\n", result.Name)
	}

	return errors.Join(fixErrors...)
}
