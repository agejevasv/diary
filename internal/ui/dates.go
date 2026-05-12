package ui

import "time"

// dayFormat is the canonical wall-clock date string used everywhere a
// YYYY-MM-DD identifies an entry. It is timezone-neutral by construction:
// dateStr is built in UTC because year/month/day are independent of location
// when the time component is zero.
const dayFormat = "2006-01-02"

func dateStr(year int, month time.Month, day int) string {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Format(dayFormat)
}
