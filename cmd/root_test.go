package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRunStdinWithOverrides(t *testing.T) {
	cfg := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(cfg, []byte("home: Europe/London\ntargets: [Asia/Tokyo]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	stdin := strings.NewReader(`# windows for the release
2026-12-16 17:00-23:00

Fri 18 Dec 18:00-23:00
`)
	var stdout, stderr strings.Builder
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

	code := run([]string{"--config", cfg, "--from", "America/Chicago", "--to", "UTC", "-"}, stdin, &stdout, &stderr, now)
	if code != 0 {
		t.Fatalf("exit %d, stderr: %s", code, stderr.String())
	}
	want := `Wed 16 Dec 17:00 – 23:00 America/Chicago (CST)
  UTC  Wed 16 Dec 23:00 – Thu 17 Dec 05:00

Fri 18 Dec 18:00 – 23:00 America/Chicago (CST)
  UTC  Sat 19 Dec 00:00 – Sat 19 Dec 05:00
`
	if stdout.String() != want {
		t.Errorf("got:\n%s\nwant:\n%s", stdout.String(), want)
	}
}

func TestRunVersion(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)

	var outputs []string
	for _, args := range [][]string{{"--version"}, {"version"}} {
		var stdout, stderr strings.Builder
		if code := run(args, strings.NewReader(""), &stdout, &stderr, now); code != 0 {
			t.Fatalf("run(%v): exit %d, stderr: %s", args, code, stderr.String())
		}
		if !strings.HasPrefix(stdout.String(), "tzc version ") {
			t.Errorf("run(%v): version output = %q, want prefix %q", args, stdout.String(), "tzc version ")
		}
		if stderr.Len() != 0 {
			t.Errorf("run(%v): unexpected stderr: %q", args, stderr.String())
		}
		outputs = append(outputs, stdout.String())
	}
	if outputs[0] != outputs[1] {
		t.Errorf("--version output %q differs from version output %q", outputs[0], outputs[1])
	}
}

func TestRunErrors(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		args     []string
		stdin    string
		wantCode int
		wantErr  string
	}{
		{"no args", nil, "", 2, "Usage"},
		{"bad format", []string{"--from", "UTC", "--format", "html", "2026-12-16", "10:00"}, "", 2, "unknown format"},
		{"unknown flag", []string{"--bogus", "2026-12-16", "10:00"}, "", 2, "unknown flag: --bogus"},
		{"doctor with args", []string{"doctor", "extra"}, "", 2, "doctor takes no arguments"},
		{"version with args", []string{"version", "extra"}, "", 2, "version takes no arguments"},
		{"bad zone", []string{"--from", "CST", "2026-12-16", "10:00"}, "", 1, "IANA"},
		{"stdin line error", []string{"--from", "UTC", "-"}, "2026-12-16 10:00\nnonsense 10:00\n", 1, "line 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isolate(t)
			var stdout, stderr strings.Builder
			code := run(tt.args, strings.NewReader(tt.stdin), &stdout, &stderr, now)
			if code != tt.wantCode || !strings.Contains(stderr.String(), tt.wantErr) {
				t.Errorf("code=%d stderr=%q, want code=%d containing %q", code, stderr.String(), tt.wantCode, tt.wantErr)
			}
		})
	}
}

// isolate points config lookup at an empty home directory and returns it.
func isolate(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".xdg"))
	t.Setenv("TZC_CONFIG", "")
	t.Setenv("TZ", "America/Chicago")
	return home
}

func writeConfig(t *testing.T, home, content string) {
	t.Helper()
	dir := filepath.Join(home, ".config", "tzc")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestRunWarnsWithoutConfig(t *testing.T) {
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, time.UTC)
	tests := []struct {
		name     string
		config   string // "" means no config file
		args     []string
		wantWarn string // "" means no warning expected
	}{
		{"no config", "", []string{"2026-12-16", "17:00"},
			"no config file found; using system timezone America/Chicago as home and UTC as the only target"},
		{"no config, --from given", "", []string{"--from", "Asia/Tokyo", "2026-12-16", "17:00"},
			"no config file found; using UTC as the only target"},
		{"no config, --from and --to given", "", []string{"--from", "Asia/Tokyo", "--to", "UTC", "2026-12-16", "17:00"}, ""},
		{"flags after args", "", []string{"2026-12-16", "17:00", "--from", "Asia/Tokyo", "--to", "UTC, Europe/London"}, ""},
		{"config found", "home: America/Chicago\n", []string{"2026-12-16", "17:00"}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := isolate(t)
			if tt.config != "" {
				writeConfig(t, home, tt.config)
			}
			var stdout, stderr strings.Builder
			if code := run(tt.args, strings.NewReader(""), &stdout, &stderr, now); code != 0 {
				t.Fatalf("exit %d, stderr: %s", code, stderr.String())
			}
			if tt.wantWarn == "" && stderr.Len() > 0 {
				t.Errorf("unexpected stderr: %q", stderr.String())
			}
			if tt.wantWarn != "" && !strings.Contains(stderr.String(), tt.wantWarn) {
				t.Errorf("stderr = %q, want containing %q", stderr.String(), tt.wantWarn)
			}
			if !strings.Contains(stdout.String(), "Wed 16 Dec 17:00") {
				t.Errorf("stdout missing conversion: %q", stdout.String())
			}
		})
	}
}
