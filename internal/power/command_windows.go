//go:build windows

package power

import (
	"fmt"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

func commandFor(action timer.Action) (nativeCommand, error) {
	switch action {
	case timer.ActionShutdown:
		return nativeCommand{name: "shutdown.exe", args: []string{"/s", "/t", "0"}}, nil
	case timer.ActionRestart:
		return nativeCommand{name: "shutdown.exe", args: []string{"/r", "/t", "0"}}, nil
	case timer.ActionSleep:
		return nativeCommand{name: "rundll32.exe", args: []string{"powrprof.dll,SetSuspendState", "0,1,0"}}, nil
	default:
		return nativeCommand{}, fmt.Errorf("unsupported power action %q", action)
	}
}
