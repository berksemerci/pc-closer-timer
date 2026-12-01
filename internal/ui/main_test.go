package ui

import (
	"os"
	"testing"
)

// Tests check end states; animations would make them timing-dependent.
func TestMain(m *testing.M) {
	animationsEnabled = func() bool { return false }
	os.Exit(m.Run())
}
