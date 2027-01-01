package server

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// cronSpec is a parsed five-field cron expression:
// minute hour day-of-month month day-of-week.
type cronSpec struct {
	minute [60]bool
	hour   [24]bool
	dom    [32]bool // 1-31
	month  [13]bool // 1-12
	dow    [7]bool  // 0-6, Sunday=0
	// Star flags drive the Vixie dom/dow OR rule: when both fields are
	// restricted, a day matches if either field matches.
	domStar bool
	dowStar bool
}

func parseCronField(field string, min, max int) (values []int, star bool, err error) {
	star = strings.HasPrefix(field, "*")
	seen := make(map[int]bool)
	for _, part := range strings.Split(field, ",") {
		if part == "" {
			return nil, false, fmt.Errorf("empty list element in %q", field)
		}
		base, step := part, 1
		if idx := strings.Index(part, "/"); idx >= 0 {
			base = part[:idx]
			stepText := part[idx+1:]
			if base == "" || stepText == "" || strings.Contains(stepText, "/") {
				return nil, false, fmt.Errorf("invalid step in %q", part)
			}
			step, err = strconv.Atoi(stepText)
			if err != nil || step < 1 {
				return nil, false, fmt.Errorf("invalid step in %q", part)
			}
		}
		var lo, hi int
		switch {
		case base == "*":
			lo, hi = min, max
		case strings.Contains(base, "-"):
			bounds := strings.Split(base, "-")
			if len(bounds) != 2 {
				return nil, false, fmt.Errorf("invalid range %q", base)
			}
			lo, err = strconv.Atoi(bounds[0])
			if err != nil {
				return nil, false, fmt.Errorf("invalid range %q", base)
			}
			hi, err = strconv.Atoi(bounds[1])
			if err != nil {
				return nil, false, fmt.Errorf("invalid range %q", base)
			}
			if lo > hi {
				return nil, false, fmt.Errorf("reversed range %q", base)
			}
		default:
			value, convErr := strconv.Atoi(base)
			if convErr != nil {
				return nil, false, fmt.Errorf("invalid value %q", base)
			}
			lo, hi = value, value
			if step != 1 {
				// "5/15" means 5-max step 15 in Vixie cron.
				hi = max
			}
		}
		if lo < min || hi > max {
			return nil, false, fmt.Errorf("value out of range %d-%d in %q", min, max, part)
		}
		for v := lo; v <= hi; v += step {
			if !seen[v] {
				seen[v] = true
				values = append(values, v)
			}
		}
	}
	if len(values) == 0 {
		return nil, false, fmt.Errorf("field %q matches nothing", field)
	}
	return values, star, nil
}

func parseCron(expr string) (cronSpec, error) {
	var spec cronSpec
	fields := strings.Fields(expr)
	if len(fields) != 5 {
		return spec, fmt.Errorf("cron expression must have 5 fields: minute hour day-of-month month day-of-week")
	}
	minutes, _, err := parseCronField(fields[0], 0, 59)
	if err != nil {
		return spec, fmt.Errorf("minute: %w", err)
	}
	for _, v := range minutes {
		spec.minute[v] = true
	}
	hours, _, err := parseCronField(fields[1], 0, 23)
	if err != nil {
		return spec, fmt.Errorf("hour: %w", err)
	}
	for _, v := range hours {
		spec.hour[v] = true
	}
	doms, domStar, err := parseCronField(fields[2], 1, 31)
	if err != nil {
		return spec, fmt.Errorf("day-of-month: %w", err)
	}
	for _, v := range doms {
		spec.dom[v] = true
	}
	spec.domStar = domStar
	months, _, err := parseCronField(fields[3], 1, 12)
	if err != nil {
		return spec, fmt.Errorf("month: %w", err)
	}
	for _, v := range months {
		spec.month[v] = true
	}
	dows, dowStar, err := parseCronField(fields[4], 0, 7)
	if err != nil {
		return spec, fmt.Errorf("day-of-week: %w", err)
	}
	for _, v := range dows {
		spec.dow[v%7] = true
	}
	spec.dowStar = dowStar
	return spec, nil
}

func (c cronSpec) dayMatches(t time.Time) bool {
	domOK := c.dom[t.Day()]
	dowOK := c.dow[int(t.Weekday())]
	if !c.domStar && !c.dowStar {
		return domOK || dowOK
	}
	return domOK && dowOK
}

func (c cronSpec) matches(t time.Time) bool {
	return c.minute[t.Minute()] && c.hour[t.Hour()] && c.month[int(t.Month())] && c.dayMatches(t)
}

// next returns the first matching minute strictly after from, or the zero
// time if none exists within five years (e.g. Feb 30).
func (c cronSpec) next(from time.Time) time.Time {
	t := from.Truncate(time.Minute).Add(time.Minute)
	limit := from.AddDate(5, 0, 1)
	for t.Before(limit) {
		switch {
		case !c.month[int(t.Month())]:
			t = time.Date(t.Year(), t.Month()+1, 1, 0, 0, 0, 0, t.Location())
		case !c.dayMatches(t):
			t = time.Date(t.Year(), t.Month(), t.Day()+1, 0, 0, 0, 0, t.Location())
		case !c.hour[t.Hour()]:
			t = t.Truncate(time.Hour).Add(time.Hour)
		case !c.minute[t.Minute()]:
			t = t.Add(time.Minute)
		default:
			return t
		}
	}
	return time.Time{}
}
