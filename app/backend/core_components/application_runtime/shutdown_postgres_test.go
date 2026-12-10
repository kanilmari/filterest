// shutdown_postgres_test.go
// Stops a real application process with SIGTERM while a signed-in save waits on a database lock.
// Connects the production Run, its HTTP stack, the audit writer and the pools to disposable PostgreSQL.
// Proves an admitted save finishes and is recorded before the connections close (#199 phase A, batch 02).
package application_runtime

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	esessions "easelect/backend/core_components/sessions"
	"github.com/lib/pq"
)

const shutdownProcessVariable = "FILTEREST_TEST_SHUTDOWN_PROCESS"

// TestShutdownApplicationProcess is the application process the shutdown test
// starts. It runs the production Run unchanged, as main does, and returns at
// once without its variable.
func TestShutdownApplicationProcess(t *testing.T) {
	if os.Getenv(shutdownProcessVariable) != "1" {
		return
	}
	// The overrun test shortens the wait for requests so it need not hold a
	// save for half a minute; the audit write and the pool close keep theirs.
	if work := os.Getenv("FILTEREST_TEST_SHUTDOWN_WORK_BUDGET"); work != "" {
		duration, err := time.ParseDuration(work)
		if err != nil {
			t.Fatal(err)
		}
		defaultShutdownBudget.work = duration
	}
	application := os.Getenv("FILTEREST_TEST_SHUTDOWN_APPLICATION")
	Run(Options{
		BuildEnvironment: "prod",
		InstallationRoot: os.Getenv("FILTEREST_TEST_SHUTDOWN_INSTALLATION"),
		ApplicationRoot:  application,
		FrontendRoot:     filepath.Join(application, "frontend"),
	})
	// main returns here, so the process ends as a released binary does.
	os.Exit(0)
}

// shutdownOutput collects the application process's log lines for the test.
type shutdownOutput struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (o *shutdownOutput) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.Write(p)
}

func (o *shutdownOutput) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()
	return o.buf.String()
}

// shutdownProcess is one running application process and its database.
type shutdownProcess struct {
	owner  *sql.DB
	url    string
	cmd    *exec.Cmd
	output *shutdownOutput
	exited chan error
}

func shutdownRandomKey(t *testing.T) string {
	t.Helper()
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(key)
}

