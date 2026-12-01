// Package packaging exposes release metadata shared by the app and the
// packaging scripts.
package packaging

import (
	_ "embed"
	"strings"
)

//go:embed VERSION
var version string

// Version returns the app version from packaging/VERSION, such as "1.0.0".
func Version() string { return strings.TrimSpace(version) }
