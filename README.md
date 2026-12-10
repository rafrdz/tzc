# tzc

CLI timezone converter. Give it a date and times or time windows in your home timezone, and it prints them in each of your target timezones, with dates included so midnight crossings are obvious.

```
$ tzc 2026-12-16 17:00-23:00 Fri 18 Dec 18:00-23:00
Wed 16 Dec 17:00 – 23:00 America/Chicago (CST)
  UTC  Wed 16 Dec 23:00 – Thu 17 Dec 05:00

Fri 18 Dec 18:00 – 23:00 America/Chicago (CST)
  UTC  Sat 19 Dec 00:00 – Sat 19 Dec 05:00
```

## Install

Requires Go 1.27.4 or newer to install from source.

```sh
go install github.com/rafrdz/tzc@latest
```

If the repository is private, configure Git credentials for GitHub (for example, `gh auth setup-git`) and set `GOPRIVATE=github.com/rafrdz/tzc` when running `go install`.

`go install` puts the executable in `$GOBIN` (or `$GOPATH/bin`). Alternatively, clone the repo and run `make install` to install it into `~/.local/bin`. Ensure the chosen directory is on your `PATH`.

To install into a different prefix, use `make install PREFIX=/usr/local`. `DESTDIR` is also supported for staged/package installs. Remove a local installation with `make uninstall` (using the same `PREFIX` and `DESTDIR`, if set).

Run `make` to build a local binary at `bin/tzc`. The timezone database is embedded, so the binary doesn't depend on the system's copy.

Run `tzc --version` or `tzc version` to see the installed version. `go install` embeds the module version; Makefile builds use `git describe` (override with `make build VERSION=v1.2.3`).

## Configuration

`tzc` uses the first `config.yaml` it finds, in this order:

1. `--config <path>`
2. The `TZC_CONFIG` environment variable
3. `~/.config/tzc/config.yaml`

A path given by `--config` or `TZC_CONFIG` must exist.

```yaml
home: America/Chicago
targets:
  - UTC
  - Europe/London
```

Use IANA timezone names (`America/Chicago`), not abbreviations (`CST`), so daylight saving time is handled correctly. Without a config file, `home` is the system timezone and `targets` is `[UTC]`, and `tzc` prints a warning to stderr (unless both `--from` and `--to` are given).

### Checking your setup

`tzc doctor` reports which config file is used (or where it looked), where the home and target timezones come from, whether they're valid, and the current time in each:

```
$ tzc doctor
tzc doctor

Config file
  ✓ ~/.config/tzc/config.yaml

Home timezone
  ✓ America/Chicago (config)

Target timezones
  ✓ UTC (config)
  ✓ Asia/Tokyo (config)

Current time
  Thu 10 Dec 11:04 America/Chicago (CST)
    UTC               Thu 10 Dec 17:04
    Asia/Tokyo (JST)  Fri 11 Dec 02:04

No problems found
```

It exits with status 1 if the config file can't be read or a timezone is invalid. A missing config file is only a warning.

## Usage

```
tzc [flags] <date> <time|window> [<time|window> ...] [<date> <time|window> ...]
tzc [flags] -        read "<date> <time|window>" lines from stdin
tzc [flags] doctor   check the config file and timezones
tzc version         print the tzc version
```

- **Dates:** `2026-12-16`, `16 Dec`, `Dec 16`, `Wed 16 Dec`. Without a year, the next occurrence is used. A weekday is checked against the date.
- **Times:** `17:00`
- **Windows:** `17:00-23:00`. An end time at or before the start time is on the next day (`22:00-02:00`; `09:00-09:00` means the same local time the next day, which may not be exactly 24 hours across a daylight saving change).
- A date applies to every time after it until the next date.
- Local times skipped or repeated by a daylight saving change are rejected. For a repeated time, use `--from UTC` and provide the intended UTC time to specify the instant.

Flags can go anywhere on the command line, e.g. `tzc 2026-12-16 17:00 --to UTC,Asia/Tokyo`:

| Flag | Description |
|---|---|
| `--from <zone>` | Override the home timezone |
| `--to <zone>` | Override the target timezones (repeatable or comma-separated) |
| `--config <path>` | Config file path |
| `--format text\|markdown` | Output format (default `text`) |

Run `tzc --help` or `tzc doctor --help` for full help.

Several windows from stdin, as Markdown for pasting into chat:

```sh
tzc --format markdown - <<EOF
2026-12-16 17:00-23:00
2026-12-18 18:00-23:00
2026-12-19 19:00-22:00
EOF
```

Blank lines and lines starting with `#` are ignored.

### Shell completion

`tzc completion <bash|zsh|fish|powershell>` prints a completion script. For example, with zsh:

```sh
tzc completion zsh > "${fpath[1]}/_tzc"
```

Run `tzc completion <shell> --help` for setup instructions for each shell.

## Development

| Command | Description |
|---|---|
| `make` / `make build` | Build `bin/tzc` |
| `make test` | Run tests |
| `make vet` | Run `go vet` |
| `make fmt` | Format code with `gofmt` |
| `make check` | Vet, test and check formatting |
| `make install` | Build and install `tzc` into `$(PREFIX)/bin` (default `~/.local/bin`) |
| `make uninstall` | Remove the local installation |
| `make clean` | Remove `bin/` |

### Releasing

GitHub Actions runs `make check` from a clean checkout on Linux and macOS using the minimum Go version in `go.mod`.

After pushing the release commit to `origin/main` and confirming CI passes, run this from a clean checkout with GitHub CLI authenticated:

```sh
make release v0.1.0
```

This creates the tag and publishes a GitHub release with automatically generated notes. Use a new stable `v0.x.y` or `v1.x.y` tag. After publishing, CI installs that exact tag with `go install` on both platforms and verifies that `tzc --version` and `tzc version` both report the release version.
