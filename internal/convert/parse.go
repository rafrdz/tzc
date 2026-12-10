package convert

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

type civilDate struct {
	year  int
	month time.Month
	day   int
}

func (d civilDate) addDays(n int) civilDate {
	t := time.Date(d.year, d.month, d.day+n, 0, 0, 0, 0, time.UTC)
	return civilDate{t.Year(), t.Month(), t.Day()}
}

var (
	datedLayouts    = []string{"2006-01-02", "2 Jan 2006", "Jan 2 2006", "2 January 2006", "January 2 2006"}
	yearlessLayouts = []string{"2 Jan", "Jan 2", "2 January", "January 2"}
)

// Parse reads a sequence of tokens such as
//
//	2026-12-16 17:00-23:00 Fri 18 Dec 18:00-23:00
//
// Date tokens apply to every time or window that follows them until the next
// date. Times are interpreted in loc. Dates without a year resolve to the next
// occurrence on or after now's date.
func Parse(tokens []string, loc *time.Location, now time.Time) ([]Window, error) {
	now = now.In(loc)
	var (
		out      []Window
		dateToks []string
		current  *civilDate
	)
	for _, tok := range tokens {
		if !strings.Contains(tok, ":") {
			dateToks = append(dateToks, tok)
			continue
		}
		if len(dateToks) > 0 {
			d, err := parseDate(strings.Join(dateToks, " "), now)
			if err != nil {
				return nil, err
			}
			current, dateToks = &d, nil
		}
		if current == nil {
			return nil, fmt.Errorf("time %q needs a date before it (e.g. 2026-12-16 %s)", tok, tok)
		}
		w, err := parseWindow(tok, *current, loc)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	if len(dateToks) > 0 {
		return nil, fmt.Errorf("date %q has no time or window after it", strings.Join(dateToks, " "))
	}
	if len(out) == 0 {
		return nil, errors.New("no times given")
	}
	return out, nil
}

func parseDate(s string, now time.Time) (civilDate, error) {
	fields := strings.Fields(strings.ReplaceAll(s, ",", " "))
	var (
		weekday    time.Weekday
		hasWeekday bool
	)
	if len(fields) > 1 {
		weekday, hasWeekday = lookupWeekday(fields[0])
		if hasWeekday {
			fields = fields[1:]
		}
	}
	text := strings.Join(fields, " ")

	d, err := parseCivil(text, now)
	if err != nil {
		return civilDate{}, fmt.Errorf("invalid date %q: use YYYY-MM-DD, \"16 Dec\" or \"Wed 16 Dec\"", s)
	}
	if hasWeekday {
		actual := time.Date(d.year, d.month, d.day, 0, 0, 0, 0, time.UTC).Weekday()
		if actual != weekday {
			return civilDate{}, fmt.Errorf("date %q: %d %s %d is a %s, not a %s", s, d.day, d.month, d.year, actual, weekday)
		}
	}
	return d, nil
}

func parseCivil(text string, now time.Time) (civilDate, error) {
	for _, layout := range datedLayouts {
		if t, err := time.Parse(layout, text); err == nil {
			return civilDate{t.Year(), t.Month(), t.Day()}, nil
		}
	}
	for _, layout := range yearlessLayouts {
		t, err := time.Parse(layout, text)
		if err != nil {
			continue
		}
		d := civilDate{now.Year(), t.Month(), t.Day()}
		today := civilDate{now.Year(), now.Month(), now.Day()}
		if before(d, today) {
			d.year++
		}
		// Reject dates like 29 Feb in a non-leap year, which time.Date would roll over.
		if d.addDays(0) != d {
			return civilDate{}, fmt.Errorf("%d %s does not exist in %d", d.day, d.month, d.year)
		}
		return d, nil
	}
	return civilDate{}, errors.New("unrecognized date")
}

func before(a, b civilDate) bool {
	if a.year != b.year {
		return a.year < b.year
	}
	if a.month != b.month {
		return a.month < b.month
	}
	return a.day < b.day
}

func lookupWeekday(s string) (time.Weekday, bool) {
	s = strings.ToLower(s)
	for wd := time.Sunday; wd <= time.Saturday; wd++ {
		name := strings.ToLower(wd.String())
		if s == name || s == name[:3] {
			return wd, true
		}
	}
	return 0, false
}

// parseWindow parses "17:00" or "17:00-23:00" on date d. An end time at or
// before the start time is taken to be on the following day.
func parseWindow(tok string, d civilDate, loc *time.Location) (Window, error) {
	normalized := strings.ReplaceAll(tok, "–", "-")
	startText, endText, isRange := strings.Cut(normalized, "-")

	sh, sm, err := parseClock(startText)
	if err != nil {
		return Window{}, fmt.Errorf("invalid time %q in %q: use HH:MM", startText, tok)
	}
	start, err := at(d, sh, sm, loc)
	if err != nil {
		return Window{}, err
	}
	if !isRange {
		return Window{Start: start, End: start}, nil
	}

	eh, em, err := parseClock(endText)
	if err != nil {
		return Window{}, fmt.Errorf("invalid time %q in %q: use HH:MM", endText, tok)
	}
	endDate := d
	if eh*60+em <= sh*60+sm {
		endDate = d.addDays(1)
	}
	end, err := at(endDate, eh, em, loc)
	if err != nil {
		return Window{}, err
	}
	return Window{Start: start, End: end}, nil
}

func parseClock(s string) (hour, minute int, err error) {
	t, err := time.Parse("15:04", strings.TrimSpace(s))
	if err != nil {
		return 0, 0, err
	}
	return t.Hour(), t.Minute(), nil
}

func at(d civilDate, hour, minute int, loc *time.Location) (time.Time, error) {
	wall := time.Date(d.year, d.month, d.day, hour, minute, 0, 0, time.UTC)
	offsets := make(map[int]struct{})
	for delta := -48 * time.Hour; delta <= 48*time.Hour; delta += 30 * time.Minute {
		_, offset := wall.Add(delta).In(loc).Zone()
		offsets[offset] = struct{}{}
	}

	var matches []time.Time
	for offset := range offsets {
		candidate := wall.Add(-time.Duration(offset) * time.Second)
		if sameWallTime(candidate.In(loc), d, hour, minute) {
			matches = append(matches, candidate)
		}
	}
	switch len(matches) {
	case 0:
		return time.Time{}, fmt.Errorf("%04d-%02d-%02d %02d:%02d does not exist in %s (skipped by a daylight saving change)",
			d.year, d.month, d.day, hour, minute, loc)
	case 1:
		return matches[0].In(loc), nil
	default:
		sort.Slice(matches, func(i, j int) bool { return matches[i].Before(matches[j]) })
		return time.Time{}, fmt.Errorf("%04d-%02d-%02d %02d:%02d is ambiguous in %s (occurs at both %s and %s); use --from UTC to specify an instant",
			d.year, d.month, d.day, hour, minute, loc,
			matches[0].In(loc).Format("15:04 MST -07:00"),
			matches[1].In(loc).Format("15:04 MST -07:00"))
	}
}

func sameWallTime(t time.Time, d civilDate, hour, minute int) bool {
	return t.Year() == d.year && t.Month() == d.month && t.Day() == d.day &&
		t.Hour() == hour && t.Minute() == minute && t.Second() == 0
}
