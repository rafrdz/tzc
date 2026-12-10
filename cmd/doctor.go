package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/rafrdz/tzc/internal/config"
	"github.com/rafrdz/tzc/internal/convert"
)

func newDoctorCmd(opts *options, now time.Time, code *int) *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the config file and timezones",
		Long: `Report which config file is used (or where tzc looked), where the home and
target timezones come from, whether they are valid, and the current time in
each. Exits with status 1 if the config file can't be read or a timezone is
invalid; a missing config file is only a warning.`,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usageError{errors.New("doctor takes no arguments")}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			*code = doctor(cmd.OutOrStdout(), opts.configPath, opts.from, cleanZones(opts.to), now)
			return nil
		},
	}
}

type report struct {
	w                io.Writer
	warnings, errors int
}

func (r *report) section(title string) { fmt.Fprintf(r.w, "\n%s\n", title) }
func (r *report) ok(format string, a ...any) {
	fmt.Fprintf(r.w, "  ✓ %s\n", fmt.Sprintf(format, a...))
}
func (r *report) warn(format string, a ...any) {
	r.warnings++
	fmt.Fprintf(r.w, "  ! %s\n", fmt.Sprintf(format, a...))
}
func (r *report) fail(format string, a ...any) {
	r.errors++
	fmt.Fprintf(r.w, "  ✗ %s\n", fmt.Sprintf(format, a...))
}
func (r *report) note(format string, a ...any) {
	fmt.Fprintf(r.w, "    %s\n", fmt.Sprintf(format, a...))
}

// doctor reports which config file is used, where each setting comes from and
// whether the timezones are valid. It returns 1 only when something is broken;
// a missing config file is a warning.
func doctor(w io.Writer, cfgPath, from string, to []string, now time.Time) int {
	r := &report{w: w}
	fmt.Fprintln(w, "tzc doctor")

	r.section("Config file")
	cfg, src, err := config.Load(cfgPath)
	switch {
	case err != nil:
		r.fail("%v", err)
	case src.Path != "":
		r.ok("%s", tilde(src.Path))
	default:
		r.warn("No config file found. Searched:")
		for _, p := range src.Searched {
			r.note("  %s", tilde(p))
		}
		if len(src.Searched) > 0 {
			r.note("Create %s, for example:", tilde(src.Searched[0]))
			r.note("  home: %s", cfg.Home)
			r.note("  targets:")
			r.note("    - UTC")
		}
	}
	if err != nil {
		return r.summary()
	}

	r.section("Home timezone")
	homeName, homeFrom := cfg.Home, "config"
	switch {
	case from != "":
		homeName, homeFrom = from, "--from"
	case src.HomeDefaulted && src.Path == "":
		homeFrom = "system timezone; no config file"
	case src.HomeDefaulted:
		homeFrom = "system timezone; not set in config"
	}
	home := r.zone(homeName, homeFrom)
	if home != nil && homeName == "Local" {
		r.warn("Could not determine the system timezone's IANA name; set home in the config file")
	}

	r.section("Target timezones")
	targetNames, targetsFrom := cfg.Targets, "config"
	switch {
	case len(to) > 0:
		targetNames, targetsFrom = to, "--to"
	case src.TargetsDefaulted:
		targetsFrom = "default"
	}
	var targets []*time.Location
	for _, name := range targetNames {
		if loc := r.zone(name, targetsFrom); loc != nil {
			targets = append(targets, loc)
		}
	}

	if home != nil && len(targets) > 0 {
		r.section("Current time")
		var b strings.Builder
		t := now.In(home).Truncate(time.Minute)
		_ = convert.Write(&b, []convert.Window{{Start: t, End: t}}, targets, convert.Text)
		for _, line := range strings.Split(strings.TrimRight(b.String(), "\n"), "\n") {
			fmt.Fprintf(w, "  %s\n", line)
		}
	}

	return r.summary()
}

func (r *report) zone(name, from string) *time.Location {
	loc, err := time.LoadLocation(strings.TrimSpace(name))
	if err != nil {
		r.fail("%s (%s): unknown timezone; use an IANA name such as America/Chicago or UTC", name, from)
		return nil
	}
	r.ok("%s (%s)", name, from)
	return loc
}

func (r *report) summary() int {
	fmt.Fprintln(r.w)
	switch {
	case r.errors > 0:
		fmt.Fprintf(r.w, "%s, %s\n", plural(r.errors, "error"), plural(r.warnings, "warning"))
		return 1
	case r.warnings > 0:
		fmt.Fprintf(r.w, "No errors, %s\n", plural(r.warnings, "warning"))
	default:
		fmt.Fprintln(r.w, "No problems found")
	}
	return 0
}

func plural(n int, word string) string {
	if n == 1 {
		return "1 " + word
	}
	return fmt.Sprintf("%d %ss", n, word)
}

// tilde shortens paths under the user's home directory to ~/...
func tilde(path string) string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return path
	}
	if rest, ok := strings.CutPrefix(path, home+string(filepath.Separator)); ok {
		return filepath.Join("~", rest)
	}
	return path
}
