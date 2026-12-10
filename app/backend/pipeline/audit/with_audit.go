// with_audit.go
// Pipeline stage that records semantic audit events: who did what to which table and when.
// Bridges the handler response (status, duration) and the audit log table via async batch inserts.
// Exists to complement request_logging and transaction_log with business-level audit trails.
// The stage enqueues events after next returns so audit rows reflect the final outcome.
// Inserts are buffered and flushed in batches (up to 64 events or every 500 ms).
// This keeps audit I/O off the request path while preserving request-final status and duration.
package audit

import (
	"context"
	"database/sql"
	"easelect/backend/core_components/browsing_mode"
	"fmt"
	"log"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/context_keys"
	"easelect/backend/core_components/logging"
	e_sessions "easelect/backend/core_components/sessions"
)

// ──────────────────────────────────────────────────────────
// Audit event
// ──────────────────────────────────────────────────────────

// AuditEvent represents a single audit entry to be persisted.
type AuditEvent struct {
	CreatedAt     time.Time
	UserID        *int
	Username      string
	HandlerName   string
	HTTPMethod    string
	URLPath       string
	TableName     string // empty = NULL
	OperationType string // read, create, update, delete, admin, auth, other
	Success       bool
	IPAddress     string
	DurationMS    int
}

// ──────────────────────────────────────────────────────────
// Async batch inserter (singleton)
// ──────────────────────────────────────────────────────────

const (
	channelBufferSize = 4096
	batchSize         = 64
	flushInterval     = 500 * time.Millisecond
)

var (
	eventChan chan auditQueueItem
	startOnce sync.Once
	// lostEvents counts events dropped from a full queue or not inserted.
	lostEvents atomic.Int64
)

// LostEvents returns how many audit events this process has lost: dropped
// from a full queue, or in a batch whose insert failed. Flush is a barrier
// and returns nil after a failed batch, so an application stop compares this
// count before and after its flush to know whether every event was written.
func LostEvents() int64 { return lostEvents.Load() }

// A flush barrier shares the event queue so it cannot overtake earlier events.
type auditQueueItem struct {
	event   AuditEvent
	flushed chan struct{}
}

// ensureInserterRunning starts the background goroutine (once).
func ensureInserterRunning() {
	startOnce.Do(func() {
		eventChan = make(chan auditQueueItem, channelBufferSize)
		go batchInserter()
	})
}

// Flush lets tests that swap backend.Db and rare shutdown callers wait for all
// previously queued events to pass through the single batch writer. Stop event
// producers before swapping the database or shutting down. Cancellation stops
// waiting, not writing; insert failures retain the usual batch error logging.
func Flush(ctx context.Context) error {
	ensureInserterRunning()
	if err := ctx.Err(); err != nil {
		return err
	}
	flushed := make(chan struct{})
	select {
	case eventChan <- auditQueueItem{flushed: flushed}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-flushed:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// enqueue sends an event to the background inserter.
// If the channel is full (back-pressure), the event is dropped with a warning.
func enqueue(ev AuditEvent) {
	ensureInserterRunning()
	select {
	case eventChan <- auditQueueItem{event: ev}:
	default:
		lostEvents.Add(1)
		logging.WarnAttrs(
			"audit channel full; dropping event",
			slog.String("handler", ev.HandlerName),
			slog.String("method", ev.HTTPMethod),
			slog.String("path", ev.URLPath),
		)
	}
}

// batchInserter runs forever, draining the channel and inserting in batches.
func batchInserter() {
	batch := make([]AuditEvent, 0, batchSize)
	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case item := <-eventChan:
			if item.flushed != nil {
				if len(batch) > 0 {
					flushBatch(batch)
					batch = batch[:0]
				}
				// Closing never blocks, even if the caller stopped waiting.
				close(item.flushed)
				continue
			}
			batch = append(batch, item.event)
			if len(batch) >= batchSize {
				flushBatch(batch)
				batch = batch[:0]
			}
		case <-ticker.C:
			if len(batch) > 0 {
				flushBatch(batch)
				batch = batch[:0]
			}
		}
	}
}

// auditNameLookupTimeout bounds all of one batch's name reads together. Tests
// shorten it.
var auditNameLookupTimeout = backend.DisplayNameLookupTimeout

