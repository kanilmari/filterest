// rolling_readiness_test.go
// Exercises actual readiness responses for unknown or unauthenticated rolling intent.
// Uses only in-memory HTTP requests and never connects to a database.
// Keeps the manager from mistaking ordinary version markers for rolling approval.
package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	backend "easelect/backend/core_components"
)

func TestRollingReadinessRefusesUnknownAndUnauthenticatedModes(t *testing.T) {
	resetSystemDesiredStateForTest(t)
	previousDB := backend.Db
	backend.Db = nil
	t.Cleanup(func() { backend.Db = previousDB })
	restore := replaceSystemReadinessProbe(buildSystemReadinessResponse)
	defer restore()
	for _, test := range []struct{ mode, reason string }{
		{"rolling", "rolling_admission_refused"},
		{"ROLLING", "rolling_update_mode_invalid"},
		{"parallel", "rolling_update_mode_invalid"},
	} {
		t.Run(test.mode, func(t *testing.T) {
			t.Setenv("FILTEREST_UPDATE_MODE", test.mode)
			response := buildSystemReadinessResponse()
			if response.Ready || response.AcceptingNewWork || response.AcceptingAPIRequests || !containsString(response.Reasons, test.reason) {
				t.Fatal("rolling refusal did not close readiness and admission claims")
			}
			recorder := httptest.NewRecorder()
			systemReadyHandler(recorder, newSystemRequest(http.MethodGet, "/system/ready", ""))
			if recorder.Code != http.StatusServiceUnavailable {
				t.Fatalf("rolling readiness status = %d", recorder.Code)
			}
			var payload systemReadyResponse
			if err := json.Unmarshal(recorder.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if payload.Ready || payload.AcceptingAPIRequests || !containsString(payload.Reasons, test.reason) {
				t.Fatal("HTTP payload lost the rolling refusal")
			}
			statusRecorder := httptest.NewRecorder()
			systemInstanceStatusHandler(statusRecorder, newSystemRequest(http.MethodGet, "/system/instance-status", ""))
			var status systemInstanceStatusResponse
			if err := json.Unmarshal(statusRecorder.Body.Bytes(), &status); err != nil {
				t.Fatal(err)
			}
			if statusRecorder.Code != http.StatusOK || status.Ready || status.AcceptingNewWork || status.AcceptingAPIRequests || !containsString(status.Reasons, test.reason) {
				t.Fatal("manager status contradicted the readiness refusal")
			}
		})
	}
	for _, mode := range []string{"", "single"} {
		t.Run("ordinary="+mode, func(t *testing.T) {
			t.Setenv("FILTEREST_UPDATE_MODE", mode)
			response := buildSystemReadinessResponse()
			if !response.AcceptingNewWork || !response.AcceptingAPIRequests || containsString(response.Reasons, "rolling_admission_refused") {
				t.Fatal("ordinary readiness acquired a rolling refusal")
			}
		})
	}
}
