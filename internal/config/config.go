// Package config loads tzc's home and target timezone settings.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// EnvVar names the environment variable that overrides the config file path.
const EnvVar = "TZC_CONFIG"

// Config holds the home timezone and the zones to convert into.
type Config struct {
	Home    string   `yaml:"home"`
	Targets []string `yaml:"targets"`
}

// Default returns the config used when no config file exists.
func Default() Config {
	c := Config{}
	c.applyDefaults()
	return c
}

// DefaultPaths returns the config file locations searched, in priority order:
// ~/.config/tzc/config.yaml, then tzc/config.yaml under os.UserConfigDir
// (~/Library/Application Support on macOS) when that is a different path.
func DefaultPaths() []string {
	var paths []string
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths, filepath.Join(home, ".config", "tzc", "config.yaml"))
	}
	if dir, err := os.UserConfigDir(); err == nil {
		p := filepath.Join(dir, "tzc", "config.yaml")
		if len(paths) == 0 || paths[0] != p {
			paths = append(paths, p)
		}
	}
	return paths
}

// Source describes where a loaded Config came from.
type Source struct {
	// Path is the config file that was read, or "" if none was found.
	Path string
	// Searched lists the paths checked, in order.
	Searched []string
	// HomeDefaulted and TargetsDefaulted report which settings were filled in
	// with defaults because the config file was missing or omitted them.
	HomeDefaulted    bool
	TargetsDefaulted bool
}

// Load reads the config from path. If path is empty, the TZC_CONFIG
// environment variable is used, then the first existing file in DefaultPaths.
// A missing file is only an error when the path was given explicitly (by
// argument or environment). The returned Source is populated even on error.
func Load(path string) (Config, Source, error) {
	if path == "" {
		path = os.Getenv(EnvVar)
	}
	if path != "" {
		src := Source{Path: path, Searched: []string{path}}
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, src, fmt.Errorf("reading config: %w", err)
		}
		return parse(data, src)
	}

	var src Source
	for _, p := range DefaultPaths() {
		src.Searched = append(src.Searched, p)
		data, err := os.ReadFile(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		src.Path = p
		if err != nil {
			return Config{}, src, fmt.Errorf("reading config: %w", err)
		}
		return parse(data, src)
	}
	c := Default()
	src.HomeDefaulted, src.TargetsDefaulted = true, true
	return c, src, nil
}

func parse(data []byte, src Source) (Config, Source, error) {
	var c Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&c); err != nil && !errors.Is(err, io.EOF) {
		return Config{}, src, fmt.Errorf("parsing config %s: %w", src.Path, err)
	}
	src.HomeDefaulted, src.TargetsDefaulted = c.applyDefaults()
	return c, src, nil
}

func (c *Config) applyDefaults() (home, targets bool) {
	if c.Home == "" {
		c.Home, home = SystemZone(), true
	}
	if len(c.Targets) == 0 {
		c.Targets, targets = []string{"UTC"}, true
	}
	return home, targets
}

// Locations resolves the configured zone names.
func (c Config) Locations() (home *time.Location, targets []*time.Location, err error) {
	home, err = loadZone("home", c.Home)
	if err != nil {
		return nil, nil, err
	}
	for _, name := range c.Targets {
		loc, err := loadZone("target", name)
		if err != nil {
			return nil, nil, err
		}
		targets = append(targets, loc)
	}
	return home, targets, nil
}

func loadZone(kind, name string) (*time.Location, error) {
	loc, err := time.LoadLocation(strings.TrimSpace(name))
	if err != nil {
		return nil, fmt.Errorf("unknown %s timezone %q: use an IANA name such as America/Chicago or UTC", kind, name)
	}
	return loc, nil
}

// SystemZone returns the IANA name of the system timezone when it can be
// determined, falling back to "Local".
func SystemZone() string {
	if tz := strings.TrimPrefix(os.Getenv("TZ"), ":"); tz != "" {
		return tz
	}
	if target, err := os.Readlink("/etc/localtime"); err == nil {
		const marker = "zoneinfo/"
		if i := strings.LastIndex(target, marker); i >= 0 {
			return target[i+len(marker):]
		}
	}
	return "Local"
}
