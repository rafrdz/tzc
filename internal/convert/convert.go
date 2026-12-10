// Package convert parses dated times and windows and converts them between timezones.
package convert

import "time"

// Window is a span of time. A single point in time has Start equal to End.
type Window struct {
	Start time.Time
	End   time.Time
}

// IsInstant reports whether the window represents a single point in time.
func (w Window) IsInstant() bool {
	return w.Start.Equal(w.End)
}

// In returns the window expressed in loc.
func (w Window) In(loc *time.Location) Window {
	return Window{Start: w.Start.In(loc), End: w.End.In(loc)}
}
