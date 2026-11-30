package logging

import "testing"

func TestNewUsesStableDefaultName(t *testing.T) {
	if got := New("").Name(); got != "pc-closer" {
		t.Fatalf("default logger name = %q", got)
	}
}

func TestNewPreservesExplicitName(t *testing.T) {
	if got := New("pc-closer.timer").Name(); got != "pc-closer.timer" {
		t.Fatalf("logger name = %q", got)
	}
}
