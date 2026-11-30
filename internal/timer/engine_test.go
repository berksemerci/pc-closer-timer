package timer

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct{ now time.Time }

func (c *fakeClock) Now() time.Time { return c.now }

type fakeCancellation struct{ cancelled bool }

func (c *fakeCancellation) Cancel() { c.cancelled = true }

type scheduledCall struct {
	at     time.Time
	fn     func()
	cancel *fakeCancellation
}

type fakeScheduler struct {
	calls    []*scheduledCall
	shutdown bool
	err      error
}

func (s *fakeScheduler) Schedule(at time.Time, fn func()) (Cancellation, error) {
	if s.err != nil {
		return nil, s.err
	}
	call := &scheduledCall{at: at, fn: fn, cancel: &fakeCancellation{}}
	s.calls = append(s.calls, call)
	return call.cancel, nil
}

func (s *fakeScheduler) Shutdown() { s.shutdown = true }

type fakePower struct {
	mu      sync.Mutex
	actions []Action
	err     error
}

func (p *fakePower) Execute(_ context.Context, action Action) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.actions = append(p.actions, action)
	return p.err
}

func TestDurationLifecycleAndWarning(t *testing.T) {
	start := time.Date(2026, time.November, 30, 12, 0, 0, 0, time.Local)
	clock := &fakeClock{now: start}
	scheduler := &fakeScheduler{}
	power := &fakePower{}
	engine := NewEngine(clock, scheduler, power)

	snapshot, err := engine.Start(context.Background(), Request{
		Action: ActionShutdown, Mode: ModeDuration, Duration: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Phase != PhaseRunning || snapshot.Remaining != time.Minute {
		t.Fatalf("unexpected initial snapshot: %#v", snapshot)
	}

	clock.now = start.Add(51 * time.Second)
	snapshot = engine.Snapshot()
	if snapshot.Phase != PhaseWarning || snapshot.Remaining != 9*time.Second {
		t.Fatalf("unexpected warning snapshot: %#v", snapshot)
	}

	clock.now = start.Add(time.Minute)
	scheduler.calls[0].fn()
	if got := engine.Snapshot(); got.Phase != PhaseComplete || got.Remaining != 0 {
		t.Fatalf("unexpected completed snapshot: %#v", got)
	}
	if len(power.actions) != 1 || power.actions[0] != ActionShutdown {
		t.Fatalf("unexpected power actions: %#v", power.actions)
	}
}

func TestCancelRejectsStaleCallback(t *testing.T) {
	clock := &fakeClock{now: time.Now()}
	scheduler := &fakeScheduler{}
	power := &fakePower{}
	engine := NewEngine(clock, scheduler, power)

	_, err := engine.Start(context.Background(), Request{
		Action: ActionRestart, Mode: ModeDuration, Duration: time.Minute,
	})
	if err != nil {
		t.Fatal(err)
	}
	engine.Cancel()
	scheduler.calls[0].fn()

	if len(power.actions) != 0 {
		t.Fatalf("stale callback executed power action: %#v", power.actions)
	}
	if !scheduler.calls[0].cancel.cancelled {
		t.Fatal("scheduled call was not cancelled")
	}
}

func TestRestartRejectsPreviousCallbackAndFreezesAction(t *testing.T) {
	clock := &fakeClock{now: time.Now()}
	scheduler := &fakeScheduler{}
	power := &fakePower{}
	engine := NewEngine(clock, scheduler, power)

	_, _ = engine.Start(context.Background(), Request{Action: ActionShutdown, Mode: ModeDuration, Duration: time.Minute})
	_, _ = engine.Start(context.Background(), Request{Action: ActionSleep, Mode: ModeDuration, Duration: 2 * time.Minute})
	clock.now = clock.now.Add(2 * time.Minute)
	scheduler.calls[0].fn()
	scheduler.calls[1].fn()
	scheduler.calls[1].fn()

	if len(power.actions) != 1 || power.actions[0] != ActionSleep {
		t.Fatalf("expected exactly one immutable action, got %#v", power.actions)
	}
}

func TestReconcileWallClockChanges(t *testing.T) {
	ctx := context.Background()
	start := time.Now()
	clock := &fakeClock{now: start}
	scheduler := &fakeScheduler{}
	power := &fakePower{}
	engine := NewEngine(clock, scheduler, power)
	if _, err := engine.Start(ctx, Request{Action: ActionSleep, Mode: ModeDuration, Duration: time.Minute}); err != nil {
		t.Fatal(err)
	}
	clock.now = start.Add(-time.Minute)
	call := scheduler.calls[0]
	call.fn()
	engine.Reconcile(ctx)
	if got := engine.Snapshot(); got.Remaining != 2*time.Minute || len(power.actions) != 0 {
		t.Fatalf("timer fired early or misreported time: %+v, actions %v", got, power.actions)
	}
	clock.now = start.Add(5 * time.Minute)
	engine.Reconcile(ctx)
	call.fn()
	engine.Reconcile(ctx)
	if len(power.actions) != 1 || !call.cancel.cancelled || engine.Snapshot().Phase != PhaseComplete {
		t.Fatalf("expected one execution after clock advance, got %v", power.actions)
	}
}

func TestClockModeRollsPastTimeToTomorrow(t *testing.T) {
	now := time.Date(2026, time.November, 30, 23, 30, 0, 0, time.Local)
	clock := &fakeClock{now: now}
	scheduler := &fakeScheduler{}
	engine := NewEngine(clock, scheduler, &fakePower{})

	snapshot, err := engine.Start(context.Background(), Request{
		Action: ActionShutdown, Mode: ModeClock, Hour: 23, Minute: 30,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := now.AddDate(0, 0, 1)
	if !snapshot.Target.Equal(want) {
		t.Fatalf("target = %v, want %v", snapshot.Target, want)
	}
}

func TestScheduleFailureReturnsToIdleWithError(t *testing.T) {
	clock := &fakeClock{now: time.Now()}
	scheduler := &fakeScheduler{err: errors.New("scheduler unavailable")}
	engine := NewEngine(clock, scheduler, &fakePower{})

	snapshot, err := engine.Start(context.Background(), Request{
		Action: ActionShutdown, Mode: ModeDuration, Duration: time.Minute,
	})
	if err == nil || snapshot.Phase != PhaseIdle || snapshot.Error == "" {
		t.Fatalf("unexpected failure result: snapshot=%#v err=%v", snapshot, err)
	}
}

func TestCloseCancelsAndShutsDown(t *testing.T) {
	clock := &fakeClock{now: time.Now()}
	scheduler := &fakeScheduler{}
	engine := NewEngine(clock, scheduler, &fakePower{})
	_, _ = engine.Start(context.Background(), Request{Action: ActionShutdown, Mode: ModeDuration, Duration: time.Minute})

	engine.Close()
	engine.Close()

	if !scheduler.shutdown || !scheduler.calls[0].cancel.cancelled {
		t.Fatal("close did not cancel work and shut down scheduler")
	}
}
