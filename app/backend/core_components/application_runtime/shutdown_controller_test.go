// shutdown_controller_test.go
// Verifies the order and limits of an application stop without a database.
// Connects a real HTTP server and the real work tracker with recorded audit and pool steps.
// Proves admitted work and promised mail finish first, an overrun is cancelled, named and still
// closed, and Run ends with the right exit code without waiting twice for a stuck pool close.
package application_runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"easelect/backend/core_components/shutdown_jobs"
)

// stopRecorder keeps the order in which a stop's steps happened.
type stopRecorder struct {
	mu    sync.Mutex
	steps []string
	logs  []string
}

func (r *stopRecorder) add(step string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.steps = append(r.steps, step)
}

func (r *stopRecorder) order() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return strings.Join(r.steps, " > ")
}

func (r *stopRecorder) logf(format string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(r.logs, fmt.Sprintf(format, args...))
}

// stopTestServer is a loopback server wired like Run's: its requests derive
// from a base context the stop cancels, and it counts the requests running.
type stopTestServer struct {
	server *http.Server
	url    string
	active atomic.Int64
	cancel context.CancelFunc
}

// newStopTestServer serves handler until the test ends.
func newStopTestServer(t *testing.T, handler http.HandlerFunc) *stopTestServer {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	base, cancel := context.WithCancel(context.Background())
	served := &stopTestServer{url: "http://" + listener.Addr().String(), cancel: cancel}
	served.server = &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			served.active.Add(1)
			defer served.active.Add(-1)
			handler(w, r)
		}),
		BaseContext: func(net.Listener) context.Context { return base },
	}
	go func() { _ = served.server.Serve(listener) }()
	t.Cleanup(func() { cancel(); _ = served.server.Close() })
	return served
}

func recordedStopSteps(served *stopTestServer, tracker *shutdown_jobs.Tracker, recorder *stopRecorder) shutdownSteps {
	return shutdownSteps{
		drain:          func() { recorder.add("drain") },
		stopProducers:  func() { tracker.StopProducers(); recorder.add("stop loops") },
		shutdownServer: served.server.Shutdown,
		cancelRequests: func() { recorder.add("cancel"); served.cancel() },
		closeServer:    served.server.Close,
		activeRequests: func() int { return int(served.active.Load()) },
		waitWork:       tracker.CloseAndWait,
		flushAudit:     func(context.Context) error { recorder.add("audit"); return nil },
		auditLost:      func() int64 { return 0 },
		closePools:     func() { recorder.add("pools") },
		logf:           recorder.logf,
	}
}

func TestShutdownWaitsForSaveAuditAndDelivery(t *testing.T) {
	tracker := shutdown_jobs.New()
	recorder := &stopRecorder{}
	admitted, releaseSave, releaseMail := make(chan struct{}), make(chan struct{}), make(chan struct{})
	served := newStopTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		close(admitted)
		<-releaseSave
		recorder.add("save")
		// Like the password-reset reply: answer first, then deliver.
		w.WriteHeader(http.StatusCreated)
		tracker.Go("password-reset mail", func() {
			<-releaseMail
			recorder.add("mail")
		})
	})
	answered := make(chan int, 1)
	go func() {
		response, err := http.Post(served.url, "application/json", strings.NewReader("{}"))
		if err != nil {
			answered <- 0
			return
		}
		response.Body.Close()
		answered <- response.StatusCode
	}()
	<-admitted
	// A background pass that is running when the stop begins is waited for.
	endPass, ok := tracker.BeginPass("data retention")
	if !ok {
		t.Fatal("pass refused before the stop")
	}

	stopped := make(chan error, 1)
	go func() {
		stopped <- stopApplication(recordedStopSteps(served, tracker, recorder), defaultShutdownBudget)
	}()
	waitFor := func(what string) {
		t.Helper()
		select {
		case err := <-stopped:
			t.Fatalf("the stop ended (%v) %s; steps: %s", err, what, recorder.order())
		case <-time.After(200 * time.Millisecond):
		}
	}
	waitFor("while the admitted save was running")
	if _, ok := tracker.BeginPass("embedding refresh"); ok {
		t.Fatal("a background loop started a pass during the stop")
	}
	close(releaseSave)
	if status := <-answered; status != http.StatusCreated {
		t.Fatalf("the admitted save answered %d", status)
	}
	waitFor("while the promised mail was being sent")
	close(releaseMail)
	waitFor("while a background pass was running")
	endPass()
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatalf("stop failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatalf("the stop did not end; steps: %s", recorder.order())
	}
	if got, want := recorder.order(), "drain > stop loops > save > mail > audit > pools"; got != want {
		t.Fatalf("steps = %s; want %s", got, want)
	}
	logs := strings.Join(recorder.logs, "\n")
	for _, line := range []string{"[SHUTDOWN] draining", "[SHUTDOWN] requests finished", "[SHUTDOWN] background work finished", "[SHUTDOWN] audit flushed", "[SHUTDOWN] database pools closed", "[SHUTDOWN] completed"} {
		if !strings.Contains(logs, line) {
			t.Fatalf("log lacks %q:\n%s", line, logs)
		}
	}
}

