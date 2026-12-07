// row_submission_retry_fixture_test.go
// Shared disposable fixture for the new-row resend tests (#194): users, rights, the save and its counters.
// Drives the real add-row handler and lazy transaction in process, behind a real HTTP server, or in a
// second application process started from the test binary. Uses no receipt code, so the duplicate
// baseline also compiles and runs on an unfixed release.
package dtt_crud_workflows_test

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/dbutils"
	create "easelect/backend/core_components/dynamic_table_tools/dtt_1_row_crud/dtt_1_row_create"
	workflows "easelect/backend/core_components/dynamic_table_tools/dtt_crud_workflows"
	"easelect/backend/core_components/event_bus"
	"easelect/backend/core_components/middlewares"
	"easelect/backend/core_components/runtimepaths"
	e_sessions "easelect/backend/core_components/sessions"
	"github.com/gorilla/sessions"
)

// retryAttemptField is the form field of the browser's attempt id. The fixed
// tests check that it equals row_submission_receipts.FormField.
const retryAttemptField = "submission_attempt_id"

// retrySubmission is one save as the add-row form sends it: the fields, one
// picture for the dataset's image relation and the browser's attempt id.
type retrySubmission struct {
	user    int
	attempt string
	title   string
	picture []byte
	// skipDescription leaves out a required field so the save is refused.
	skipDescription bool
}

type retryResult struct {
	Code         int
	RowID        int64  `json:"row_id"`
	Replayed     bool   `json:"replayed"`
	ErrorLangKey string `json:"error_lang_key"`
	Body         string
	// ReusedConnection tells whether a real HTTP send went over a kept-alive connection.
	ReusedConnection bool
}

type retryFixture struct {
	t            *testing.T
	db           *sql.DB
	connect      func(string) *sql.DB
	runtimeRoot  string
	storageRoot  string
	relationID   int64
	languages    []string
	multilingual map[string]bool
	titleFilter  string
	events       <-chan event_bus.Event
}

// newRetryFixture loads the public bootstrap on a disposable cluster and signs
// in two administrators who may add tickets (tiketit, table_uid 10) with a picture.
func newRetryFixture(t *testing.T) *retryFixture {
	t.Helper()
	db, connect := workflows.RegistrationDisposableDBForTest(t)
	workflows.LoadPublicBootstrapForTest(t, db)
	oldDB, oldBasic, oldGuest := backend.Db, backend.DbBasic, backend.DbGuest
	backend.Db, backend.DbBasic, backend.DbGuest = db, db, db
	t.Cleanup(func() { backend.Db, backend.DbBasic, backend.DbGuest = oldDB, oldBasic, oldGuest })
	oldStore, oldName := e_sessions.Store, e_sessions.SessionName
	e_sessions.Store = sessions.NewCookieStore([]byte("submission-retry-test-32-byte-k!"))
	e_sessions.SessionName = "retry_test"
	t.Cleanup(func() { e_sessions.Store, e_sessions.SessionName = oldStore, oldName })
	root := t.TempDir()
	paths, err := runtimepaths.Resolve(root, root, false)
	if err != nil {
		t.Fatal(err)
	}
	oldPaths := runtimepaths.Current()
	if err := runtimepaths.Configure(paths); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = runtimepaths.Configure(oldPaths) })
	f := &retryFixture{t: t, db: db, connect: connect, runtimeRoot: root, storageRoot: paths.StorageRoot, multilingual: map[string]bool{}}
	// Two administrators: the picture's asset row needs the add-row right on its own table.
	f.mustExec(`INSERT INTO system_users(id,username,full_name,enabled,admin_access_allowed) VALUES
		(42101,'retry_one','Retry One',true,true),(42102,'retry_two','Retry Two',true,true)`)
	f.mustExec(`INSERT INTO system_user_group_memberships(user_id,group_id) VALUES (42101,1),(42102,1)`)
	// Application start registers the route; the bootstrap alone does not.
	f.mustExec(`INSERT INTO system_functions(id,name,disabled,"package",specific_table_related,creation_spec,
		rate_limit_amount,rate_limit_minutes,url_route_endpoint,ui_only)
		SELECT 4990,'dtt_1_row_create.AddRowMultipartHandlerWrapper',false,'dtt_1_row_create',true,'retry test',
		       200,20,'/api/add-row-multipart',false
		WHERE NOT EXISTS (SELECT 1 FROM system_functions WHERE url_route_endpoint='/api/add-row-multipart')`)
	f.mustExec(`INSERT INTO system_group_table_func_rights(user_group_id,function_id,target_table_uid)
		SELECT 1, f.id, uid FROM system_functions f, (VALUES (10),(303)) AS t(uid)
		WHERE f.url_route_endpoint='/api/add-row-multipart'
		  AND NOT EXISTS (SELECT 1 FROM system_group_table_func_rights r
		                  WHERE r.user_group_id=1 AND r.function_id=f.id AND r.target_table_uid=t.uid)`)
	// The example ticket dataset ships with an image relation from tiketit_assets,
	// as a site's own datasets get one.
	if err := db.QueryRow(`SELECT id FROM system_foreign_key_relations_1_m
		WHERE source_table_uid=303 AND target_table_uid=10`).Scan(&f.relationID); err != nil {
		t.Fatal(err)
	}
	// Multilingual fields take a value in every active language, as the form sends them.
	languageRows, err := db.Query(`SELECT language_code FROM system_languages
		WHERE is_enabled AND public_selector_ready AND coverage_status='complete' AND review_status='approved'
		ORDER BY is_default DESC, sort_order, language_code`)
	if err != nil {
		t.Fatal(err)
	}
	for languageRows.Next() {
		var code string
		if err := languageRows.Scan(&code); err != nil {
			t.Fatal(err)
		}
		f.languages = append(f.languages, code)
	}
	languageRows.Close()
	columnRows, err := db.Query(`SELECT column_name FROM system_column_details WHERE table_uid=10 AND is_multilingual`)
	if err != nil {
		t.Fatal(err)
	}
	for columnRows.Next() {
		var column string
		if err := columnRows.Scan(&column); err != nil {
			t.Fatal(err)
		}
		f.multilingual[column] = true
	}
	columnRows.Close()
	if len(f.languages) == 0 {
		t.Fatal("fixture has no active language")
	}
	f.titleFilter = "otsikko = $1"
	if f.multilingual["otsikko"] {
		f.titleFilter = "otsikko::jsonb ->> '" + f.languages[0] + "' = $1"
	}
	events, unsubscribe := event_bus.Bus.Subscribe("tiketit")
	t.Cleanup(unsubscribe)
	f.events = events
	return f
}

