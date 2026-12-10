// shutdown_controller.go
// Stops the application in a fixed order when the process is told to stop (SIGTERM or SIGINT).
// Connects the drain gate, the HTTP server, promised background work, the audit queue and the pools.
// Exists so a save the application has admitted finishes and is recorded before connections close.
//
// Order: refuse new work, stop background loops, wait for admitted requests,
// wait for work they started, write the audit queue, close the database pools.
// Requests and their work share one deadline. Requests still running then are
// cancelled, their connections closed, and they get a short time to end, so
// none commits or queues an audit event after the audit write. The audit write
// and the pool close each have their own deadline. Together they stay below
// Docker's stop window (stop_grace_period in docker/docker-compose.yml), which
// a test keeps in step.
package application_runtime

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"easelect/backend/core_components/router"
	"easelect/backend/core_components/shutdown_jobs"
	"easelect/backend/pipeline/audit"
)

// shutdownBudget bounds each stage of a stop.
type shutdownBudget struct {
	work   time.Duration // admitted requests and the work they started
	settle time.Duration // requests cancelled at the work deadline ending
	audit  time.Duration // writing the audit queue
	pools  time.Duration // closing the database pools
}

// total is the longest a stop can take before the process exits.
func (b shutdownBudget) total() time.Duration { return b.work + b.settle + b.audit + b.pools }

// defaultShutdownBudget gives admitted work 30 seconds in all (28 to finish, 2
// to end once cancelled) and leaves five seconds of Docker's 40-second window unused.
var defaultShutdownBudget = shutdownBudget{work: 28 * time.Second, settle: 2 * time.Second, audit: 3 * time.Second, pools: 2 * time.Second}

// shutdownSteps are the process-wide actions of a stop. Run wires the real
// ones; the controller test records their order.
type shutdownSteps struct {
	drain          func()
	stopProducers  func()
	shutdownServer func(context.Context) error
	cancelRequests func()
	closeServer    func() error
	activeRequests func() int
	waitWork       func(context.Context) map[string]int
	flushAudit     func(context.Context) error
	auditLost      func() int64
	closePools     func()
	logf           func(format string, args ...any)
}

// processShutdownSteps wires a stop to this process's server, tracker, audit
// queue and pools. cancelRequests cancels the base context of every request
// the server admitted (http.Server.BaseContext).
func processShutdownSteps(server *http.Server, cancelRequests, closePools func()) shutdownSteps {
	return shutdownSteps{
		drain:          router.BeginShutdownDrain,
		stopProducers:  shutdown_jobs.Default.StopProducers,
		shutdownServer: server.Shutdown,
		cancelRequests: cancelRequests,
		closeServer:    server.Close,
		activeRequests: router.ActiveRequests,
		waitWork:       shutdown_jobs.Default.CloseAndWait,
		flushAudit:     audit.Flush,
		auditLost:      audit.LostEvents,
		closePools:     closePools,
		logf:           log.Printf,
	}
}

// stopApplication runs one stop. It returns an error naming what did not
// finish in time; the audit write and the pool close run even then.
func stopApplication(steps shutdownSteps, budget shutdownBudget) error {
	started := time.Now()
	var failures []string
	lostBefore := steps.auditLost()

	steps.logf("[SHUTDOWN] draining: new requests are refused and live updates end; admitted work finishes within %s", budget.total())
	steps.drain()
	steps.stopProducers()

	work, cancelWork := context.WithTimeout(context.Background(), budget.work)
	defer cancelWork()
	if err := steps.shutdownServer(work); err != nil {
		// Closing the connections first keeps a cancelled request's answer
		// from reaching its client as a success, and ends writes to clients
		// that stopped reading. Closing alone does not always cancel a request
		// (not while its body is unread), so the requests are cancelled too:
		// a save's transaction runs under its request and rolls back.
		running := steps.activeRequests()
		if closeErr := steps.closeServer(); closeErr != nil && !errors.Is(closeErr, http.ErrServerClosed) {
			steps.logf("[SHUTDOWN] closing the remaining connections: %v", closeErr)
		}
		steps.cancelRequests()
		steps.logf("[SHUTDOWN] %d request(s) still running after %s: cancelled", running, budget.work)
		failures = append(failures, fmt.Sprintf("%d request(s) still running after %s were cancelled (%v)", running, budget.work, err))
		// A request queues its audit event as it returns; waiting for the
		// cancelled ones keeps their events before the audit write.
		if left := waitForRequests(steps.activeRequests, budget.settle); left > 0 {
			failures = append(failures, fmt.Sprintf("%d cancelled request(s) did not end within %s; their audit events may be missing", left, budget.settle))
		} else {
			steps.logf("[SHUTDOWN] cancelled requests ended")
		}
	} else {
		steps.logf("[SHUTDOWN] requests finished")
	}
	if unfinished := steps.waitWork(work); len(unfinished) > 0 {
		failures = append(failures, "background work still running: "+shutdown_jobs.Describe(unfinished))
	} else {
		steps.logf("[SHUTDOWN] background work finished")
	}

	auditContext, cancelAudit := context.WithTimeout(context.Background(), budget.audit)
	// Flush is a barrier: it returns nil even after a failed batch, so the
	// lost-event count tells whether the events of this stop were written.
	if err := steps.flushAudit(auditContext); err != nil {
		failures = append(failures, fmt.Sprintf("audit queue not written within %s (%v)", budget.audit, err))
	} else if lost := steps.auditLost() - lostBefore; lost > 0 {
		failures = append(failures, fmt.Sprintf("%d audit event(s) could not be written", lost))
	} else {
		steps.logf("[SHUTDOWN] audit flushed")
	}
	cancelAudit()

	closed := make(chan struct{})
	go func() {
		steps.closePools()
		close(closed)
	}()
	select {
	case <-closed:
		steps.logf("[SHUTDOWN] database pools closed")
	case <-time.After(budget.pools):
		failures = append(failures, fmt.Sprintf("database pools did not close within %s", budget.pools))
	}

	elapsed := time.Since(started).Round(time.Millisecond)
	if len(failures) > 0 {
		err := errors.New(strings.Join(failures, "; "))
		steps.logf("[SHUTDOWN] FAILED after %s: %v", elapsed, err)
		return err
	}
	steps.logf("[SHUTDOWN] completed in %s", elapsed)
	return nil
}

// waitForRequests waits until no request is running or limit has passed, and
// returns how many are still running.
func waitForRequests(active func() int, limit time.Duration) int {
	deadline := time.Now().Add(limit)
	for {
		left := active()
		if left == 0 || !time.Now().Before(deadline) {
			return left
		}
		time.Sleep(10 * time.Millisecond)
	}
}
