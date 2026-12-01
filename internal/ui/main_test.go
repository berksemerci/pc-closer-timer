package ui

import (
	"os"
	"testing"
)

// Tests check end states; animations would make them timing-dependent, and
// the system clock format would make them depend on the machine's region.
func TestMain(m *testing.M) {
	animationsEnabled = func() bool { return false }
	systemUses12Hour = func() bool { return false }
	os.Exit(m.Run())
}
