package backend

import (
	"sync"
	"testing"
)

func TestStartupMaintenanceStartsUnfinishedAndWaitsForNormalReturn(t *testing.T) {
	var state startupMaintenanceTracker
	if state.complete() {
		t.Fatal("unscheduled work reported complete")
	}
	run := state.schedule()
	if state.complete() {
		t.Fatal("pending work reported complete")
	}
	run(func() {
		if state.complete() {
			t.Fatal("running work reported complete")
		}
	})
	if !state.complete() {
		t.Fatal("normally returned work did not finish")
	}
}

func TestStartupMaintenancePanicDoesNotFinish(t *testing.T) {
	var state startupMaintenanceTracker
	run := state.schedule()
	func() {
		defer func() {
			if recover() == nil {
				t.Error("test did not panic")
			}
		}()
		run(func() { panic("synthetic") })
	}()
	if state.complete() {
		t.Fatal("panicked work reported complete")
	}
}

func TestStartupMaintenanceOverlappingRunsAndDuplicateCallbackStayConservative(t *testing.T) {
	var state startupMaintenanceTracker
	first, second := state.schedule(), state.schedule()
	first(func() {})
	if state.complete() {
		t.Fatal("second run is still pending")
	}
	first(func() { t.Fatal("same scheduled callback ran twice") })
	second(func() {})
	if !state.complete() {
		t.Fatal("all work finished")
	}
}

func TestStartupMaintenanceConcurrentReadersAndCompletions(t *testing.T) {
	var state startupMaintenanceTracker
	const count = 40
	jobs := make([]func(func()), count)
	for i := range jobs {
		jobs[i] = state.schedule()
	}
	var writers, readers sync.WaitGroup
	stop := make(chan struct{})
	for range 4 {
		readers.Go(func() {
			for {
				select {
				case <-stop:
					return
				default:
					state.complete()
				}
			}
		})
	}
	for _, job := range jobs {
		writers.Go(func() { job(func() {}) })
	}
	writers.Wait()
	close(stop)
	readers.Wait()
	if !state.complete() {
		t.Fatal("all normal returns were not recorded")
	}
}
