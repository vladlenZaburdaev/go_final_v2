package nextdate

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("cannot be empty")
	}

	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", fmt.Errorf("incorrect date format: %v", err)
	}

	parts := strings.Split(repeat, " ")
	rule := parts[0]

	switch rule {
	case "y":
		return nextYear(now, date)
	case "d":
		if len(parts) < 2 {
			return "", fmt.Errorf("the number of days is not specified")
		}
		days, err := strconv.Atoi(parts[1])
		if err != nil || days > 400 || days <= 0 {
			return "", fmt.Errorf("incorrect number of days")
		}
		return nextDays(now, date, days)
	case "w":
		if len(parts) < 2 {
			return "", fmt.Errorf("week days not specified")
		}
		res := nextWeek(now, date, parts[1])
		if res == "" {
			return "", fmt.Errorf("invalid week days")
		}
		return res, nil
	case "m":
		if len(parts) < 2 {
			return "", fmt.Errorf("month days not specified")
		}
		months := ""
		if len(parts) > 2 {
			months = parts[2]
		}
		res := nextMonth(now, date, parts[1], months)
		if res == "" {
			return "", fmt.Errorf("invalid month days")
		}
		return res, nil
	default:
		return "", fmt.Errorf("unsupported rule")
	}
}

func nextYear(now time.Time, date time.Time) (string, error) {
	nextDate := date.AddDate(1, 0, 0)
	for !nextDate.After(now) {
		nextDate = nextDate.AddDate(1, 0, 0)
	}
	return nextDate.Format(dateFormat), nil
}

func nextDays(now time.Time, date time.Time, days int) (string, error) {
	nextDate := date.AddDate(0, 0, days)
	for !nextDate.After(now) {
		nextDate = nextDate.AddDate(0, 0, days)
	}
	return nextDate.Format(dateFormat), nil
}

func nextWeek(now time.Time, date time.Time, weekdaysStr string) string {
	daysParts := strings.Split(weekdaysStr, ",")
	var weekdays []int
	for _, p := range daysParts {
		d, err := strconv.Atoi(strings.TrimSpace(p))
		if err != nil || d < 1 || d > 7 {
			return ""
		}
		if d == 7 {
			d = 0
		}
		weekdays = append(weekdays, d)
	}

	nextDate := date
	for i := 0; i < 3650; i++ {
		nextDate = nextDate.AddDate(0, 0, 1)
		if contains(weekdays, int(nextDate.Weekday())) && nextDate.After(now) {
			return nextDate.Format(dateFormat)
		}
	}
	return ""
}

func nextMonth(now time.Time, date time.Time, daysStr string, monthsStr string) string {
	parseList := func(s string, min, max int) ([]int, bool) {
		var res []int
		if s == "" {
			return res, true
		}
		parts := strings.Split(s, ",")
		for _, p := range parts {
			val, err := strconv.Atoi(strings.TrimSpace(p))
			if err != nil || val < min || val > max || val == 0 {
				return nil, false
			}
			res = append(res, val)
		}
		return res, true
	}

	targetDays, okDays := parseList(daysStr, -2, 31)
	targetMonths, okMonths := parseList(monthsStr, 1, 12)

	if !okDays || !okMonths || len(targetDays) == 0 {
		return ""
	}

	nextDate := date
	for i := 0; i < 3650; i++ {
		nextDate = nextDate.AddDate(0, 0, 1)

		if len(targetMonths) > 0 && !contains(targetMonths, int(nextDate.Month())) {
			continue
		}

		dayMatch := false
		lastDay := time.Date(nextDate.Year(), nextDate.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()

		for _, d := range targetDays {
			if d > 0 && nextDate.Day() == d {
				dayMatch = true
			} else if d < 0 {
				if nextDate.Day() == lastDay+d+1 {
					dayMatch = true
				}
			}
		}

		if dayMatch && nextDate.After(now) {
			return nextDate.Format(dateFormat)
		}
	}
	return ""
}

func contains(s []int, e int) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}
