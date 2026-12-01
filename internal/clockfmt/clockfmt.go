// Package clockfmt reads whether the user's system shows a 12-hour clock.
package clockfmt

import (
	"os"
	"strings"
)

// System12Hour reports whether the operating system is set to a 12-hour
// clock. It falls back to the user's locale and finally to 24 hours.
func System12Hour() bool {
	if twelve, ok := platform12Hour(); ok {
		return twelve
	}
	return localeUses12Hour(environmentLocale())
}

func environmentLocale() string {
	for _, name := range []string{"LC_ALL", "LC_TIME", "LANG"} {
		if value := os.Getenv(name); value != "" {
			return value
		}
	}
	return ""
}

// Regions where the 12-hour clock is the everyday default.
var twelveHourRegions = map[string]bool{
	"US": true, "CA": true, "AU": true, "NZ": true, "IN": true, "PH": true,
	"PK": true, "BD": true, "EG": true, "SA": true, "MY": true, "CO": true,
}

// localeUses12Hour reads a locale such as "en_US.UTF-8" or "en-US".
func localeUses12Hour(locale string) bool {
	locale = strings.SplitN(locale, ".", 2)[0]
	locale = strings.SplitN(locale, "@", 2)[0]
	parts := strings.FieldsFunc(locale, func(r rune) bool { return r == '_' || r == '-' })
	if len(parts) < 2 {
		return false
	}
	return twelveHourRegions[strings.ToUpper(parts[len(parts)-1])]
}