// startShutdownProcess builds a fresh public installation on disposable
// PostgreSQL and starts the application against it. childSettings go to the
// application process only.
func startShutdownProcess(t *testing.T, childSettings map[string]string) *shutdownProcess {
	t.Helper()
	if os.Getenv("FILTEREST_TEST_DISPOSABLE_POSTGRES") != "1" {
		t.Skip("sandbox: PostgreSQL disabled; set FILTEREST_TEST_DISPOSABLE_POSTGRES=1 outside the sandbox")
	}
	root := t.TempDir()
	socket := filepath.Join(root, "socket")
	if err := os.Mkdir(socket, 0700); err != nil {
		t.Fatal(err)
	}
	bin := "/usr/lib/postgresql/16/bin/"
	data := filepath.Join(root, "db")
	run := func(name string, args ...string) {
		t.Helper()
		if output, err := exec.Command(bin+name, args...).CombinedOutput(); err != nil {
			t.Fatalf("%s: %v: %s", name, err, output)
		}
	}
	const pgPort = "15471"
	run("initdb", "-D", data, "-A", "trust", "-U", "fixture_owner", "--no-locale", "--encoding=UTF8")
	run("pg_ctl", "-D", data, "-l", filepath.Join(root, "postgres.log"), "-o", "-h '' -k '"+socket+"' -p "+pgPort, "-w", "start")
	t.Cleanup(func() {
		output, err := exec.Command(bin+"pg_ctl", "-D", data, "-m", "immediate", "-w", "stop").CombinedOutput()
		if err != nil {
			t.Errorf("stop: %v %s", err, output)
		}
	})
	owner, err := sql.Open("postgres", "host="+socket+" port="+pgPort+" user=fixture_owner dbname=postgres sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { owner.Close() })
	if err := owner.Ping(); err != nil {
		t.Fatal(err)
	}
	roles := map[string]string{"DB_BASIC_USER": "shutdown_basic", "DB_GUEST_USER": "shutdown_guest", "DB_READONLY_USER": "shutdown_readonly", "DB_CONFIDENTIAL_USER": "shutdown_confidential"}
	for _, role := range roles {
		if _, err := owner.Exec("CREATE ROLE " + pq.QuoteIdentifier(role) + " LOGIN"); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"schema.sql", "seed_data.sql"} {
		script, err := os.ReadFile(filepath.Join("..", "..", "..", "server_tools", "public_bootstrap", name))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := owner.Exec(string(script)); err != nil {
			t.Fatal(name, err)
		}
	}
	// A fresh installation's limited roles start without table grants; the
	// application's own required startup gives them what they need.
	for _, role := range roles {
		if _, err := owner.Exec("REVOKE ALL ON ALL TABLES IN SCHEMA public FROM " + pq.QuoteIdentifier(role)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := owner.Exec(`INSERT INTO system_users(id,username,enabled,main_group_id,admin_access_allowed) VALUES(501,'shutdown_basic_user',true,2,false),(502,'shutdown_admin',true,1,true);
INSERT INTO system_user_group_memberships(user_id,group_id) VALUES(501,2),(502,1);
INSERT INTO restricted.users_restricted(id,login_name,password,email,login_verification_method) VALUES(501,'shutdown_basic_user','unused fixture password','basic@example.invalid','none'),(502,'shutdown_admin_login','unused fixture password','admin@example.invalid','none');`); err != nil {
		t.Fatal(err)
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	httpPort := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	listener.Close()
	application, err := filepath.Abs(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	installation := filepath.Join(root, "installation")
	if err := os.MkdirAll(installation, 0700); err != nil {
		t.Fatal(err)
	}
	settings := map[string]string{
		shutdownProcessVariable:                "1",
		"FILTEREST_TEST_SHUTDOWN_APPLICATION":  application,
		"FILTEREST_TEST_SHUTDOWN_INSTALLATION": installation,
		"FILTEREST_ROOT":                       installation,
		"ENVIRONMENT_TYPE":                     "prod",
		"FILTEREST_LOCAL_TLS":                  "false",
		"PORT":                                 httpPort,
		"APP_PORT":                             "",
		"BASE_URL":                             "http://127.0.0.1:" + httpPort,
		"DB_HOST":                              socket,
		"DB_PORT":                              pgPort,
		"DB_NAME":                              "postgres",
		"DB_SSLMODE":                           "disable",
		"DB_USER":                              "",
		"DB_PASSWORD":                          "",
		"DB_ADMIN_USER":                        "fixture_owner",
		"DB_ADMIN_PASSWORD":                    "unused-fixture-password",
		"DB_BASIC_PASSWORD":                    "unused-fixture-password",
		"DB_GUEST_PASSWORD":                    "unused-fixture-password",
		"DB_READONLY_PASSWORD":                 "unused-fixture-password",
		"DB_CONFIDENTIAL_PASSWORD":             "unused-fixture-password",
		"SESSION_KEY":                          shutdownRandomKey(t),
		"SESSION_SECRET_KEY":                   shutdownRandomKey(t),
		"INSTANCE_NAME":                        "shutdown-proof",
		"SESSION_COOKIE_MODE":                  "isolated",
		"SESSION_COOKIE_NAME":                  "",
		"ENABLE_SQL_MIGRATIONS":                "1",
		"FILTEREST_APPLY_PERMISSION_CLEANUP":   "",
		"FILTEREST_DEV_ADMIN_USERNAME":         "",
		"FILTEREST_DEV_ADMIN_PASSWORD":         "",
		"EASELECT_DESIRED_STATE":               "",
		"FILTEREST_BROWSING_MODE":              "",
		"FILTEREST_BROWSING_HTTP_SOCKET":       "",
		"POSTMARK_API_KEY":                     "",
	}
	for key, role := range roles {
		settings[key] = role
	}
	// The test process signs its cookies with the same settings, so they are
	// set here too and the child inherits them.
	for key, value := range settings {
		t.Setenv(key, value)
	}

	process := &shutdownProcess{owner: owner, url: "http://127.0.0.1:" + httpPort, output: &shutdownOutput{}, exited: make(chan error, 1)}
	process.cmd = exec.Command(os.Args[0], "-test.run=^TestShutdownApplicationProcess$", "-test.timeout=5m")
	process.cmd.Env = os.Environ()
	for key, value := range childSettings {
		process.cmd.Env = append(process.cmd.Env, key+"="+value)
	}
	process.cmd.Stdout, process.cmd.Stderr = process.output, process.output
	if err := process.cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { process.exited <- process.cmd.Wait() }()
	t.Cleanup(func() {
		if process.cmd.ProcessState == nil {
			_ = process.cmd.Process.Kill()
			<-process.exited
		}
		if t.Failed() {
			t.Logf("application output:\n%s", process.output.String())
		}
	})
	deadline := time.Now().Add(2 * time.Minute)
	for {
		select {
		case err := <-process.exited:
			process.exited <- err
			t.Fatalf("the application process exited before it was ready: %v", err)
		default:
		}
		if response, err := (&http.Client{Timeout: 5 * time.Second}).Get(process.url + "/health"); err == nil {
			response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return process
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("the application process did not become ready")
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// signedInCookies signs a fixture user in with the process's own cookie keys:
// basic user 501 or administrator 502.
func signedInCookies(t *testing.T, uid int, role string) []*http.Cookie {
	t.Helper()
	previous := esessions.Store
	esessions.Store = nil
	esessions.InitSessionStore()
	t.Cleanup(func() { esessions.Store = previous })
	return standbyFixtureCookies(t, uid, role, false)
}

// shutdownSaveResult is what the signed-in person's browser received.
type shutdownSaveResult struct {
	status int
	body   string
	err    error
}

// openLiveUpdates opens a signed-in live update stream, as every open tab
// does, and returns a channel closed when the stream ends. A fresh
// installation grants the stream to administrators only.
func openLiveUpdates(t *testing.T, process *shutdownProcess) <-chan struct{} {
	t.Helper()
	// The deadline bounds the connect and the first read; the test ends well
	// before it.
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, process.url+"/api/sse/subscribe?datasets=palvelukatalogi", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Accept", "text/event-stream")
	for _, cookie := range signedInCookies(t, 502, "admin") {
		request.AddCookie(cookie)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	first := make([]byte, len(": connected"))
	if response.StatusCode != http.StatusOK {
		t.Fatalf("live updates answered %d", response.StatusCode)
	}
	if _, err := io.ReadFull(response.Body, first); err != nil || string(first) != ": connected" {
		t.Fatalf("live updates did not connect: %q %v", first, err)
	}
	ended := make(chan struct{})
	go func() {
		_, _ = io.Copy(io.Discard, response.Body)
		close(ended)
	}()
	return ended
}

// startBlockedSave sends a signed-in personal field selection save named
// name and returns once it waits inside its transaction for the test's lock.
// unreadTail spaces after the JSON stay unread by the handler. It returns the
// lock, the browser's answer and the chosen fields in the order sent.
func startBlockedSave(t *testing.T, process *shutdownProcess, name string, unreadTail int) (*sql.Tx, <-chan shutdownSaveResult, []string) {
	t.Helper()
	cookies := signedInCookies(t, 501, "basic")
	var columns []string
	rows, err := process.owner.Query(`SELECT c.column_name FROM system_column_details c JOIN system_db_tables d USING(table_uid) WHERE d.table_name='palvelukatalogi' AND NOT COALESCE(c.hide_everywhere,false) AND COALESCE(c.client_delivery_mode,'include')='include' ORDER BY c.column_uid LIMIT 3`)
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatal(err)
		}
		// Reversed, so a save that ignored the chosen order shows.
		columns = append([]string{name}, columns...)
	}
	rows.Close()
	if len(columns) < 2 {
		t.Fatal("starter dataset lacks selectable columns")
	}
	quoted := make([]string, len(columns))
	for i, column := range columns {
		quoted[i] = strconv.Quote(column)
	}

	// The save may read but waits at its first member write: the person has
	// pressed Save, the application has admitted it and opened its transaction.
	lock, err := process.owner.Begin()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lock.Rollback() })
	if _, err := lock.Exec(`LOCK TABLE public.system_column_field_set_members IN SHARE MODE`); err != nil {
		t.Fatal(err)
	}
	saved := make(chan shutdownSaveResult, 1)
	go func() {
		body := fmt.Sprintf(`{"dataset":"palvelukatalogi","view_key":"article_view","name":%q,"visible_columns":[%s]}`, name, strings.Join(quoted, ",")) + strings.Repeat(" ", unreadTail)
		request, err := http.NewRequest(http.MethodPost, process.url+"/api/view-field-sets/personal/save", strings.NewReader(body))
		if err != nil {
			saved <- shutdownSaveResult{err: err}
			return
		}
		request.Header.Set("Content-Type", "application/json")
		request.Header.Set("Accept", "application/json")
		request.Header.Set("X-CSRF-Token", "fixture-csrf")
		for _, cookie := range cookies {
			request.AddCookie(cookie)
		}
		response, err := (&http.Client{Timeout: time.Minute}).Do(request)
		if err != nil {
			saved <- shutdownSaveResult{err: err}
			return
		}
		defer response.Body.Close()
		text, err := io.ReadAll(response.Body)
		saved <- shutdownSaveResult{status: response.StatusCode, body: string(text), err: err}
	}()
	waitStart := time.Now()
	for {
		var waiting int
		// The waiting session is the save's own transaction (one call of the
		// database's article save function): it has inserted its collection row,
		// so it holds that table's write lock, and waits at the member write.
		if err := process.owner.QueryRow(`SELECT count(*) FROM pg_locks w JOIN pg_locks p ON p.pid=w.pid JOIN pg_stat_activity a ON a.pid=w.pid
 WHERE NOT w.granted AND w.relation='public.system_column_field_set_members'::regclass
   AND p.granted AND p.mode='RowExclusiveLock' AND p.relation='public.system_column_field_sets'::regclass
   AND a.xact_start IS NOT NULL`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting > 0 {
			break
		}
		select {
		case result := <-saved:
			t.Fatalf("the save answered before it reached the lock: %d %s %v", result.status, result.body, result.err)
		default:
		}
		if time.Since(waitStart) > 30*time.Second {
			var locks string
			_ = process.owner.QueryRow(`SELECT COALESCE(string_agg(w.pid||' '||a.query||' xact='||(a.xact_start IS NOT NULL)||' holds='||(SELECT COALESCE(string_agg(l.relation::regclass::text||':'||l.mode||':'||l.granted, ','),'') FROM pg_locks l WHERE l.pid=w.pid AND l.relation IS NOT NULL), ' | '),'none') FROM pg_locks w JOIN pg_stat_activity a ON a.pid=w.pid WHERE NOT w.granted`).Scan(&locks)
			t.Fatalf("the save never reached its member write; waiting: %s", locks)
		}
		time.Sleep(50 * time.Millisecond)
	}

	return lock, saved, columns
}

func TestSIGTERMCompletesAdmittedSavePostgres(t *testing.T) {
	process := startShutdownProcess(t, nil)
	// An open tab keeps a live update stream; it must not hold the stop.
	streamEnded := openLiveUpdates(t, process)
	lock, saved, columns := startBlockedSave(t, process, "Saved during shutdown", 0)

	if err := process.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	signalled := time.Now()
	select {
	case err := <-process.exited:
		process.exited <- err
		_ = lock.Rollback()
		result := <-saved
		t.Fatalf("the application exited %v after SIGTERM (%v) while an admitted save was still running; the save got status=%d err=%v",
			time.Since(signalled).Round(time.Millisecond), err, result.status, result.err)
	case <-time.After(1500 * time.Millisecond):
	}
	select {
	case <-streamEnded:
	default:
		t.Fatal("the live update stream was still open while the stop waited for the save")
	}
	// While it finishes, nothing new gets in.
	if response, err := (&http.Client{Timeout: 5 * time.Second}).Get(process.url + "/api/user-profile"); err == nil {
		response.Body.Close()
		if response.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("a request during shutdown answered %d; want a refused connection or 503", response.StatusCode)
		}
	}

	if err := lock.Rollback(); err != nil {
		t.Fatal(err)
	}
	var result shutdownSaveResult
	select {
	case result = <-saved:
	case <-time.After(20 * time.Second):
		t.Fatal("the save did not answer after its lock was released")
	}
	if result.err != nil || result.status != http.StatusOK || !strings.Contains(result.body, `"status":"ok"`) {
		t.Fatalf("the admitted save did not complete: status=%d body=%s err=%v", result.status, result.body, result.err)
	}
	select {
	case err := <-process.exited:
		var exit *exec.ExitError
		if err != nil && errors.As(err, &exit) {
			t.Fatalf("the application exited with code %d after a clean shutdown", exit.ExitCode())
		} else if err != nil {
			t.Fatal(err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("the application did not exit after the save finished")
	}

	var sets, audited int
	var visible string
	if err := process.owner.QueryRow(`SELECT count(*) FROM system_column_field_sets WHERE owner_user_id=501 AND name='Saved during shutdown'`).Scan(&sets); err != nil {
		t.Fatal(err)
	}
	// The collection keeps every field and marks the chosen ones visible, in
	// the chosen order.
	if err := process.owner.QueryRow(`SELECT COALESCE(string_agg(c.column_name, ',' ORDER BY m.sort_order), '') FROM system_column_field_set_members m JOIN system_column_field_sets s ON s.id=m.field_set_id JOIN system_column_details c ON c.table_uid=m.table_uid AND c.column_uid=m.column_uid WHERE s.owner_user_id=501 AND s.name='Saved during shutdown' AND (m.presentation_values->'article_view'->>'visible')::boolean`).Scan(&visible); err != nil {
		t.Fatal(err)
	}
	if want := strings.Join(columns, ","); sets != 1 || visible != want {
		t.Fatalf("the save is stored %d times with visible fields %q; want once with %q", sets, visible, want)
	}
	if err := process.owner.QueryRow(`SELECT count(*) FROM system_audit_log WHERE handler_name LIKE '%SavePersonalViewFieldSetHandler' AND success`).Scan(&audited); err != nil {
		t.Fatal(err)
	}
	if audited != 1 {
		t.Fatalf("the save has %d audit rows; the audit queue was not written before the connections closed", audited)
	}

	output := process.output.String()
	if strings.Contains(output, "sql: database is closed") {
		t.Fatal("work used a database connection after the pools closed")
	}
	last := -1
	for _, step := range []string{"[SHUTDOWN] draining", "[SHUTDOWN] requests finished", "[SHUTDOWN] background work finished", "[SHUTDOWN] audit flushed", "[SHUTDOWN] database pools closed"} {
		at := strings.Index(output, step)
		if at < 0 || at < last {
			t.Fatalf("shutdown step %q is missing or out of order", step)
		}
		last = at
	}
}

func TestSIGTERMReportsAnOverrunAndLeavesNoHalfSavePostgres(t *testing.T) {
	process := startShutdownProcess(t, map[string]string{"FILTEREST_TEST_SHUTDOWN_WORK_BUDGET": "2s"})
	// The body's unread tail keeps closing the connection from cancelling the
	// request by itself; only the stop's own cancellation does.
	lock, saved, _ := startBlockedSave(t, process, "Cut off by a slow stop", 256<<10)
	if err := process.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	signalled := time.Now()
	// The stop gives up on the save at its deadline and cancels it. The lock is
	// freed right then: a save that was not really cancelled would commit now.
	cancelled := "[SHUTDOWN] 1 request(s) still running after 2s: cancelled"
	for !strings.Contains(process.output.String(), cancelled) {
		if time.Since(signalled) > 15*time.Second {
			t.Fatalf("the stop never cancelled the overrunning save")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if err := lock.Rollback(); err != nil {
		t.Fatal(err)
	}
	var exitErr error
	select {
	case exitErr = <-process.exited:
	case <-time.After(30 * time.Second):
		t.Fatal("the application did not exit after its stop ran out of time")
	}
	elapsed := time.Since(signalled)
	var exit *exec.ExitError
	if !errors.As(exitErr, &exit) || exit.ExitCode() != 1 {
		t.Fatalf("exit after an overrun = %v; want exit code 1", exitErr)
	}
	budget := defaultShutdownBudget
	budget.work = 2 * time.Second
	if limit := budget.total() + 2*time.Second; elapsed < budget.work || elapsed > limit {
		t.Fatalf("the stop took %s; want between %s and %s", elapsed, budget.work, limit)
	}
	select {
	case result := <-saved:
		if result.err == nil {
			t.Fatalf("the cut-off save answered %d %s", result.status, result.body)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the cut-off save's connection stayed open")
	}
	var sets, audited int
	if err := process.owner.QueryRow(`SELECT count(*) FROM system_column_field_sets WHERE owner_user_id=501 AND name='Cut off by a slow stop'`).Scan(&sets); err != nil {
		t.Fatal(err)
	}
	if sets != 0 {
		t.Fatalf("the cut-off save left %d collections", sets)
	}
	// The cancelled save ended before the audit write, so its failure is recorded.
	if err := process.owner.QueryRow(`SELECT count(*) FROM system_audit_log WHERE handler_name LIKE '%SavePersonalViewFieldSetHandler' AND NOT success`).Scan(&audited); err != nil {
		t.Fatal(err)
	}
	if audited != 1 {
		t.Fatalf("the cut-off save has %d failure audit rows; want 1", audited)
	}
	output := process.output.String()
	last := -1
	for _, step := range []string{"[SHUTDOWN] draining", cancelled, "[SHUTDOWN] cancelled requests ended", "[SHUTDOWN] audit flushed", "[SHUTDOWN] database pools closed", "[SHUTDOWN] FAILED"} {
		at := strings.Index(output, step)
		if at < 0 || at < last {
			t.Fatalf("overrun step %q is missing or out of order", step)
		}
		last = at
	}
	if strings.Contains(output, "sql: database is closed") {
		t.Fatal("work used a database connection after the pools closed")
	}
}
