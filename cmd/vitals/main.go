package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
	"github.com/Inengs/vitals/internal/report"
	"github.com/Inengs/vitals/internal/runner"

	// Register all available check types.
	_ "github.com/Inengs/vitals/internal/check"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) < 2 {
		printUsage()
		return 2
	}

	switch os.Args[1] {
	case "check":
		return runCheck(os.Args[2:])

	case "list":
		return runList()

	case "help", "--help", "-h":
		printUsage()
		return 0

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		return 2
	}
}

func runCheck(args []string) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	jsonOutput := flags.Bool("json", false, "output results as JSON")
	only := flags.String("only", "", "run only selected check types")
	configPath := flags.String("config", "vitals.yaml", "configuration file")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	// Load configuration.
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		return 2
	}

	// Build configured checks.
	configured, err := cfg.BuildChecks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "check configuration error: %v\n", err)
		return 2
	}

	// Filter checks if --only was supplied.
	if *only != "" {
		configured = filterChecks(configured, *only)

		if len(configured) == 0 {
			fmt.Fprintln(os.Stderr, "no checks matched the supplied filter")
			return 2
		}
	}

	// Execute checks.
	ctx := context.Background()

	results := runner.Run(
		ctx,
		configured,
		4,
		5*time.Second,
	)

	// Generate report.
	var reportErr error

	if *jsonOutput {
		reportErr = report.JSON(os.Stdout, results)
	} else {
		reportErr = report.Text(os.Stdout, results)
	}

	if reportErr != nil {
		fmt.Fprintf(os.Stderr, "report error: %v\n", reportErr)
		return 2
	}

	// Determine exit code.
	for _, result := range results {
		if result.Status == check.Fail {
			return 1
		}
	}

	return 0
}

// filterChecks returns only checks whose type matches the supplied list.
func filterChecks(
	configured []config.ConfiguredCheck,
	filter string,
) []config.ConfiguredCheck {
	types := strings.Split(filter, ",")

	selected := make(map[string]bool)

	for _, t := range types {
		selected[strings.TrimSpace(t)] = true
	}

	filtered := make([]config.ConfiguredCheck, 0)

	for _, item := range configured {
		checkType, _ := item.Config["type"].(string)

		if selected[checkType] {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

func runList() int {
	fmt.Println("Available check types:")
	fmt.Println(check.Names())
	return 0
}

func printUsage() {
	fmt.Println(`Vitals - Project Environment Checker

Usage:
  vitals <command> [options]

Commands:
  check       Run project environment checks
  list        List available check types
  help        Show this help message

Check options:
  --json              Output results as JSON
  --only               Run selected check types
  --config             Specify configuration file

Examples:
  vitals check
  vitals check --json
  vitals check --only binary,port_free
  vitals check --config ./vitals.yaml
  vitals list`)
}
