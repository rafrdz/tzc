package convert

import (
	"strings"
	"testing"
	"time"
)

func mustLoad(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

func TestParseToUTC(t *testing.T) {
	chicago := mustLoad(t, "America/Chicago")
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, chicago)

	tests := []struct {
		name  string
		input string
		want  [][2]string // UTC start, end in RFC 3339
	}{
		{"wed window crosses UTC midnight", "2026-12-16 17:00-23:00",
			[][2]string{{"2026-12-16T23:00:00Z", "2026-12-17T05:00:00Z"}}},
		{"fri window starts next UTC day", "Fri 18 Dec 18:00-23:00",
			[][2]string{{"2026-12-19T00:00:00Z", "2026-12-19T05:00:00Z"}}},
		{"sat window, yearless date", "19 Dec 19:00-22:00",
			[][2]string{{"2026-12-20T01:00:00Z", "2026-12-20T04:00:00Z"}}},
		{"multiple dates and windows", "2026-12-16 17:00-23:00 08:00 Dec 18 18:00-23:00",
			[][2]string{
				{"2026-12-16T23:00:00Z", "2026-12-17T05:00:00Z"},
				{"2026-12-16T14:00:00Z", "2026-12-16T14:00:00Z"},
				{"2026-12-19T00:00:00Z", "2026-12-19T05:00:00Z"},
			}},
		{"end before start is next local day", "2026-12-16 22:00-02:00",
			[][2]string{{"2026-12-17T04:00:00Z", "2026-12-17T08:00:00Z"}}},
		{"equal start and end is 24 hours", "2026-12-16 09:00-09:00",
			[][2]string{{"2026-12-16T15:00:00Z", "2026-12-17T15:00:00Z"}}},
		{"spring forward inside window", "2026-03-08 01:00-04:00",
			[][2]string{{"2026-03-08T07:00:00Z", "2026-03-08T09:00:00Z"}}},
		{"fall back inside window", "2026-11-01 00:00-03:00",
			[][2]string{{"2026-11-01T05:00:00Z", "2026-11-01T09:00:00Z"}}},
		{"summer uses CDT", "2026-07-01 12:00",
			[][2]string{{"2026-07-01T17:00:00Z", "2026-07-01T17:00:00Z"}}},
		{"yearless past date rolls to next year", "Jan 5 10:00",
			[][2]string{{"2027-01-05T16:00:00Z", "2027-01-05T16:00:00Z"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(strings.Fields(tt.input), chicago, now)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d windows, want %d", len(got), len(tt.want))
			}
			for i, w := range got {
				u := w.In(time.UTC)
				if s, e := u.Start.Format(time.RFC3339), u.End.Format(time.RFC3339); s != tt.want[i][0] || e != tt.want[i][1] {
					t.Errorf("window %d = %s – %s, want %s – %s", i, s, e, tt.want[i][0], tt.want[i][1])
				}
			}
		})
	}
}

func TestParseErrors(t *testing.T) {
	chicago := mustLoad(t, "America/Chicago")
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, chicago)

	tests := []struct {
		input, wantErr string
	}{
		{"17:00-23:00", "needs a date"},
		{"2026-12-16", "has no time"},
		{"2026-13-01 10:00", "invalid date"},
		{"Thu 16 Dec 17:00", "is a Wednesday, not a Thursday"},
		{"2026-12-16 25:00", "invalid time"},
		{"2026-12-16 17:00-2300", "invalid time"},
		{"2026-03-08 02:30", "does not exist"},
		{"2026-11-01 01:30", "ambiguous in America/Chicago"},
		{"2026-11-01 00:30-01:30", "ambiguous in America/Chicago"},
		{"29 Feb 10:00", "invalid date"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			_, err := Parse(strings.Fields(tt.input), chicago, now)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("err = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}

func TestWrite(t *testing.T) {
	chicago := mustLoad(t, "America/Chicago")
	london := mustLoad(t, "Europe/London")
	now := time.Date(2026, 12, 10, 9, 0, 0, 0, chicago)
	windows, err := Parse(strings.Fields("2026-12-16 17:00-23:00 2026-12-19 19:00"), chicago, now)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		format Format
		want   string
	}{
		{Text, `Wed 16 Dec 17:00 – 23:00 America/Chicago (CST)
  UTC                  Wed 16 Dec 23:00 – Thu 17 Dec 05:00
  Europe/London (GMT)  Wed 16 Dec 23:00 – Thu 17 Dec 05:00

Sat 19 Dec 19:00 America/Chicago (CST)
  UTC                  Sun 20 Dec 01:00
  Europe/London (GMT)  Sun 20 Dec 01:00
`},
		{Markdown, `**Wed 16 Dec 17:00 – 23:00 America/Chicago (CST)**
- UTC: Wed 16 Dec 23:00 – Thu 17 Dec 05:00
- Europe/London (GMT): Wed 16 Dec 23:00 – Thu 17 Dec 05:00

**Sat 19 Dec 19:00 America/Chicago (CST)**
- UTC: Sun 20 Dec 01:00
- Europe/London (GMT): Sun 20 Dec 01:00
`},
	}
	for _, tt := range tests {
		t.Run(string(tt.format), func(t *testing.T) {
			var b strings.Builder
			if err := Write(&b, windows, []*time.Location{time.UTC, london}, tt.format); err != nil {
				t.Fatal(err)
			}
			if b.String() != tt.want {
				t.Errorf("got:\n%s\nwant:\n%s", b.String(), tt.want)
			}
		})
	}
}
