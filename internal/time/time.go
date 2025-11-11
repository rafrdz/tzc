package time

import (
	"sort"
	"time"
)

type TimezoneInfo struct {
	Timezone string
	Time     string
	timeObj  time.Time // internal field for sorting
}

type ConversionResult struct {
	UserTimezone TimezoneInfo
	DisplayTimes []TimezoneInfo
}

func ConvertTime(userTimezone string, displayTimezones []string) (*ConversionResult, error) {
	now := time.Now().UTC()

	userLoc, err := time.LoadLocation(userTimezone)
	if err != nil {
		return nil, err
	}
	userTime := now.In(userLoc)

	result := &ConversionResult{
		UserTimezone: TimezoneInfo{
			Timezone: userTimezone,
			Time:     userTime.Format(time.RFC1123),
			timeObj:  userTime,
		},
		DisplayTimes: make([]TimezoneInfo, 0, len(displayTimezones)),
	}

	for _, tz := range displayTimezones {
		loc, err := time.LoadLocation(tz)
		if err != nil {
			return nil, err
		}
		displayTime := userTime.In(loc)
		result.DisplayTimes = append(result.DisplayTimes, TimezoneInfo{
			Timezone: tz,
			Time:     displayTime.Format(time.RFC1123),
			timeObj:  displayTime,
		})
	}

	// Sort display times by UTC offset (earliest/westernmost to latest/easternmost)
	sort.Slice(result.DisplayTimes, func(i, j int) bool {
		_, offsetI := result.DisplayTimes[i].timeObj.Zone()
		_, offsetJ := result.DisplayTimes[j].timeObj.Zone()
		return offsetI < offsetJ
	})

	return result, nil
}
