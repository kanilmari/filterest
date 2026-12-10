// shutdown_jobs.go
// Records work a request or a background loop started that the process must finish before it stops.
// Bridges handlers and loops with the application's shutdown order without an import cycle.
// Exists so a stop waits for promised work, such as a password-reset mail, instead of cutting it off.
package shutdown_jobs

import (
	"context"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// Tracker counts running work by name. Request work is accepted until
// CloseAndWait; background passes are refused as soon as StopProducers runs.
type Tracker struct {
	mu        sync.Mutex
	running   map[string]int
	total     int
	producing bool
	accepting bool
	stopping  chan struct{}
	drained   chan struct{}
}

// New returns a tracker that accepts work. The process uses Default.
func New() *Tracker {
	return &Tracker{
		running:   map[string]int{},
		producing: true,
		accepting: true,
		stopping:  make(chan struct{}),
		drained:   make(chan struct{}),
	}
}

// Default is the process's tracker.
var Default = New()

// Begin records request work by name and returns the function that ends it.
// It is refused only after CloseAndWait, which the shutdown runs once every
// request has ended, so work a request starts is always waited for.
func (t *Tracker) Begin(name string) (func(), bool) {
	return t.begin(name, false)
}

// BeginPass records one pass of a background loop. It is refused from the
// moment the stop begins, so no loop starts new work during a stop.
func (t *Tracker) BeginPass(name string) (func(), bool) {
	return t.begin(name, true)
}

func (t *Tracker) begin(name string, pass bool) (func(), bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.accepting || (pass && !t.producing) {
		return func() {}, false
	}
	t.running[name]++
	t.total++
	var once sync.Once
	return func() { once.Do(func() { t.end(name) }) }, true
}

func (t *Tracker) end(name string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.running[name]--
	if t.running[name] == 0 {
		delete(t.running, name)
	}
	t.total--
	if t.total == 0 && !t.accepting {
		close(t.drained)
	}
}

// Go runs fn as recorded request work. It returns false, without running fn,
// once the tracker no longer accepts work.
func (t *Tracker) Go(name string, fn func()) bool {
	done, ok := t.Begin(name)
	if !ok {
		return false
	}
	go func() {
		defer done()
		fn()
	}()
	return true
}

// Stopping is closed when the stop begins; a loop between passes checks it.
func (t *Tracker) Stopping() <-chan struct{} {
	return t.stopping
}

// StopProducers refuses new background passes from now on.
func (t *Tracker) StopProducers() {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.producing {
		t.producing = false
		close(t.stopping)
	}
}

// CloseAndWait refuses all new work and waits until the running work ends or
// ctx ends. It returns what was still running, by name, when it stopped waiting.
func (t *Tracker) CloseAndWait(ctx context.Context) map[string]int {
	t.mu.Lock()
	if t.producing {
		t.producing = false
		close(t.stopping)
	}
	if t.accepting {
		t.accepting = false
		if t.total == 0 {
			close(t.drained)
		}
	}
	t.mu.Unlock()
	select {
	case <-t.drained:
		return nil
	case <-ctx.Done():
	}
	return t.Running()
}

// Running returns the work running now, by name.
func (t *Tracker) Running() map[string]int {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.total == 0 {
		return nil
	}
	running := make(map[string]int, len(t.running))
	for name, count := range t.running {
		running[name] = count
	}
	return running
}

// Describe writes running work as "name ×count" in name order, for logs.
func Describe(running map[string]int) string {
	names := make([]string, 0, len(running))
	for name := range running {
		names = append(names, name)
	}
	sort.Strings(names)
	parts := make([]string, 0, len(names))
	for _, name := range names {
		parts = append(parts, name+" ×"+strconv.Itoa(running[name]))
	}
	return strings.Join(parts, ", ")
}

// BeginPass records a background pass on the process's tracker.
func BeginPass(name string) (func(), bool) { return Default.BeginPass(name) }

// Go runs fn as request work on the process's tracker.
func Go(name string, fn func()) bool { return Default.Go(name, fn) }

// Stopping reports the process's stop to loops between passes.
func Stopping() <-chan struct{} { return Default.Stopping() }
