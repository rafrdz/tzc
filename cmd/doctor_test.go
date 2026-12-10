package cmd

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDoctor(t *testing.T) {
	now := time.Date(2026, 12, 10, 15, 30, 0, 0, time.UTC)
	tests := []struct {
		name     string
		config   string // "" means no config file
		args     []string
		wantCode int
		want     []string
	}{
		{"no config", "", nil, 0, []string{
			"! No config file found. Searched:",
			filepath.Join("~", ".config", "tzc", "config.yaml"),
			"✓ America/Chicago (system timezone; no config file)",
			"✓ UTC (default)",
			"Thu 10 Dec 09:30 America/Chicago (CST)",
			"UTC  Thu 10 Dec 15:30",
			"No errors, 1 warning",
		}},
		{"config found", "home: Europe/London\ntargets: [Asia/Tokyo]\n", nil, 0, []string{
			"✓ " + filepath.Join("~", ".config", "tzc", "config.yaml"),
			"✓ Europe/London (config)",
			"✓ Asia/Tokyo (config)",
			"No problems found",
		}},
		{"flags override config", "home: Europe/London\n", []string{"--from", "Asia/Tokyo", "--to", "UTC"}, 0, []string{
			"✓ Asia/Tokyo (--from)",
			"✓ UTC (--to)",
		}},
		{"invalid zone", "home: America/Chicago\ntargets: [UTC, Mars/Base]\n", nil, 1, []string{
			"✗ Mars/Base (config): unknown timezone",
			"1 error, 0 warnings",
		}},
		{"unparsable config", "home: [\n", nil, 1, []string{
			"✗ parsing config",
			"1 error, 0 warnings",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home := isolate(t)
			if tt.config != "" {
				writeConfig(t, home, tt.config)
			}
			var stdout, stderr strings.Builder
			code := run(append(tt.args, "doctor"), strings.NewReader(""), &stdout, &stderr, now)
			if code != tt.wantCode {
				t.Errorf("exit %d, want %d; stderr: %s", code, tt.wantCode, stderr.String())
			}
			for _, want := range tt.want {
				if !strings.Contains(stdout.String(), want) {
					t.Errorf("output missing %q:\n%s", want, stdout.String())
				}
			}
		})
	}
}