// unreadSaveBody is a request body whose JSON value ends long before the body:
// a handler that decodes one value leaves the rest unread, and then closing
// the connection alone does not cancel its request.
func unreadSaveBody() string {
	return `{"name":"slow save"}` + strings.Repeat(" ", 1<<20)
}

func TestShutdownOverrunIsCancelledNamedAndStillWritesAuditAndClosesPools(t *testing.T) {
	tracker := shutdown_jobs.New()
	recorder := &stopRecorder{}
	admitted, hold := make(chan struct{}), make(chan struct{})
	defer close(hold)
	served := newStopTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		var save map[string]string
		if err := json.NewDecoder(r.Body).Decode(&save); err != nil {
			t.Errorf("decode: %v", err)
		}
		close(admitted)
		select {
		case <-hold:
			// Like a save whose lock frees after the deadline: it would commit.
			recorder.add("committed")
		case <-r.Context().Done():
		}
	})
	answered := make(chan error, 1)
	go func() {
		response, err := http.Post(served.url, "application/json", strings.NewReader(unreadSaveBody()))
		if err == nil {
			response.Body.Close()
		}
		answered <- err
	}()
	<-admitted
	if _, ok := tracker.BeginPass("embedding refresh"); !ok {
		t.Fatal("pass refused before the stop")
	}
	budget := shutdownBudget{work: 200 * time.Millisecond, settle: time.Second, audit: time.Second, pools: time.Second}
	started := time.Now()
	err := stopApplication(recordedStopSteps(served, tracker, recorder), budget)
	if err == nil {
		t.Fatal("an overrun stop reported success")
	}
	for _, part := range []string{"1 request(s) still running after 200ms were cancelled", "embedding refresh ×1"} {
		if !strings.Contains(err.Error(), part) {
			t.Fatalf("the failure %q does not name %q", err, part)
		}
	}
	if elapsed := time.Since(started); elapsed > budget.total() {
		t.Fatalf("the stop took %s, beyond its %s budget", elapsed, budget.total())
	}
	// The cancelled save ended before the audit write, so its event is in it.
	if got, want := recorder.order(), "drain > stop loops > cancel > audit > pools"; got != want {
		t.Fatalf("steps = %s; want %s", got, want)
	}
	logs := strings.Join(recorder.logs, "\n")
	for _, line := range []string{"[SHUTDOWN] 1 request(s) still running after 200ms: cancelled", "[SHUTDOWN] cancelled requests ended", "[SHUTDOWN] FAILED"} {
		if !strings.Contains(logs, line) {
			t.Fatalf("log lacks %q:\n%s", line, logs)
		}
	}
	select {
	case err := <-answered:
		if err == nil {
			t.Fatal("the cut-off request got an answer")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the cut-off request's connection stayed open")
	}
}

func TestShutdownReportsCancelledRequestsThatDoNotEnd(t *testing.T) {
	tracker := shutdown_jobs.New()
	recorder := &stopRecorder{}
	admitted, hold := make(chan struct{}), make(chan struct{})
	defer close(hold)
	served := newStopTestServer(t, func(http.ResponseWriter, *http.Request) {
		close(admitted)
		<-hold // ignores its cancelled context
	})
	go func() {
		if response, err := http.Get(served.url); err == nil {
			response.Body.Close()
		}
	}()
	<-admitted
	budget := shutdownBudget{work: 100 * time.Millisecond, settle: 200 * time.Millisecond, audit: time.Second, pools: time.Second}
	err := stopApplication(recordedStopSteps(served, tracker, recorder), budget)
	if err == nil || !strings.Contains(err.Error(), "1 cancelled request(s) did not end within 200ms; their audit events may be missing") {
		t.Fatalf("err = %v", err)
	}
	if got, want := recorder.order(), "drain > stop loops > cancel > audit > pools"; got != want {
		t.Fatalf("steps = %s; want %s", got, want)
	}
}

