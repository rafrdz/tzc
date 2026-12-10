// Package cmd implements the tzc command-line interface.
package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/rafrdz/tzc/internal/config"
	"github.com/rafrdz/tzc/internal/convert"
)

const longHelp = `Convert dated times and time windows from your home timezone into one or
more target timezones. Home and target zones come from the config file and
can be overridden with --from and --to.

Dates:   2026-12-16, 16 Dec, Dec 16, Wed 16 Dec (no year = next occurrence)
Times:   17:00
Windows: 17:00-23:00 (an end at or before the start is the next day)

A date applies to every time or window after it until the next date. Pass
"-" to read "<date> <time|window>" lines from stdin.`

const examples = `  tzc 2026-12-16 17:00-23:00
  tzc Wed 16 Dec 17:00-23:00 Fri 18 Dec 18:00-23:00 --to UTC,Europe/London
  tzc --format markdown - < windows.txt
  tzc doctor`

// Set by the Makefile for local builds. go install versions are read from
// Go's embedded build information when this remains "dev".
var version = "dev"

type options struct {
	configPath string
	from       string
	to         []string
	format     string
}

// usageError marks errors caused by invalid invocation; they exit with status 2.
type usageError struct{ error }

// Execute runs tzc with the process arguments and returns the exit status.
func Execute() int {
	return run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, time.Now())
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer, now time.Time) int {
	code := 0
	root := newRootCmd(now, &code)
	root.SetArgs(args)
	root.SetIn(stdin)
	root.SetOut(stdout)
	root.SetErr(stderr)

	cmd, err := root.ExecuteC()
	if err != nil {
		fmt.Fprintf(stderr, "tzc: %v\n", err)
		var ue usageError
		if errors.As(err, &ue) {
			fmt.Fprintf(stderr, "\n%s", cmd.UsageString())
			return 2
		}
		return 1
	}
	return code
}

func newRootCmd(now time.Time, code *int) *cobra.Command {
	var opts options
	root := &cobra.Command{
		Use:     "tzc <date> <time|window> [<time|window> ...] [<date> <time|window> ...]",
		Short:   "Convert dated times and time windows between timezones",
		Long:    longHelp,
		Example: examples,
		Version: buildVersion(),
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return usageError{errors.New("missing date and time")}
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runConvert(cmd, args, opts, now)
		},
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return usageError{err}
	})

	pf := root.PersistentFlags()
	pf.StringVar(&opts.configPath, "config", "",
		"config file path (default $"+config.EnvVar+", then ~/.config/tzc/config.yaml, then <user config dir>/tzc/config.yaml)")
	pf.StringVar(&opts.from, "from", "", "home timezone, e.g. America/Chicago (overrides config)")
	pf.StringSliceVar(&opts.to, "to", nil, "target timezone(s); repeatable or comma-separated (overrides config)")
	root.Flags().StringVar(&opts.format, "format", string(convert.Text), "output format: text or markdown")

	root.AddCommand(newDoctorCmd(&opts, now, code))
	root.AddCommand(newVersionCmd())
	return root
}

func buildVersion() string {
	if version != "dev" {
		return version
	}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return version
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func runConvert(cmd *cobra.Command, args []string, opts options, now time.Time) error {
	format, err := convert.ParseFormat(opts.format)
	if err != nil {
		return usageError{err}
	}
	to := cleanZones(opts.to)

	cfg, src, err := config.Load(opts.configPath)
	if err != nil {
		return err
	}
	if src.Path == "" && (opts.from == "" || len(to) == 0) {
		var using []string
		if opts.from == "" {
			using = append(using, "system timezone "+cfg.Home+" as home")
		}
		if len(to) == 0 {
			using = append(using, "UTC as the only target")
		}
		fmt.Fprintf(cmd.ErrOrStderr(), "tzc: warning: no config file found; using %s. Run 'tzc doctor' for details.\n",
			strings.Join(using, " and "))
	}
	if opts.from != "" {
		cfg.Home = opts.from
	}
	if len(to) > 0 {
		cfg.Targets = to
	}
	home, targets, err := cfg.Locations()
	if err != nil {
		return err
	}

	var windows []convert.Window
	if len(args) == 1 && args[0] == "-" {
		windows, err = parseLines(cmd.InOrStdin(), home, now)
	} else {
		windows, err = convert.Parse(args, home, now)
	}
	if err != nil {
		return err
	}
	return convert.Write(cmd.OutOrStdout(), windows, targets, format)
}

// cleanZones trims whitespace and drops empty entries, e.g. from "--to 'UTC, Asia/Tokyo'".
func cleanZones(zones []string) []string {
	var out []string
	for _, z := range zones {
		if z = strings.TrimSpace(z); z != "" {
			out = append(out, z)
		}
	}
	return out
}

func parseLines(r io.Reader, home *time.Location, now time.Time) ([]convert.Window, error) {
	var windows []convert.Window
	scanner := bufio.NewScanner(r)
	for n := 1; scanner.Scan(); n++ {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		ws, err := convert.Parse(strings.Fields(line), home, now)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", n, err)
		}
		windows = append(windows, ws...)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(windows) == 0 {
		return nil, errors.New("no times given on stdin")
	}
	return windows, nil
}