// nameAuditActors gives each event of a signed-in actor that actor's current
// display name: the session carries no name, so it is read here, off the
// request path, once per account in the batch. The reads share their own
// deadline, so a slow user table leaves names empty and never takes the time
// the insert needs; no event is lost over a name.
func nameAuditActors(db *sql.DB, batch []AuditEvent) {
	ctx, cancel := context.WithTimeout(context.Background(), auditNameLookupTimeout)
	defer cancel()
	displayNames := map[int]string{}
	for i := range batch {
		if batch[i].UserID == nil || batch[i].Username != "" {
			continue
		}
		userID := *batch[i].UserID
		if _, known := displayNames[userID]; !known {
			displayNames[userID] = backend.UserDisplayNameOr(ctx, db, userID, "")
		}
		batch[i].Username = displayNames[userID]
	}
}

// flushBatch performs a single multi-row INSERT for all events in the batch.
func flushBatch(batch []AuditEvent) {
	db := backend.Db
	if db == nil {
		lostEvents.Add(int64(len(batch)))
		return
	}

	nameAuditActors(db, batch)

	// The insert gets its own full deadline, whatever the names cost.
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Build multi-value INSERT
	// Each row has 11 columns ($1..$11 per row)
	const colsPerRow = 11
	valueStrings := make([]string, 0, len(batch))
	args := make([]interface{}, 0, len(batch)*colsPerRow)

	for i, ev := range batch {
		base := i * colsPerRow
		valueStrings = append(valueStrings, fmt.Sprintf(
			"($%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d,$%d)",
			base+1, base+2, base+3, base+4, base+5,
			base+6, base+7, base+8, base+9, base+10, base+11,
		))

		var userID interface{} = nil
		if ev.UserID != nil {
			userID = *ev.UserID
		}
		var tableName interface{} = nil
		if ev.TableName != "" {
			tableName = ev.TableName
		}
		var opType interface{} = nil
		if ev.OperationType != "" {
			opType = ev.OperationType
		}
		var ipAddr interface{} = nil
		if ev.IPAddress != "" {
			ipAddr = ev.IPAddress
		}
		var username interface{} = nil
		if ev.Username != "" {
			username = ev.Username
		}

		args = append(args,
			ev.CreatedAt,   // 1
			userID,         // 2
			username,       // 3
			ev.HandlerName, // 4
			ev.HTTPMethod,  // 5
			ev.URLPath,     // 6
			tableName,      // 7
			opType,         // 8
			ev.Success,     // 9
			ipAddr,         // 10
			ev.DurationMS,  // 11
		)
	}

	query := `INSERT INTO system_audit_log
		(created_at, user_id, username, handler_name, http_method, url_path,
		 table_name, operation_type, success, ip_address, duration_ms)
		VALUES ` + strings.Join(valueStrings, ",")

	if _, err := db.ExecContext(ctx, query, args...); err != nil {
		lostEvents.Add(int64(len(batch)))
		logging.ErrorAttrs(
			"audit batch insert failed",
			slog.Int("batch_size", len(batch)),
			slog.String("error", err.Error()),
		)
	}
}

// ──────────────────────────────────────────────────────────
// Operation type inference
// ──────────────────────────────────────────────────────────

// InferOperationType derives a semantic operation type from the handler name.
func InferOperationType(handlerName string) string {
	// This administrator stream only reads the notice. Its name must not turn
	// routine reconnects into administrative mutations in the audit classifier.
	if handlerName == "router.adminUpdateNoticeStreamHandler" {
		return "read"
	}
	h := strings.ToLower(handlerName)

	switch {
	// Row-level CRUD
	case strings.Contains(h, "row_create") || strings.Contains(h, "addrow"):
		return "create"
	case strings.Contains(h, "row_read") || strings.Contains(h, "getresults") ||
		strings.Contains(h, "getrowcount") || strings.Contains(h, "getdynamicchild") ||
		strings.Contains(h, "gettableview") || strings.Contains(h, "gettablecolumns") ||
		strings.Contains(h, "getintelligentresults"):
		return "read"
	case strings.Contains(h, "row_update") || strings.Contains(h, "updaterow"):
		return "update"
	case strings.Contains(h, "row_delete") || strings.Contains(h, "deleterows"):
		return "delete"

	// Auth operations
	case strings.Contains(h, "auth.") ||
		strings.Contains(h, "login") || strings.Contains(h, "logout") ||
		strings.Contains(h, "register") || strings.Contains(h, "session") ||
		strings.Contains(h, "fingerprint") || strings.Contains(h, "userpermissions"):
		return "auth"

	// Admin / schema operations
	case strings.Contains(h, "admin") ||
		strings.Contains(h, "createtable") || strings.Contains(h, "droptable") ||
		strings.Contains(h, "modifycolumns") || strings.Contains(h, "createindex") ||
		strings.Contains(h, "setcomments") || strings.Contains(h, "trigger") ||
		strings.Contains(h, "saveusergroup") ||
		strings.Contains(h, "foreignkey") ||
		strings.Contains(h, "consistency") || strings.Contains(h, "mediasubfolder") ||
		strings.Contains(h, "empty_rows") || strings.Contains(h, "emptyrows"):
		return "admin"

	// Translations / language
	case strings.Contains(h, "lang.") || strings.Contains(h, "translation"):
		return "read" // translations are reads unless explicitly modifying

	// Search / embeddings
	case strings.Contains(h, "embedding") || strings.Contains(h, "searchvector") ||
		strings.Contains(h, "openai") || strings.Contains(h, "textindex"):
		return "read"

	default:
		return "other"
	}
}

