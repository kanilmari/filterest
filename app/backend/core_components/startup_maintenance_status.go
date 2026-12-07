// startup_maintenance_status.go
// Exposes completion of optional startup maintenance to private manager probes.
// Connects the startup goroutine with backup quiet-capture admission metadata.
// Tracks this startup work only; it is not a registry of all background jobs.
package backend

import (
	"sync"
	"sync/atomic"
)

type startupMaintenanceTracker struct {
	active  atomic.Int64
	started atomic.Bool
}

func (s *startupMaintenanceTracker) complete() bool {
	return s.started.Load() && s.active.Load() == 0
}

func (s *startupMaintenanceTracker) schedule() func(func()) {
	// Publish pending before launching a goroutine, including after an earlier run.
	s.active.Add(1)
	s.started.Store(true)
	var once sync.Once
	return func(work func()) {
		once.Do(func() {
			work()
			// Deliberately not deferred: panic/aborted work must remain unfinished.
			s.active.Add(-1)
		})
	}
}

var optionalStartupMaintenance startupMaintenanceTracker

// StartupMaintenanceComplete remains false before startup work was scheduled.
func StartupMaintenanceComplete() bool { return optionalStartupMaintenance.complete() }

// StartStartupMaintenance records pending synchronously, then runs the work.
func StartStartupMaintenance(work func()) {
	run := optionalStartupMaintenance.schedule()
	go run(work)
}