func (f *retryFixture) mustExec(query string, args ...interface{}) {
	f.t.Helper()
	if _, err := f.db.Exec(query, args...); err != nil {
		f.t.Fatal(err)
	}
}

// body builds the multipart save the add-row form sends.
func (f *retryFixture) body(s retrySubmission) (contentType string, body []byte) {
	f.t.Helper()
	var buffer bytes.Buffer
	form := multipart.NewWriter(&buffer)
	fields := map[string]interface{}{
		"otsikko": s.title, "vastuutiimi": "Tuki", "tila": "Uusi",
		"prioriteetti": "Normaali", "pyyntotyyppi": "Kysymys",
	}
	if !s.skipDescription {
		fields["kuvaus"] = "Kuvaus"
	}
	for name, value := range fields {
		if f.multilingual[name] {
			translated := map[string]interface{}{}
			for _, code := range f.languages {
				translated[code] = value
			}
			fields[name] = translated
		}
	}
	fields["_childRows"] = []map[string]interface{}{{"relationId": f.relationID, "data": map[string]interface{}{}}}
	payload, err := json.Marshal(fields)
	if err != nil {
		f.t.Fatal(err)
	}
	if err := form.WriteField("jsonPayload", string(payload)); err != nil {
		f.t.Fatal(err)
	}
	if s.attempt != "" {
		if err := form.WriteField(retryAttemptField, s.attempt); err != nil {
			f.t.Fatal(err)
		}
	}
	part, err := form.CreateFormFile("file_child_0", "kuva.png")
	if err != nil {
		f.t.Fatal(err)
	}
	if _, err := part.Write(s.picture); err != nil {
		f.t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		f.t.Fatal(err)
	}
	return form.FormDataContentType(), buffer.Bytes()
}

// retrySignIn gives the request the session and actor the application's sign-in
// middleware would give the signed-in person.
func retrySignIn(r *http.Request, user int) (*http.Request, error) {
	session, err := e_sessions.Store.Get(r, e_sessions.SessionName)
	if err != nil {
		return nil, err
	}
	session.Values["user_id"] = user
	session.Values["user_role"] = "admin"
	return r.WithContext(dbutils.SetRequestActorContext(r.Context(), dbutils.NewRequestActorContext(user, "admin"))), nil
}

func (f *retryFixture) signIn(r *http.Request, user int) *http.Request {
	f.t.Helper()
	signedIn, err := retrySignIn(r, user)
	if err != nil {
		f.t.Fatal(err)
	}
	return signedIn
}