var lowSignalSuccessfulAuditHandlers = map[string]struct{}{
	"auth.CheckFingerprintHandler":        {},
	"auth.CheckTableRightHandler":         {},
	"auth.GetAuthModesHandler":            {},
	"devtools.SessionHandler":             {},
	"lang.GetTranslationsHandler":         {},
	"router.datasetsRedirectHandler":      {},
	"router.faviconHandler":               {},
	"router.siteManifestHandler":          {},
	"router.handleApps":                   {},
	"router.handleFrontend":               {},
	"router.robotsHandler":                {},
	"router.publicArticlesHandler":        {},
	"router.publicFeedHandler":            {},
	"router.rootHandler":                  {},
	"router.ServeStorage":                 {},
	"router.sitemapHandler":               {},
	"system_table_tools.GetGroupedTables": {},
}

// Each new skip binds a handler to its registered route. The symbol route is
// the sole asset subtree; no administrator symbol assignment is covered.
var routineSuccessfulAuditRoutes = map[string]string{
	"symbol_registry.AssetHandler":          "/symbol-assets/",
	"auth.CSRFTokenHandler":                 "/api/csrf-token",
	"lang.GetPublicUILanguagesHandler":      "/api/ui-languages",
	"product_identity.Handler":              "/api/product-identity",
	"router.adminUpdateNoticeStreamHandler": "/api/admin/update-notice/stream",
}

func matchesRoutineSuccessfulAuditRoute(handlerName, path string) bool {
	route, found := routineSuccessfulAuditRoutes[handlerName]
	if !found {
		return false
	}
	if handlerName == "symbol_registry.AssetHandler" {
		asset := strings.TrimPrefix(path, route)
		return asset != path && asset != "" && !strings.Contains(asset, "/") && strings.HasSuffix(asset, ".svg")
	}
	return path == route
}

// RegisterLowSignalSuccessfulAuditHandler adds an optional success-read audit skip.
// Between: private app activation packages -> audit filtering stage.
// Why: Public Filterest builds can omit private app handler names from core code.
func RegisterLowSignalSuccessfulAuditHandler(handlerName string) {
	if handlerName == "" {
		panic("low-signal audit handler name cannot be empty")
	}

	lowSignalSuccessfulAuditHandlers[handlerName] = struct{}{}
}

// shouldEnqueueAuditEvent keeps failed, mutating, and admin-visible events while
// dropping known high-volume, low-signal success paths such as public shell and
// startup/read introspection routes.
func shouldEnqueueAuditEvent(handlerName, operationType, method string, statusCode int, path string) bool {
	success := statusCode >= 200 && statusCode < 400
	if !success {
		return true
	}

	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
	default:
		return true
	}

	switch operationType {
	case "create", "update", "delete", "admin":
		return true
	}
	if (method == http.MethodGet || method == http.MethodHead) && matchesRoutineSuccessfulAuditRoute(handlerName, path) {
		return false
	}

	_, skip := lowSignalSuccessfulAuditHandlers[handlerName]
	return !skip
}

// ──────────────────────────────────────────────────────────
// Table name extraction
// ──────────────────────────────────────────────────────────

// extractTableName tries to determine the target table from URL query params.
func extractTableName(r *http.Request) string {
	// Most common patterns
	if t := r.URL.Query().Get("dataset"); t != "" {
		return t
	}
	if t := r.URL.Query().Get("table"); t != "" {
		return t
	}
	if t := r.URL.Query().Get("dataset_name"); t != "" {
		return t
	}
	return ""
}

