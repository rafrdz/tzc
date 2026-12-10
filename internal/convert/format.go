package convert

import (
	"fmt"
	"io"
	"strings"
	"time"
)

// Format selects the output style.
type Format string

const (
	Text     Format = "text"
	Markdown Format = "markdown"
)

// ParseFormat validates a format name.
func ParseFormat(s string) (Format, error) {
	switch f := Format(strings.ToLower(s)); f {
	case Text, Markdown:
		return f, nil
	}
	return "", fmt.Errorf("unknown format %q: use text or markdown", s)
}

const stamp = "Mon 2 Jan 15:04"

// Write prints each window in its own zone followed by its conversion into
// each target zone.
func Write(w io.Writer, windows []Window, targets []*time.Location, f Format) error {
	var b strings.Builder
	for i, win := range windows {
		if i > 0 {
			b.WriteString("\n")
		}
		header := fmt.Sprintf("%s %s", source(win), label(win))
		labels := make([]string, len(targets))
		width := 0
		for j, loc := range targets {
			labels[j] = label(win.In(loc))
			width = max(width, len(labels[j]))
		}

		switch f {
		case Markdown:
			fmt.Fprintf(&b, "**%s**\n", header)
			for j, loc := range targets {
				fmt.Fprintf(&b, "- %s: %s\n", labels[j], full(win.In(loc)))
			}
		default:
			fmt.Fprintf(&b, "%s\n", header)
			for j, loc := range targets {
				fmt.Fprintf(&b, "  %-*s  %s\n", width, labels[j], full(win.In(loc)))
			}
		}
	}
	_, err := io.WriteString(w, b.String())
	return err
}

// source renders the original window, omitting the end date when it matches the start.
func source(w Window) string {
	if w.IsInstant() {
		return w.Start.Format(stamp)
	}
	if sameDay(w.Start, w.End) {
		return fmt.Sprintf("%s – %s", w.Start.Format(stamp), w.End.Format("15:04"))
	}
	return full(w)
}

// full renders a window with the weekday and date on both ends.
func full(w Window) string {
	if w.IsInstant() {
		return w.Start.Format(stamp)
	}
	return fmt.Sprintf("%s – %s", w.Start.Format(stamp), w.End.Format(stamp))
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// label returns the zone name plus its abbreviation(s) for the window, e.g.
// "America/Chicago (CST)" or "America/Chicago (CST/CDT)" across a DST change.
func label(w Window) string {
	name := w.Start.Location().String()
	startAbbr, _ := w.Start.Zone()
	endAbbr, _ := w.End.Zone()
	abbr := startAbbr
	if endAbbr != startAbbr {
		abbr += "/" + endAbbr
	}
	if abbr == name || strings.ContainsAny(startAbbr, "+-") {
		return name
	}
	return fmt.Sprintf("%s (%s)", name, abbr)
}