func addRowHandler() http.Handler {
	return middlewares.WithLazyTransaction(http.HandlerFunc(create.AddRowMultipartHandlerWrapper))
}

// send runs one save in process and returns the handler's answer.
func (f *retryFixture) send(s retrySubmission) retryResult {
	f.t.Helper()
	contentType, body := f.body(s)
	req := httptest.NewRequest(http.MethodPost, "/api/add-row-multipart?dataset=tiketit", bytes.NewReader(body))
	req.Header.Set("Content-Type", contentType)
	rec := httptest.NewRecorder()
	addRowHandler().ServeHTTP(rec, f.signIn(req, s.user))
	result := retryResult{Code: rec.Code, Body: rec.Body.String()}
	_ = json.Unmarshal(rec.Body.Bytes(), &result)
	return result
}

// retryServer is a real HTTP server in front of the add-row route. Posts counts
// every save that reached it; a GET only opens a kept-alive connection.
type retryServer struct {
	*httptest.Server
	Posts atomic.Int32
	// Withheld holds the status of each committed answer that was never sent.
	Withheld chan int
}

// server starts the add-row route behind a real HTTP listener. The X-Retry-User
// header names the signed-in person in place of a session cookie. When
// loseReply(n) is true for the n-th save, the save runs and commits, then the
// connection is closed without an answer: the process died after its commit.
func (f *retryFixture) server(loseReply func(n int32) bool) *retryServer {
	f.t.Helper()
	server := &retryServer{Withheld: make(chan int, 8)}
	handler := addRowHandler()
	server.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		n := server.Posts.Add(1)
		user, _ := strconv.Atoi(r.Header.Get("X-Retry-User"))
		r = f.signIn(r, user)
		if loseReply == nil || !loseReply(n) {
			handler.ServeHTTP(w, r)
			return
		}
		answer := httptest.NewRecorder()
		handler.ServeHTTP(answer, r)
		server.Withheld <- answer.Code
		connection, _, err := w.(http.Hijacker).Hijack()
		if err != nil {
			f.t.Errorf("hijack: %v", err)
			return
		}
		_ = connection.Close()
	}))
	f.t.Cleanup(server.Close)
	return server
}

// retryHelperEnv carries a second application process's configuration.
const retryHelperEnv = "FILTEREST_TEST_ROW_SUBMISSION_PROCESS"

type retryHelperConfig struct {
	DSN            string
	RuntimeRoot    string
	DieAfterCommit bool
}

// TestRowSubmissionRetryHelperProcess is not a test of its own. The resend tests
// start the test binary again with retryHelperEnv set; this function then serves
// the add-row route as a separate application process with its own memory and
// connections, against the same disposable database and storage. With
// DieAfterCommit it lets the first save commit and then exits before answering.
func TestRowSubmissionRetryHelperProcess(t *testing.T) {
	raw := os.Getenv(retryHelperEnv)
	if raw == "" {
		return
	}
	var config retryHelperConfig
	if err := json.Unmarshal([]byte(raw), &config); err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("postgres", config.DSN)
	if err != nil {
		t.Fatal(err)
	}
	backend.Db, backend.DbBasic, backend.DbGuest = db, db, db
	e_sessions.Store = sessions.NewCookieStore([]byte("submission-retry-test-32-byte-k!"))
	e_sessions.SessionName = "retry_test"
	paths, err := runtimepaths.Resolve(config.RuntimeRoot, config.RuntimeRoot, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := runtimepaths.Configure(paths); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewUnstartedServer(nil)
	handler := addRowHandler()
	server.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := strconv.Atoi(r.Header.Get("X-Retry-User"))
		signedIn, err := retrySignIn(r, user)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !config.DieAfterCommit {
			handler.ServeHTTP(w, signedIn)
			return
		}
		answer := httptest.NewRecorder()
		handler.ServeHTTP(answer, signedIn)
		fmt.Printf("retry-process: committed %d\n", answer.Code)
		os.Exit(3)
	})
	server.Start()
	fmt.Printf("retry-process: listening %s\n", server.URL)
	select {}
}

// retryProcess is a separate application process serving the add-row route.
type retryProcess struct {
	URL       string
	committed chan int
	exited    chan error
}