func TestShutdownReportsPoolsThatDoNotClose(t *testing.T) {
	tracker := shutdown_jobs.New()
	recorder := &stopRecorder{}
	served := newStopTestServer(t, func(http.ResponseWriter, *http.Request) {})
	steps := recordedStopSteps(served, tracker, recorder)
	release := make(chan struct{})
	defer close(release)
	steps.closePools = func() { <-release }
	err := stopApplication(steps, shutdownBudget{work: time.Second, settle: time.Second, audit: time.Second, pools: 100 * time.Millisecond})
	if err == nil || !strings.Contains(err.Error(), "database pools did not close") {
		t.Fatalf("err = %v", err)
	}
}

// TestDockerStopWindowCoversShutdownBudget keeps the deployment stop windows
// and the stop's own limits in step. Native launcher behavior is also exercised
// by the real >10-second request/update regression in test_lifecycle_updates.py.
func TestDockerStopWindowCoversShutdownBudget(t *testing.T) {
	compose, err := os.ReadFile(filepath.Join("..", "..", "..", "docker", "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	matches := regexp.MustCompile(`(?m)^    stop_grace_period: (\d+)s$`).FindAllStringSubmatch(string(compose), -1)
	if len(matches) != 1 {
		t.Fatalf("docker-compose.yml has %d app stop_grace_period lines; want 1", len(matches))
	}
	seconds, err := strconv.Atoi(matches[0][1])
	if err != nil {
		t.Fatal(err)
	}
	windows := map[string]int{"docker-compose.yml stop_grace_period": seconds}
	// The older instance tools stop their containers with docker stop directly.
	scripts, err := filepath.Glob(filepath.Join("..", "..", "..", "server_tools", "ctl", "lib", "*.sh"))
	if err != nil {
		t.Fatal(err)
	}
	stopCall := regexp.MustCompile(`docker stop --time (\d+)`)
	for _, script := range scripts {
		text, err := os.ReadFile(script)
		if err != nil {
			t.Fatal(err)
		}
		for _, call := range stopCall.FindAllStringSubmatch(string(text), -1) {
			value, _ := strconv.Atoi(call[1])
			windows[filepath.Base(script)+" docker stop --time "+call[1]] = value
		}
	}
	if len(windows) < 2 {
		t.Fatal("found none of the instance tools' docker stop calls")
	}
	admin, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "run_filterest_admin.sh"))
	if err != nil {
		t.Fatal(err)
	}
	adminTicks := regexp.MustCompile(`for _ in \$\(seq 1 (\d+)\); do`).FindStringSubmatch(string(admin))
	if len(adminTicks) != 2 {
		t.Fatal("native admin stop window is missing")
	}
	ticks, _ := strconv.Atoi(adminTicks[1])
	windows["native admin stop"] = ticks / 10
	common, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "ctl", "lib", "common.sh"))
	if err != nil {
		t.Fatal(err)
	}
	backendWindow := regexp.MustCompile(`\[\[ "\$role" != backend \]\] \|\| stop_grace_seconds=(\d+)`).FindStringSubmatch(string(common))
	if len(backendWindow) != 2 {
		t.Fatal("native development backend stop window is missing")
	}
	seconds, _ = strconv.Atoi(backendWindow[1])
	windows["native development backend stop"] = seconds
	for source, seconds := range windows {
		window := time.Duration(seconds) * time.Second
		if margin := window - defaultShutdownBudget.total(); margin < 3*time.Second {
			t.Errorf("%s: a %s stop window leaves %s after the %s shutdown budget; want at least 3s", source, window, margin, defaultShutdownBudget.total())
		}
	}
}

// TestProcessShutdownStepsUseTheProcessWideParts pins Run's wiring: the
// PostgreSQL test cannot tell a skipped audit flush from the queue's own
// 500 ms writer, so the flush, the tracker and the drain are named here.
func TestProcessShutdownStepsUseTheProcessWideParts(t *testing.T) {
	poolsClosed, requestsCancelled := false, false
	steps := processShutdownSteps(&http.Server{}, func() { requestsCancelled = true }, func() { poolsClosed = true })
	name := func(fn any) string { return runtime.FuncForPC(reflect.ValueOf(fn).Pointer()).Name() }
	for _, check := range []struct{ got, want string }{
		{name(steps.drain), "easelect/backend/core_components/router.BeginShutdownDrain"},
		{name(steps.activeRequests), "easelect/backend/core_components/router.ActiveRequests"},
		{name(steps.flushAudit), "easelect/backend/pipeline/audit.Flush"},
		{name(steps.auditLost), "easelect/backend/pipeline/audit.LostEvents"},
		{name(steps.stopProducers), "easelect/backend/core_components/shutdown_jobs.(*Tracker).StopProducers-fm"},
		{name(steps.waitWork), "easelect/backend/core_components/shutdown_jobs.(*Tracker).CloseAndWait-fm"},
		{name(steps.shutdownServer), "net/http.(*Server).Shutdown-fm"},
		{name(steps.closeServer), "net/http.(*Server).Close-fm"},
	} {
		if check.got != check.want {
			t.Errorf("step is %s; want %s", check.got, check.want)
		}
	}
	steps.closePools()
	steps.cancelRequests()
	if !poolsClosed || !requestsCancelled {
		t.Fatalf("pools closed %v, requests cancelled %v: the stop does not use what Run gave it", poolsClosed, requestsCancelled)
	}
}

