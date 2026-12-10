// password_reset_shutdown_test.go
// Verifies that a password-reset reply's promised mail is recorded as work an application stop waits for.
// Connects the reset request handler with the process's shutdown work tracker.
// Keeps a stop from ending the process between the "code sent" reply and the mail itself.
package auth

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	backend "easelect/backend/core_components"
	"easelect/backend/core_components/shutdown_jobs"
)

func TestPasswordResetMailIsWorkTheStopWaitsFor(t *testing.T) {
	prepareLoginHandlerSessionStore(t)
	t.Setenv("SESSION_KEY", "reset-test-signing-key-32-characters")
	origDB, origConf := backend.Db, backend.DbConfidential
	backend.Db = openPasswordResetMockDB(t, passwordResetMockConfig{})
	backend.DbConfidential = openPasswordResetMockDB(t, passwordResetMockConfig{userLookupFound: true, userID: 77})
	release, delivered := make(chan struct{}), make(chan int, 1)
	previousDelivery := passwordResetDelivery
	passwordResetDelivery = func(id int, _ string) {
		<-release
		delivered <- id
	}
	t.Cleanup(func() {
		backend.Db, backend.DbConfidential = origDB, origConf
		passwordResetDelivery = previousDelivery
	})

	cookie := seedSessionCookie(t, map[interface{}]interface{}{"csrf_token": "csrf-stop"})
	req := httptest.NewRequest(http.MethodPost, "/api/request-password-reset-otp", strings.NewReader(`{"identifier":"known-user","csrf_token":"csrf-stop"}`))
	req.AddCookie(cookie)
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	RequestPasswordResetOTPHandler(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rr.Code, rr.Body.String())
	}
	// The reply has promised the code; until it is sent, a stop sees the mail.
	if running := shutdown_jobs.Default.Running(); running["password-reset mail"] != 1 {
		t.Fatalf("running work = %v; the promised mail is not recorded", running)
	}
	close(release)
	if id := <-delivered; id != 77 {
		t.Fatalf("delivered to %d", id)
	}
	deadline := time.Now().Add(2 * time.Second)
	for shutdown_jobs.Default.Running()["password-reset mail"] != 0 {
		if time.Now().After(deadline) {
			t.Fatal("the sent mail is still recorded as running")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
