package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoad(t *testing.T) {
	t.Setenv("TZ", "America/Chicago")
	t.Setenv(EnvVar, "")

	tests := []struct {
		name                          string
		content                       string
		want                          Config
		homeDefaulted, targetsDefault bool
	}{
		{"full", "home: Asia/Kolkata\ntargets:\n  - UTC\n  - Europe/London\n",
			Config{Home: "Asia/Kolkata", Targets: []string{"UTC", "Europe/London"}}, false, false},
		{"defaults targets to UTC", "home: Asia/Kolkata\n",
			Config{Home: "Asia/Kolkata", Targets: []string{"UTC"}}, false, true},
		{"empty file uses system zone", "",
			Config{Home: "America/Chicago", Targets: []string{"UTC"}}, true, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, tt.content)
			got, src, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
			if src.Path != path || src.HomeDefaulted != tt.homeDefaulted || src.TargetsDefaulted != tt.targetsDefault {
				t.Errorf("source = %+v, want path %s, home defaulted %v, targets defaulted %v",
					src, path, tt.homeDefaulted, tt.targetsDefault)
			}
		})
	}
}

func TestLoadUsesEnvVar(t *testing.T) {
	t.Setenv(EnvVar, writeFile(t, "home: Europe/Paris\n"))
	got, _, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if got.Home != "Europe/Paris" {
		t.Errorf("Home = %q, want Europe/Paris", got.Home)
	}
}

func TestLoadMissingDefaultFileUsesDefaults(t *testing.T) {
	t.Setenv(EnvVar, "")
	t.Setenv("TZ", "America/Chicago")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	got, src, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, Default()) {
		t.Errorf("got %+v, want defaults %+v", got, Default())
	}
	if src.Path != "" || len(src.Searched) == 0 || !src.HomeDefaulted || !src.TargetsDefaulted {
		t.Errorf("source = %+v, want no path, searched paths and both defaulted", src)
	}
}

func TestLoadDefaultPathPriority(t *testing.T) {
	write := func(t *testing.T, path, content string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	setup := func(t *testing.T) (dotConfig, userConfig string) {
		t.Setenv(EnvVar, "")
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_CONFIG_HOME", t.TempDir())
		dir, err := os.UserConfigDir()
		if err != nil {
			t.Fatal(err)
		}
		return filepath.Join(home, ".config", "tzc", "config.yaml"), filepath.Join(dir, "tzc", "config.yaml")
	}

	t.Run("~/.config wins", func(t *testing.T) {
		dotConfig, userConfig := setup(t)
		write(t, dotConfig, "home: Asia/Tokyo\n")
		write(t, userConfig, "home: Europe/Paris\n")
		got, src, err := Load("")
		if err != nil {
			t.Fatal(err)
		}
		if got.Home != "Asia/Tokyo" || src.Path != dotConfig {
			t.Errorf("Home = %q, want Asia/Tokyo from %s", got.Home, dotConfig)
		}
	})

	t.Run("falls back to user config dir", func(t *testing.T) {
		_, userConfig := setup(t)
		write(t, userConfig, "home: Europe/Paris\n")
		got, src, err := Load("")
		if err != nil {
			t.Fatal(err)
		}
		if got.Home != "Europe/Paris" || src.Path != userConfig {
			t.Errorf("Home = %q, want Europe/Paris from %s", got.Home, userConfig)
		}
	})
}

func TestLoadErrors(t *testing.T) {
	tests := []struct {
		name, path, wantErr string
	}{
		{"explicit missing file", filepath.Join(t.TempDir(), "nope.yaml"), "reading config"},
		{"unknown field", writeFile(t, "home: UTC\ntarget: [UTC]\n"), "field target not found"},
		{"bad yaml", writeFile(t, "home: [\n"), "parsing config"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Load(tt.path)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestLocations(t *testing.T) {
	home, targets, err := Config{Home: "America/Chicago", Targets: []string{"UTC", "Asia/Tokyo"}}.Locations()
	if err != nil {
		t.Fatal(err)
	}
	if home.String() != "America/Chicago" || len(targets) != 2 || targets[1].String() != "Asia/Tokyo" {
		t.Errorf("got home=%v targets=%v", home, targets)
	}

	for _, c := range []Config{
		{Home: "CT", Targets: []string{"UTC"}},
		{Home: "UTC", Targets: []string{"Mars/Olympus"}},
	} {
		if _, _, err := c.Locations(); err == nil || !strings.Contains(err.Error(), "IANA") {
			t.Errorf("%+v: err = %v, want IANA hint", c, err)
		}
	}
}
