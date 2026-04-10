package nextdate

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	if repeat == "" {
		return "", fmt.Errorf("cannot be empty")
	}

	date, err := time.Parse("20060102", dstart)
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
		if err != nil {
			return "", fmt.Errorf("incorrect number of days: %v", err)
		}
		if days < 1 || days > 400 {
			return "", fmt.Errorf("the number of days should be between 1 and 400")
		}
		return nextDays(date, days)
	case "w":
		return "", fmt.Errorf("the w rule is not supported yet")
	case "m":
		return "", fmt.Errorf("the m rule is not supported yet")
	default:
		return "", fmt.Errorf("unsupported rule format: %s", rule)
	}
}

func nextYear(now time.Time, date time.Time) (string, error) {
	nextDate := date.AddDate(1, 0, 0)

	for nextDate.Before(now) || nextDate.Equal(now) {
		nextDate = nextDate.AddDate(1, 0, 0)
	}

	return nextDate.Format("20060102"), nil
}

func nextDays(date time.Time, days int) (string, error) {
	nextDate := date.AddDate(0, 0, days)
	return nextDate.Format("20060102"), nil
}
