//go:build windows

package clockfmt

import (
	"strings"

	"golang.org/x/sys/windows/registry"
)

// platform12Hour reads the short time format from the user's regional
// settings, for example "HH:mm" (24 hours) or "h:mm tt" (12 hours).
func platform12Hour() (bool, bool) {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Control Panel\International`, registry.QUERY_VALUE)
	if err != nil {
		return false, false
	}
	defer key.Close()
	if format, _, err := key.GetStringValue("sShortTime"); err == nil && format != "" {
		return isTwelveHourPattern(format), true
	}
	if iTime, _, err := key.GetStringValue("iTime"); err == nil {
		return iTime == "0", true
	}
	return false, false
}

// isTwelveHourPattern reports whether a Windows time pattern uses "h" hours
// (12-hour) rather than "H" (24-hour). Quoted literals are ignored.
func isTwelveHourPattern(pattern string) bool {
	quoted := false
	for _, r := range pattern {
		switch {
		case r == '\'':
			quoted = !quoted
		case quoted:
		case r == 'H':
			return false
		case r == 'h':
			return true
		}
	}
	return strings.Contains(pattern, "tt")
}
