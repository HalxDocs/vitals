package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
	fixpkg "github.com/Inengs/vitals/internal/fix"
	"github.com/Inengs/vitals/internal/initcmd"
	"github.com/Inengs/vitals/internal/report"
	"github.com/Inengs/vitals/internal/runner"

	// Register all available check types.
	_ "github.com/Inengs/vitals/internal/check"
)

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) < 2 { // No command supplied.
		printUsage() // Print usage information.
		return 2     // Exit with code 2 to indicate incorrect usage.
	}

	switch os.Args[1] {
	case "check":
		return runCheck(os.Args[2:]) // Run the "check" command with the remaining arguments.
	case "fix":
		return runFix(os.Args[2:])
	case "init":
		return runInit(os.Args[2:])

	case "list":
		return runList() // Run the "list" command to display available check types.

	case "help", "--help", "-h":
		printUsage() // Print usage information for the "help" command.
		return 0

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		return 2
	}
}

func runInit(args []string) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	force := flags.Bool("force", false, "replace an existing vitals.yaml")
	stdout := flags.Bool("stdout", false, "print YAML without writing a file")
	dir := flags.String("dir", ".", "project directory to scan")
	if flags.Parse(args) != nil {
		return 2
	}
	entries, err := initcmd.Detect(os.DirFS(*dir))
	if err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		return 1
	}
	data, err := initcmd.Render(entries)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		return 1
	}
	if *stdout {
		_, _ = os.Stdout.Write(data)
		if len(entries) == 0 {
			fmt.Fprintln(os.Stderr, "Nothing detected; printed a minimal template.")
		}
		return 0
	}
	target := filepath.Join(*dir, "vitals.yaml")
	if !*force {
		f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot create %s: %v\n", target, err)
			return 1
		}
		if _, err = f.Write(data); err == nil {
			err = f.Close()
		} else {
			f.Close()
			os.Remove(target)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", target, err)
			return 1
		}
	} else {
		f, err := os.CreateTemp(*dir, ".vitals-*.yaml")
		if err != nil {
			fmt.Fprintf(os.Stderr, "create temporary config: %v\n", err)
			return 1
		}
		tmp := f.Name()
		defer os.Remove(tmp)
		if err = f.Chmod(0644); err == nil {
			_, err = f.Write(data)
		}
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err == nil {
			err = os.Rename(tmp, target)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", target, err)
			return 1
		}
	}
	if len(entries) == 0 {
		fmt.Fprintln(os.Stderr, "Nothing detected; created a minimal template.")
	}
	fmt.Printf("Created vitals.yaml with %d checks. Review it, then run: vitals check\n", len(entries))
	return 0
}

func runFix(args []string) int {
	flags := flag.NewFlagSet("fix", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	yes := flags.Bool("yes", false, "apply fixes without prompting")
	configPath := flags.String("config", "vitals.yaml", "configuration file")
	only := flags.String("only", "", "run only selected check types")
	allowExec := flags.Bool("allow-exec", false, "allow command checks to run shell code from the config file (trusted repositories only)")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if os.Getenv("CI") != "" && !*yes {
		fmt.Fprintln(os.Stderr, "refusing to prompt in CI; pass --yes to apply fixes")
		return 1
	}
	if !*yes {
		if info, err := os.Stdin.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
			fmt.Fprintln(os.Stderr, "refusing to prompt without interactive stdin; pass --yes to apply fixes")
			return 1
		}
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		reportConfigError(*configPath, err)
		return 2
	}
	configured, err := cfg.BuildChecks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "check configuration error: %v\n", err)
		return 2
	}
	if *only != "" {
		configured = filterChecks(configured, *only)
		if len(configured) == 0 {
			fmt.Fprintln(os.Stderr, "no checks matched the supplied filter")
			return 2
		}
	}
	ctx := check.WithExecAllowed(context.Background(), *allowExec)
	run := func() []check.Result { return runner.Run(ctx, configured, 4, 5*time.Second) }
	results := run()
	if err := fixpkg.Apply(ctx, configured, results, *yes); err != nil {
		fmt.Fprintf(os.Stderr, "fix error: %v\n", err)
	}
	results = run()
	if err := report.Text(os.Stdout, results); err != nil {
		fmt.Fprintf(os.Stderr, "report error: %v\n", err)
		return 2
	}
	for _, result := range results {
		if result.Status == check.Fail {
			return 1
		}
	}
	return 0
}

func runCheck(args []string) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	jsonOutput := flags.Bool("json", false, "output results as JSON")
	only := flags.String("only", "", "run only selected check types")
	configPath := flags.String("config", "vitals.yaml", "configuration file")
	allowExec := flags.Bool("allow-exec", false, "allow command checks to run shell code from the config file (trusted repositories only)")

	if err := flags.Parse(args); err != nil {
		return 2
	}

	// Load configuration.
	cfg, err := config.Load(*configPath)
	if err != nil {
		reportConfigError(*configPath, err)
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
	ctx := check.WithExecAllowed(context.Background(), *allowExec)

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

// reportConfigError prints a friendly message when the config file is
// missing, and the raw error for anything else (bad YAML, missing type...).
func reportConfigError(path string, err error) {
	if errors.Is(err, fs.ErrNotExist) {
		if path == "vitals.yaml" {
			fmt.Fprintln(os.Stderr, "No vitals.yaml found in this directory.")
			fmt.Fprintln(os.Stderr, "Run `vitals init` to generate one from your project, then `vitals check`.")
		} else {
			fmt.Fprintf(os.Stderr, "Config file %s not found.\n", path)
		}
		return
	}

	fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
}

func printUsage() {
	fmt.Println(`Vitals - Project Environment Checker

Usage:
  vitals <command> [options]

Commands:
  check       Run project environment checks
  list        List available check types
  init        Generate a starter vitals.yaml
  fix         Apply available fixes and re-check
  help        Show this help message

Check options:
  --json              Output results as JSON
  --only               Run selected check types
  --config             Specify configuration file
  --allow-exec         Let "command" checks run shell code from the config. Off by default: only use it on repositories you trust.

Examples:
  vitals check
  vitals check --json
  vitals check --only binary,port_free
  vitals check --config ./vitals.yaml
  vitals check --allow-exec
  vitals list`)
}
