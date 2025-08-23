package timeutils

import (
	"time"
)

type Day struct {
	Year  int
	Month time.Month
	Day   int
}

func DayOf(t time.Time) Day {
	return Day{
		Year:  t.Year(),
		Month: t.Month(),
		Day:   t.Day(),
	}
}

func (d Day) Time() time.Time {
	return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC)
}
