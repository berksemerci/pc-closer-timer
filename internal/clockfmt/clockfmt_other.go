//go:build !windows && !darwin

package clockfmt

// platform12Hour has no system setting to read; the locale decides.
func platform12Hour() (bool, bool) { return false, false }