// startProcess starts a second application process on the fixture's database
// and storage, as a replaced or updated copy of the application would run.
func (f *retryFixture) startProcess(dieAfterCommit bool) *retryProcess {
	f.t.Helper()
	var socket, port string
	if err := f.db.QueryRow(`SELECT current_setting('unix_socket_directories'), current_setting('port')`).Scan(&socket, &port); err != nil {
		f.t.Fatal(err)
	}
	config, err := json.Marshal(retryHelperConfig{
		DSN:         fmt.Sprintf("host=%s port=%s user=test_owner dbname=postgres sslmode=disable", socket, port),
		RuntimeRoot: f.runtimeRoot, DieAfterCommit: dieAfterCommit,
	})
	if err != nil {
		f.t.Fatal(err)
	}
	command := exec.Command(os.Args[0], "-test.run=^TestRowSubmissionRetryHelperProcess$", "-test.count=1")
	command.Env = append(os.Environ(), retryHelperEnv+"="+string(config))
	stdout, err := command.StdoutPipe()
	if err != nil {
		f.t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		f.t.Fatal(err)
	}
	process := &retryProcess{committed: make(chan int, 1), exited: make(chan error, 1)}
	listening := make(chan string, 1)
	go func() {
		scanner := bufio.NewScanner(stdout)
		for scanner.Scan() {
			line := scanner.Text()
			if address, ok := strings.CutPrefix(line, "retry-process: listening "); ok {
				listening <- address
			}
			if code, ok := strings.CutPrefix(line, "retry-process: committed "); ok {
				status, _ := strconv.Atoi(code)
				process.committed <- status
			}
		}
		process.exited <- command.Wait()
	}()
	f.t.Cleanup(func() { _ = command.Process.Kill() })
	select {
	case process.URL = <-listening:
	case err := <-process.exited:
		f.t.Fatalf("second application process ended before serving: %v", err)
	case <-time.After(60 * time.Second):
		f.t.Fatal("second application process did not start")
	}
	return process
}

// open sends a GET so the client keeps an idle connection for the next save.
func (f *retryFixture) open(client *http.Client, origin string) {
	f.t.Helper()
	response, err := client.Get(origin + "/")
	if err != nil {
		f.t.Fatal(err)
	}
	_, _ = io.Copy(io.Discard, response.Body)
	_ = response.Body.Close()
}

// post sends one save over real HTTP. err is the transport failure a browser
// sees when the answer is lost.
func (f *retryFixture) post(client *http.Client, origin string, s retrySubmission) (retryResult, error) {
	f.t.Helper()
	contentType, body := f.body(s)
	req, err := http.NewRequest(http.MethodPost, origin+"/api/add-row-multipart?dataset=tiketit", bytes.NewReader(body))
	if err != nil {
		f.t.Fatal(err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("X-Retry-User", strconv.Itoa(s.user))
	var result retryResult
	req = req.WithContext(httptrace.WithClientTrace(req.Context(), &httptrace.ClientTrace{
		GotConn: func(info httptrace.GotConnInfo) { result.ReusedConnection = info.Reused },
	}))
	response, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(response.Body)
	if err != nil {
		return result, err
	}
	result.Code, result.Body = response.StatusCode, string(raw)
	_ = json.Unmarshal(raw, &result)
	return result, nil
}

func (f *retryFixture) rows(title string) (count int) {
	f.t.Helper()
	if err := f.db.QueryRow(`SELECT count(*) FROM tiketit WHERE `+f.titleFilter, title).Scan(&count); err != nil {
		f.t.Fatal(err)
	}
	return count
}

func (f *retryFixture) pictures(title string) (count int) {
	f.t.Helper()
	if err := f.db.QueryRow(`SELECT count(*) FROM tiketit_assets a JOIN tiketit t ON t.id=a.tiketit_id
		WHERE t.id IN (SELECT id FROM tiketit WHERE `+f.titleFilter+`)`, title).Scan(&count); err != nil {
		f.t.Fatal(err)
	}
	return count
}

// storedFiles counts every file the saves left in the storage root.
func (f *retryFixture) storedFiles() (count int) {
	f.t.Helper()
	err := filepath.WalkDir(f.storageRoot, func(_ string, entry fs.DirEntry, err error) error {
		if err == nil && entry.Type().IsRegular() {
			count++
		}
		return err
	})
	if err != nil && !os.IsNotExist(err) {
		f.t.Fatal(err)
	}
	return count
}

// createEvents drains the dataset's events and counts the row creations.
func (f *retryFixture) createEvents() int {
	count := 0
	deadline := time.After(200 * time.Millisecond)
	for {
		select {
		case event := <-f.events:
			if event.Action == "create" {
				count++
			}
		case <-deadline:
			return count
		}
	}
}

// retryPNG returns a small real PNG; the blue channel makes two pictures differ.
func retryPNG(t *testing.T, blue uint8) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, 4, 3))
	for x := 0; x < 4; x++ {
		for y := 0; y < 3; y++ {
			picture.Set(x, y, color.RGBA{R: uint8(60 * x), G: uint8(80 * y), B: blue, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}
