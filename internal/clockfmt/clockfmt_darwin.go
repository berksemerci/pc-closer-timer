//go:build darwin

package clockfmt

import (
	"os/exec"
	"strings"
)

// platform12Hour reads the macOS clock preference, then the system locale.
func platform12Hour() (bool, bool) {
	if read("AppleICUForce24HourTime") == "1" {
		return false, true
	}
	if read("AppleICUForce12HourTime") == "1" {
		return true, true
	}
	if locale := read("AppleLocale"); locale != "" {
		return localeUses12Hour(locale), true
	}
	return false, false
}

func read(key string) string {
	out, err := exec.Command("defaults", "read", "-g", key).Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}
