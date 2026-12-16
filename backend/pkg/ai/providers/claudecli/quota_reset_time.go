package claudecli

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	unixResetPattern  = regexp.MustCompile(`\|(\d{9,})`)
	clockResetPattern = regexp.MustCompile(`(?i)resets?\s+(\d{1,2})(?::(\d{2}))?\s*(am|pm)?`)
)

func quotaResetTime(text string, now time.Time) time.Time {
	if resetAt, isFound := unixResetTime(text); isFound {
		return resetAt
	}
	if resetAt, isFound := clockResetTime(text, now); isFound {
		return resetAt
	}
	return now.Add(defaultQuotaWait)
}

func unixResetTime(text string) (time.Time, bool) {
	match := unixResetPattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, false
	}
	seconds, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	return time.Unix(seconds, 0), true
}

func clockResetTime(text string, now time.Time) (time.Time, bool) {
	match := clockResetPattern.FindStringSubmatch(text)
	if match == nil {
		return time.Time{}, false
	}
	minutesText, meridiem := match[2], strings.ToLower(match[3])
	if minutesText == "" && meridiem == "" {
		return time.Time{}, false
	}
	hour, _ := strconv.Atoi(match[1])
	minute, _ := strconv.Atoi(minutesText)
	hour, isValid := to24Hour(hour, meridiem)
	if !isValid || minute > 59 {
		return time.Time{}, false
	}
	candidate := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
	if !candidate.After(now) {
		candidate = candidate.AddDate(0, 0, 1)
	}
	return candidate, true
}

func to24Hour(hour int, meridiem string) (int, bool) {
	if meridiem == "" {
		return hour, hour <= 23
	}
	if hour < 1 || hour > 12 {
		return 0, false
	}
	hour %= 12
	if meridiem == "pm" {
		hour += 12
	}
	return hour, true
}
