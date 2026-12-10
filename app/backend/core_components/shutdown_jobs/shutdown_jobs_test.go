// shutdown_jobs_test.go
// Verifies the shutdown work tracker's admission rules, its wait and its report of unfinished work.
// Connects request work and background passes with the two stages of a stop.
// Keeps promised work admitted while requests drain and refuses new passes at once.
package shutdown_jobs

import (
	"context"
	"testing"
	"time"
)

func TestStopRefusesPassesButAdmitsRequestWorkUntilClose(t *testing.T) {
	tracker := New()
	tracker.StopProducers()
	select {
	case <-tracker.Stopping():
	default:
		t.Fatal("Stopping was not closed")
	}
	if _, ok := tracker.BeginPass("retention"); ok {
		t.Fatal("a background pass started after the stop began")
	}
	// A request admitted before the stop may still promise a mail.
	done, ok := tracker.Begin("password-reset mail")
	if !ok {
		t.Fatal("request work was refused while requests were still draining")
	}
	finished := make(chan map[string]int, 1)
	go func() { finished <- tracker.CloseAndWait(context.Background()) }()
	time.Sleep(50 * time.Millisecond)
	if _, ok := tracker.Begin("late"); ok {
		t.Fatal("request work started after Close")
	}
	select {
	case <-finished:
		t.Fatal("CloseAndWait returned while work was running")
	default:
	}
	done()
	done() // ending twice counts once
	select {
	case unfinished := <-finished:
		if unfinished != nil {
			t.Fatalf("unfinished = %v", unfinished)
		}
	case <-time.After(time.Second):
		t.Fatal("CloseAndWait did not return after the work ended")
	}
}

func TestCloseAndWaitNamesWorkStillRunningAtTheDeadline(t *testing.T) {
	tracker := New()
	if !tracker.Go("password-reset mail", func() { time.Sleep(time.Second) }) {
		t.Fatal("Go refused work")
	}
	if _, ok := tracker.BeginPass("embedding refresh"); !ok {
		t.Fatal("pass refused before the stop")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	unfinished := tracker.CloseAndWait(ctx)
	if got := Describe(unfinished); got != "embedding refresh ×1, password-reset mail ×1" {
		t.Fatalf("unfinished = %q", got)
	}
	if tracker.Go("after close", func() { t.Error("ran after close") }) {
		t.Fatal("Go accepted work after close")
	}
}

func TestCloseAndWaitWithNothingRunningReturnsAtOnce(t *testing.T) {
	tracker := New()
	if unfinished := tracker.CloseAndWait(context.Background()); unfinished != nil {
		t.Fatalf("unfinished = %v", unfinished)
	}
}
