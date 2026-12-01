package scheduler

import (
	"testing"
	"time"
)

func TestChronoRunsOneShotTask(t *testing.T) {
	scheduler := NewChrono()
	t.Cleanup(scheduler.Shutdown)

	fired := make(chan struct{}, 1)
	_, err := scheduler.Schedule(time.Now().Add(10*time.Millisecond), func() {
		fired <- struct{}{}
	})
	if err != nil {
		t.Fatal(err)
	}

	// Chrono works in whole seconds, so the task can fire up to a second
	// late; allow extra time for slow CI machines and the race detector.
	select {
	case <-fired:
	case <-time.After(3 * time.Second):
		t.Fatal("scheduled task did not fire")
	}
}

func TestChronoCancellationPreventsPendingTask(t *testing.T) {
	scheduler := NewChrono()
	t.Cleanup(scheduler.Shutdown)

	fired := make(chan struct{}, 1)
	cancellation, err := scheduler.Schedule(time.Now().Add(100*time.Millisecond), func() {
		fired <- struct{}{}
	})
	if err != nil {
		t.Fatal(err)
	}
	cancellation.Cancel()

	select {
	case <-fired:
		t.Fatal("cancelled task fired")
	case <-time.After(200 * time.Millisecond):
	}
}

func TestChronoShutdownIsIdempotent(t *testing.T) {
	scheduler := NewChrono()
	scheduler.Shutdown()
	scheduler.Shutdown()

	if _, err := scheduler.Schedule(time.Now(), func() {}); err == nil {
		t.Fatal("schedule after shutdown unexpectedly succeeded")
	}
}
