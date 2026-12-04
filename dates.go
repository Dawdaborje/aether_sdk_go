package aethersdk

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

const DateLayout = "2006-01-02"

func ParseDate(text string) (time.Time, error) {
	d, e := time.Parse(DateLayout, text)
	if e != nil {
		return time.Time{}, MessageError(fmt.Sprintf("`%s` is not a date like 2026-10-03", text))
	}
	return d, nil
}
func FormatDate(date time.Time) string { return date.Format(DateLayout) }
func ParseOptionalDate(text *string) (*time.Time, error) {
	if text == nil || strings.TrimSpace(*text) == "" {
		return nil, nil
	}
	d, e := ParseDate(*text)
	if e != nil {
		return nil, e
	}
	return &d, nil
}
func CheckDateOrder(start time.Time, end *time.Time, what string) error {
	if end != nil && end.Before(start) {
		return MessageError(fmt.Sprintf("%s: the end (%s) is before the start (%s)", what, FormatDate(*end), FormatDate(start)))
	}
	return nil
}
func PeriodsOverlap(aStart time.Time, aEnd *time.Time, bStart time.Time, bEnd *time.Time) bool {
	return !(aEnd != nil && aEnd.Before(bStart) || bEnd != nil && bEnd.Before(aStart))
}

type Calendar struct {
	Weekend  []time.Weekday
	Holidays []time.Time
}

func DefaultCalendar() Calendar { return Calendar{Weekend: []time.Weekday{time.Saturday, time.Sunday}} }
func (c Calendar) IsWorkingDay(d time.Time) bool {
	for _, w := range c.Weekend {
		if d.Weekday() == w {
			return false
		}
	}
	for _, h := range c.Holidays {
		if h.Year() == d.Year() && h.Month() == d.Month() && h.Day() == d.Day() {
			return false
		}
	}
	return true
}
func (c Calendar) WorkingDays(start, end time.Time) uint32 {
	if end.Before(start) {
		return 0
	}
	n := uint32(0)
	for d := start; !d.After(end); d = d.AddDate(0, 0, 1) {
		if c.IsWorkingDay(d) {
			n++
		}
	}
	return n
}
func (c Calendar) NextWorkingDay(d time.Time) time.Time {
	for i := 0; i < 366; i++ {
		if c.IsWorkingDay(d) {
			return d
		}
		d = d.AddDate(0, 0, 1)
	}
	return d
}
func ParseDateTime(text string) (time.Time, error) {
	t, e := time.Parse(time.RFC3339, text)
	if e != nil {
		return time.Time{}, MessageError(fmt.Sprintf("`%s` is not a timestamp like 2026-10-05T08:03:00Z", text))
	}
	return t.UTC(), nil
}
func FormatDateTime(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05Z") }
func ParseTime(text string) (time.Time, error) {
	t, e := time.Parse("15:04", strings.TrimSpace(text))
	if e != nil {
		return time.Time{}, MessageError(fmt.Sprintf("`%s` is not a time like 08:30", text))
	}
	return t, nil
}

type HolidayRow struct {
	Date      time.Time
	Recurring bool
}

func HolidayDates(rows []HolidayRow, first, last int) []time.Time {
	dates := []time.Time{}
	seen := map[string]bool{}
	add := func(d time.Time) {
		k := FormatDate(d)
		if !seen[k] {
			seen[k] = true
			dates = append(dates, d)
		}
	}
	for _, r := range rows {
		if r.Recurring {
			for y := first; y <= last; y++ {
				d := time.Date(y, r.Date.Month(), r.Date.Day(), 0, 0, 0, 0, time.UTC)
				if d.Month() == r.Date.Month() {
					add(d)
				}
			}
		} else if r.Date.Year() >= first && r.Date.Year() <= last {
			add(r.Date)
		}
	}
	sort.Slice(dates, func(i, j int) bool { return dates[i].Before(dates[j]) })
	return dates
}
func Weekdays(names []string) ([]time.Weekday, error) {
	days := map[string]time.Weekday{"mon": time.Monday, "monday": time.Monday, "tue": time.Tuesday, "tues": time.Tuesday, "tuesday": time.Tuesday, "wed": time.Wednesday, "wednesday": time.Wednesday, "thu": time.Thursday, "thur": time.Thursday, "thurs": time.Thursday, "thursday": time.Thursday, "fri": time.Friday, "friday": time.Friday, "sat": time.Saturday, "saturday": time.Saturday, "sun": time.Sunday, "sunday": time.Sunday}
	out := make([]time.Weekday, 0, len(names))
	for _, n := range names {
		d, ok := days[strings.ToLower(n)]
		if !ok {
			return nil, MessageError(fmt.Sprintf("`%s` is not a weekday like mon or sunday", n))
		}
		out = append(out, d)
	}
	return out, nil
}
func AddMonths(date time.Time, months int) time.Time {
	y, m, d := date.Date()
	target := time.Date(y, m+time.Month(months), 1, 0, 0, 0, 0, date.Location())
	last := time.Date(target.Year(), target.Month()+1, 0, 0, 0, 0, 0, date.Location()).Day()
	if d > last {
		d = last
	}
	return time.Date(target.Year(), target.Month(), d, date.Hour(), date.Minute(), date.Second(), date.Nanosecond(), date.Location())
}
func AgeOn(born, on time.Time) uint32 {
	years := on.Year() - born.Year()
	if on.Month() < born.Month() || on.Month() == born.Month() && on.Day() < born.Day() {
		years--
	}
	if years < 0 {
		return 0
	}
	return uint32(years)
}
func MonthsBetween(start, on time.Time) uint32 {
	if on.Before(start) {
		return 0
	}
	months := (on.Year()-start.Year())*12 + int(on.Month()) - int(start.Month())
	if on.Day() < start.Day() {
		months--
	}
	if months < 0 {
		return 0
	}
	return uint32(months)
}
func Numbered(prefix string, number int64, width int) string {
	return fmt.Sprintf("%s%0*d", prefix, width, number)
}
