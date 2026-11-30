package power

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/berksemerci/pc-closer-timer/internal/timer"
)

const enableEnvironmentVariable = "PC_CLOSER_ENABLE_POWER_ACTIONS"

var ErrDisabled = errors.New("native power actions are disabled")

type commandRunner interface {
	Run(context.Context, string, ...string) error
}

type execRunner struct{}

func (execRunner) Run(ctx context.Context, name string, args ...string) error {
	return exec.CommandContext(ctx, name, args...).Run()
}

// Service executes one of the platform-specific, statically allowlisted power
// commands. It never invokes a shell or accepts command names or arguments
// from callers.
type Service struct {
	enabled bool
	runner  commandRunner
}

// New returns a safe, disabled service. Call NewEnabled only from an explicit
// production opt-in path.
func New() *Service {
	return &Service{runner: execRunner{}}
}

// NewEnabled returns a service allowed to execute native power actions.
func NewEnabled() *Service {
	return &Service{enabled: true, runner: execRunner{}}
}

// NewFromEnvironment enables native actions only when the opt-in variable is
// exactly "1". It remains disabled for every other value.
func NewFromEnvironment() *Service {
	service := New()
	service.enabled = os.Getenv(enableEnvironmentVariable) == "1"
	return service
}

func (s *Service) Execute(ctx context.Context, action timer.Action) error {
	if err := action.Validate(); err != nil {
		return err
	}
	if !s.enabled {
		return ErrDisabled
	}
	if s.runner == nil {
		return errors.New("power command runner is not configured")
	}

	command, err := commandFor(action)
	if err != nil {
		return err
	}
	if err := s.runner.Run(ctx, command.name, command.args...); err != nil {
		return fmt.Errorf("execute %s power action: %w", action, err)
	}
	return nil
}

type nativeCommand struct {
	name string
	args []string
}
