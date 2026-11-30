package cron

import "time"

// SpecSchedule specifies a duty cycle (to the second granularity), based on a
// traditional crontab specification. It is computed initially and stored as bit sets.
type SpecSchedule struct {
	Second, Minute, Hour, Dom, Month, Dow uint64

	// Override location for this schedule.
	Location *time.Location
}

// bounds provides a range of acceptable values (plus a map of name to value).
type bounds struct {
	min, max    uint
	names       map[string]uint
	sundayAlias bool // Allow an explicit 7 after Saturday in weekday ranges.
}

// The bounds for each field.
var (
	seconds = bounds{min: 0, max: 59}
	minutes = bounds{min: 0, max: 59}
	hours   = bounds{min: 0, max: 23}
	dom     = bounds{min: 1, max: 31}
	months  = bounds{min: 1, max: 12, names: map[string]uint{
		"jan": 1,
		"feb": 2,
		"mar": 3,
		"apr": 4,
		"may": 5,
		"jun": 6,
		"jul": 7,
		"aug": 8,
		"sep": 9,
		"oct": 10,
		"nov": 11,
		"dec": 12,
	}}
	dow = bounds{min: 0, max: 6, sundayAlias: true, names: map[string]uint{
		"sun": 0,
		"mon": 1,
		"tue": 2,
		"wed": 3,
		"thu": 4,
		"fri": 5,
		"sat": 6,
	}}
)

const (
	// Set the top bit if a star was included in the expression.
	starBit = 1 << 63
)

// Next returns the next time this schedule is activated, greater than the given
// time.  If no time can be found to satisfy the schedule, return the zero time.
func (s *SpecSchedule) Next(t time.Time) time.Time {
	// Schedules without an explicit zone use the caller's location.
	origLocation := t.Location()
	if s.Location != time.Local {
		t = t.In(s.Location)
	}
	t = t.Add(time.Second - time.Duration(t.Nanosecond()))
	// Leap days can be eight years apart across a non-leap century year.
	yearLimit := t.Year() + 8

	for t.Year() <= yearLimit {
		year, month, day := t.Date()
		hour, minute, second := t.Clock()
		sinceHour := time.Duration(minute)*time.Minute + time.Duration(second)*time.Second
		sinceMidnight := time.Duration(hour)*time.Hour + sinceHour
		var advance time.Duration
		switch {
		case 1<<uint(month)&s.Month == 0:
			lastDay := time.Date(year, month+1, 0, 0, 0, 0, 0, time.UTC).Day()
			advance = time.Duration(lastDay-day+1)*24*time.Hour - sinceMidnight
		case !dayMatches(s, t):
			advance = 24*time.Hour - sinceMidnight
		case 1<<uint(hour)&s.Hour == 0:
			advance = time.Hour - sinceHour
		case 1<<uint(minute)&s.Minute == 0:
			advance = time.Minute - time.Duration(second)*time.Second
		case 1<<uint(second)&s.Second == 0:
			advance = time.Second
		default:
			return t.In(origLocation)
		}

		// The field boundary assumes the current UTC offset stays in effect.
		// At a zone transition, restart the search with the new local date and time.
		next := t.Add(advance)
		if _, end := t.ZoneBounds(); end.After(t) && end.Before(next) {
			next = end
		}
		t = next
	}

	return time.Time{}
}

// dayMatches returns true if the schedule's day-of-week and day-of-month
// restrictions are satisfied by the given time.
func dayMatches(s *SpecSchedule, t time.Time) bool {
	var (
		domMatch = 1<<uint(t.Day())&s.Dom > 0
		dowMatch = 1<<uint(t.Weekday())&s.Dow > 0
	)
	if s.Dom&starBit > 0 || s.Dow&starBit > 0 {
		return domMatch && dowMatch
	}
	return domMatch || dowMatch
}
