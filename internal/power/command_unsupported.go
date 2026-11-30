//go:build !windows && !linux && !darwin

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

func commandFor(action timer.Action) (nativeCommand, error) {
	return nativeCommand{}, fmt.Errorf("power action %q is unsupported on this platform", action)
}
