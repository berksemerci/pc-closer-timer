package timer

import (
	"context"
	"errors"
	"sync"
	"time"
)

const warningWindow = 10 * time.Second

type Clock interface {
	Now() time.Time
}

type Scheduler interface {
	Schedule(time.Time, func()) (Cancellation, error)
	Shutdown()
}

type Cancellation interface {
	Cancel()
}

type PowerService interface {
	Execute(context.Context, Action) error
}

type Engine struct {
	mu         sync.Mutex
	clock      Clock
	scheduler  Scheduler
	power      PowerService
	cancel     Cancellation
	generation uint64
	state      Snapshot
	closed     bool
}

func NewEngine(clock Clock, scheduler Scheduler, power PowerService) *Engine {
	return &Engine{
		clock:     clock,
		scheduler: scheduler,
		power:     power,
		state:     Snapshot{Phase: PhaseIdle},
	}
}

func (e *Engine) Start(ctx context.Context, request Request) (Snapshot, error) {
	now := e.clock.Now().Round(0)
	target, err := request.deadline(now)
	if err != nil {
		return Snapshot{}, err
	}

	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return Snapshot{}, errors.New("timer engine is closed")
	}
	e.generation++
	generation := e.generation
	previous := e.cancel
	e.cancel = nil
	e.state = Snapshot{
		Action:    request.Action,
		Mode:      request.Mode,
		Phase:     phaseFor(target.Sub(now)),
		StartedAt: now,
		Target:    target,
		Initial:   target.Sub(now),
		Remaining: target.Sub(now),
	}
	e.mu.Unlock()

	if previous != nil {
		previous.Cancel()
	}

	cancellation, err := e.scheduler.Schedule(target, func() {
		e.fire(ctx, generation)
	})
	if err != nil {
		e.mu.Lock()
		if e.generation == generation && e.state.Active() {
			e.state = Snapshot{Phase: PhaseIdle, Error: err.Error()}
		}
		snapshot := e.state
		e.mu.Unlock()
		return snapshot, err
	}

	e.mu.Lock()
	if e.generation != generation || !e.state.Active() {
		e.mu.Unlock()
		cancellation.Cancel()
		return e.Snapshot(), nil
	}
	e.cancel = cancellation
	snapshot := e.snapshotLocked(e.clock.Now())
	e.mu.Unlock()
	return snapshot, nil
}

func (e *Engine) Cancel() Snapshot {
	e.mu.Lock()
	e.generation++
	cancellation := e.cancel
	e.cancel = nil
	e.state = Snapshot{Phase: PhaseIdle}
	snapshot := e.state
	e.mu.Unlock()
	if cancellation != nil {
		cancellation.Cancel()
	}
	return snapshot
}

func (e *Engine) Snapshot() Snapshot {
	e.mu.Lock()
	snapshot := e.snapshotLocked(e.clock.Now())
	e.mu.Unlock()
	return snapshot
}

// Reconcile checks the wall deadline after a clock adjustment or resume,
// even if the scheduler is still waiting on its original delay.
func (e *Engine) Reconcile(ctx context.Context) {
	e.mu.Lock()
	generation := e.generation
	e.mu.Unlock()
	e.fire(ctx, generation)
}

func (e *Engine) Close() {
	e.mu.Lock()
	if e.closed {
		e.mu.Unlock()
		return
	}
	e.closed = true
	e.generation++
	cancellation := e.cancel
	e.cancel = nil
	e.state = Snapshot{Phase: PhaseIdle}
	e.mu.Unlock()
	if cancellation != nil {
		cancellation.Cancel()
	}
	e.scheduler.Shutdown()
}

func (e *Engine) snapshotLocked(now time.Time) Snapshot {
	if !e.state.Active() {
		return e.state
	}
	remaining := e.state.Target.Sub(now.Round(0))
	if remaining < 0 {
		remaining = 0
	}
	e.state.Remaining = remaining
	e.state.Phase = phaseFor(remaining)
	return e.state
}

func (e *Engine) fire(ctx context.Context, generation uint64) {
	e.mu.Lock()
	if e.closed || e.generation != generation || !e.state.Active() || e.clock.Now().Before(e.state.Target) {
		e.mu.Unlock()
		return
	}
	action := e.state.Action
	cancellation := e.cancel
	e.cancel = nil
	e.state.Remaining = 0
	e.state.Phase = PhaseComplete
	e.mu.Unlock()
	if cancellation != nil {
		cancellation.Cancel()
	}

	err := e.power.Execute(ctx, action)
	if err == nil {
		return
	}

	e.mu.Lock()
	if e.generation == generation && e.state.Phase == PhaseComplete {
		e.state = Snapshot{Phase: PhaseIdle, Error: err.Error()}
	}
	e.mu.Unlock()
}

func phaseFor(remaining time.Duration) Phase {
	if remaining <= warningWindow {
		return PhaseWarning
	}
	return PhaseRunning
}

type SystemClock struct{}

func (SystemClock) Now() time.Time { return time.Now() }