// ──────────────────────────────────────────────────────────
// IP address extraction
// ──────────────────────────────────────────────────────────

// extractIP uses only the firewall-verified identity. Raw forwarding headers
// are untrusted at this layer and must never rewrite audit attribution.
func extractIP(r *http.Request) string {
	if verifiedIP, ok := r.Context().Value(context_keys.ClientIPKey{}).(string); ok {
		if verifiedIP = strings.TrimSpace(verifiedIP); verifiedIP != "" {
			return verifiedIP
		}
	}

	// Requests outside the normal middleware chain use their socket peer only.
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// ──────────────────────────────────────────────────────────
// statusCapture — wraps ResponseWriter to capture status code
// ──────────────────────────────────────────────────────────

type statusCapture struct {
	http.ResponseWriter
	code    int
	written bool
}

func (sc *statusCapture) WriteHeader(code int) {
	if !sc.written {
		sc.code = code
		sc.written = true
	}
	sc.ResponseWriter.WriteHeader(code)
}

func (sc *statusCapture) Write(b []byte) (int, error) {
	if !sc.written {
		sc.code = http.StatusOK
		sc.written = true
	}
	return sc.ResponseWriter.Write(b)
}

// Flush implements http.Flusher by delegating to the underlying ResponseWriter.
// This is required for streaming endpoints (e.g. NDJSON) that call w.(http.Flusher).
func (sc *statusCapture) Flush() {
	if f, ok := sc.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

// Unwrap supports http.Flusher and other interfaces via ResponseController.
func (sc *statusCapture) Unwrap() http.ResponseWriter {
	return sc.ResponseWriter
}

// ──────────────────────────────────────────────────────────
// Pipeline middleware
// ──────────────────────────────────────────────────────────

// WithAudit is the pipeline stage function.
// It wraps the handler, calls it, then enqueues an audit event asynchronously.
// handlerName is injected from RouteContext at pipeline build time.
func WithAudit(handlerName string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if browsing_mode.Enabled() {
			capture := &statusCapture{ResponseWriter: w, code: http.StatusOK}
			next(capture, r)
			log.Printf("[BROWSING AUDIT] handler=%s method=%s status=%d; database audit disabled", handlerName, r.Method, capture.code)
			return
		}
		// Older clients may still post the now-retired guest fingerprint check.
		// Bypass before capture/queueing, and inspect the incoming identity: a
		// signed-in mismatch clears that identity but must still be audited.
		if handlerName == "auth.CheckFingerprintHandler" && r.URL.Path == "/api/check-fingerprint" && r.Method == http.MethodPost {
			session, err := e_sessions.Load(r)
			userID := 0
			if session != nil {
				userID, _ = session.Values["user_id"].(int)
			}
			if err != nil || userID <= 1 {
				next(w, r)
				return
			}
		}
		start := time.Now()

		// Wrap writer to capture status code
		capture := &statusCapture{ResponseWriter: w, code: http.StatusOK}

		// HTTP cannot change status after a stream starts. Keep its semantic
		// failure outcome alongside the status, on this request alone.
		outcome := &requestOutcome{}
		r = r.WithContext(context.WithValue(r.Context(), requestOutcomeKey{}, outcome))
		next(capture, r)

		// Build audit event (non-blocking — runs after handler returns)
		duration := time.Since(start)
		operationType := InferOperationType(handlerName)
		if !outcome.failed.Load() && !shouldEnqueueAuditEvent(handlerName, operationType, r.Method, capture.code, r.URL.Path) {
			return
		}

		// Extract the user from the session (best-effort, no error = anonymous). The
		// name is read by id when the batch is written; the session carries none.
		var userID *int
		session, err := e_sessions.GetOrCreateSession(w, r)
		if err == nil && session != nil {
			if uid, ok := session.Values["user_id"].(int); ok {
				userID = &uid
			}
		}

		ev := AuditEvent{
			CreatedAt:     start,
			UserID:        userID,
			HandlerName:   handlerName,
			HTTPMethod:    r.Method,
			URLPath:       r.URL.Path,
			TableName:     extractTableName(r),
			OperationType: operationType,
			Success:       !outcome.failed.Load() && capture.code >= 200 && capture.code < 400,
			IPAddress:     extractIP(r),
			DurationMS:    int(duration.Milliseconds()),
		}

		enqueue(ev)
	}
}
