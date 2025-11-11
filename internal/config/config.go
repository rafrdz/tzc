package config

type Config struct {
	UserTimezone     string   `yaml:"user_timezone"`
	DisplayTimezones []string `yaml:"display_timezones"`
}
