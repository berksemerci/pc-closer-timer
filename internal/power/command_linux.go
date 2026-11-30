//go:build linux

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

func commandFor(action timer.Action) (nativeCommand, error) {
	switch action {
	case timer.ActionShutdown:
		return nativeCommand{name: "systemctl", args: []string{"poweroff"}}, nil
	case timer.ActionRestart:
		return nativeCommand{name: "systemctl", args: []string{"reboot"}}, nil
	case timer.ActionSleep:
		return nativeCommand{name: "systemctl", args: []string{"suspend"}}, nil
	default:
		return nativeCommand{}, fmt.Errorf("unsupported power action %q", action)
	}
}
