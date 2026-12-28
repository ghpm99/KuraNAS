package capturedate

import (
	"regexp"
	"strings"
	"time"
)

const (
	digitsOnlyDayLayout     = "20060102"
	digitsOnlyInstantLayout = "20060102150405"
	middayOffset            = 12 * time.Hour
	clockSkewTolerance      = 24 * time.Hour
)

var fileNameInstantPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|\D)(\d{8})[_\-T ](\d{6})(?:\d{3}|\d{6})?(?:\D|$)`),
	regexp.MustCompile(`(?:^|\D)(\d{8})(\d{6})(?:\D|$)`),
	regexp.MustCompile(`(?:^|\D)(\d{4}[-.]\d{2}[-.]\d{2})(?:[_\-T ]| at )(\d{2}[-.:]?\d{2}[-.:]?\d{2})(?:\D|$)`),
}

var fileNameDayPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?:^|\D)(\d{8})(?:\D|$)`),
	regexp.MustCompile(`(?:^|\D)(\d{4}[-.]\d{2}[-.]\d{2})(?:\D|$)`),
}

var dateSeparatorRemover = strings.NewReplacer("-", "", ".", "", ":", "")

// ParseFileName reads the date cameras, messengers and screenshot tools write
// in a file name, as UTC. A name with only the day resolves to midday. It
// returns false when the name has no possible date or the date is after now.
func ParseFileName(fileName string, now time.Time) (time.Time, bool) {
	latestAllowed := now.Add(clockSkewTolerance)
	if instant, isValid := firstDateInName(fileName, fileNameInstantPatterns, digitsOnlyInstantLayout, latestAllowed); isValid {
		return instant, true
	}
	day, isValid := firstDateInName(fileName, fileNameDayPatterns, digitsOnlyDayLayout, latestAllowed)
	if !isValid {
		return time.Time{}, false
	}
	return day.Add(middayOffset), true
}

func firstDateInName(fileName string, patterns []*regexp.Regexp, layout string, latestAllowed time.Time) (time.Time, bool) {
	for _, pattern := range patterns {
		for _, digits := range candidateDigits(fileName, pattern) {
			parsedDate, err := time.ParseInLocation(layout, digits, time.UTC)
			if err == nil && parsedDate.Year() >= earliestYear && !parsedDate.After(latestAllowed) {
				return parsedDate, true
			}
		}
	}
	return time.Time{}, false
}

func candidateDigits(fileName string, pattern *regexp.Regexp) []string {
	candidates := []string{}
	remainingName := fileName
	for {
		groupBounds := pattern.FindStringSubmatchIndex(remainingName)
		if groupBounds == nil {
			return candidates
		}
		digits := ""
		for groupStart := 2; groupStart < len(groupBounds); groupStart += 2 {
			digits += remainingName[groupBounds[groupStart]:groupBounds[groupStart+1]]
		}
		candidates = append(candidates, dateSeparatorRemover.Replace(digits))
		remainingName = remainingName[groupBounds[3]:]
	}
}