func TestShutdownReportsAuditEventsLostDuringTheStop(t *testing.T) {
	tracker := shutdown_jobs.New()
	recorder := &stopRecorder{}
	served := newStopTestServer(t, func(http.ResponseWriter, *http.Request) {})
	steps := recordedStopSteps(served, tracker, recorder)
	// Events lost earlier in the process's life are not this stop's failure;
	// the two lost while it ran are.
	lost := int64(5)
	steps.auditLost = func() int64 { return lost }
	steps.flushAudit = func(context.Context) error { lost += 2; return nil }
	err := stopApplication(steps, defaultShutdownBudget)
	if err == nil || !strings.Contains(err.Error(), "2 audit event(s) could not be written") {
		t.Fatalf("err = %v", err)
	}
	if got := recorder.order(); got != "drain > stop loops > pools" {
		t.Fatalf("steps = %s; the pools must close after a failed audit write too", got)
	}
}

// runEndingRecorder records what Run's ending did.
type runEndingRecorder struct {
	poolsClosed atomic.Bool
	exitCode    atomic.Int64
}

func newRunEnding(recorder *runEndingRecorder, poolClose func()) *runEnding {
	recorder.exitCode.Store(-1)
	return &runEnding{
		closePools: func() { recorder.poolsClosed.Store(true); poolClose() },
		exit:       func(code int) { recorder.exitCode.Store(int64(code)) },
	}
}

func TestRunEndingDoesNotWaitAgainForAPoolCloseTheStopGaveUpOn(t *testing.T) {
	recorder := &runEndingRecorder{}
	stuck := make(chan struct{})
	defer close(stuck)
	ending := newRunEnding(recorder, func() { <-stuck })
	ending.afterServe(http.ErrServerClosed, func() error { return errors.New("database pools did not close within 2s") })
	finished := make(chan struct{})
	go func() {
		ending.finish()
		close(finished)
	}()
	select {
	case <-finished:
	case <-time.After(2 * time.Second):
		t.Fatal("Run's ending waited again for the stuck pool close")
	}
	if recorder.poolsClosed.Load() || recorder.exitCode.Load() != 1 {
		t.Fatalf("pools closed again %v, exit code %d; want no second close and exit code 1", recorder.poolsClosed.Load(), recorder.exitCode.Load())
	}
}

func TestRunEndingStopsInOrderAndFailsWhenServingEndsUnexpectedly(t *testing.T) {
	recorder := &runEndingRecorder{}
	ending := newRunEnding(recorder, func() {})
	stopRan := false
	ending.afterServe(errors.New("listen tcp 0.0.0.0:8082: bind: address already in use"), func() error { stopRan = true; return nil })
	ending.finish()
	if !stopRan || recorder.exitCode.Load() != 1 {
		t.Fatalf("stop ran %v, exit code %d; want the ordered stop and exit code 1", stopRan, recorder.exitCode.Load())
	}
}

func TestRunEndingAfterACleanStopAndWithoutOne(t *testing.T) {
	recorder := &runEndingRecorder{}
	ending := newRunEnding(recorder, func() {})
	ending.afterServe(http.ErrServerClosed, func() error { return nil })
	ending.finish()
	if recorder.poolsClosed.Load() || recorder.exitCode.Load() != -1 {
		t.Fatalf("after a clean stop: pools closed again %v, exit code %d", recorder.poolsClosed.Load(), recorder.exitCode.Load())
	}
	// Run left early (a panic between opening the pools and serving).
	recorder = &runEndingRecorder{}
	newRunEnding(recorder, func() {}).finish()
	if !recorder.poolsClosed.Load() || recorder.exitCode.Load() != -1 {
		t.Fatalf("without a stop: pools closed %v, exit code %d; want closed and no exit", recorder.poolsClosed.Load(), recorder.exitCode.Load())
	}
}
