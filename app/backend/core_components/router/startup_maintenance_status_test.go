package router

import (
	backend "easelect/backend/core_components"
	"encoding/json"
	"net/http/httptest"
	"runtime"
	"testing"
	"time"
)

func TestSystemStartupMaintenanceMetadataDoesNotGateReadiness(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	backend.StartStartupMaintenance(func() { close(entered); <-release })
	<-entered
	before := buildSystemReadinessResponse()
	if before.StartupMaintenanceComplete {
		t.Fatal("unfinished maintenance reported complete")
	}
	request := func(path string) (*httptest.ResponseRecorder, map[string]any) {
		req := httptest.NewRequest("GET", path, nil)
		req.RemoteAddr = "127.0.0.1:12345"
		out := httptest.NewRecorder()
		if path == "/system/ready" {
			systemReadyHandler(out, req)
		} else {
			systemInstanceStatusHandler(out, req)
		}
		body := map[string]any{}
		if err := json.Unmarshal(out.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		return out, body
	}
	codeBefore := map[string]int{}
	for _, path := range []string{"/system/ready", "/system/instance-status"} {
		out, body := request(path)
		codeBefore[path] = out.Code
		if done, ok := body["startup_maintenance_complete"].(bool); !ok || done {
			t.Fatal("missing or false completion metadata was lost", body)
		}
	}
	close(release)
	deadline := time.Now().Add(time.Second)
	for !backend.StartupMaintenanceComplete() && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	after := buildSystemReadinessResponse()
	if !after.StartupMaintenanceComplete || before.Ready != after.Ready || before.Status != after.Status || before.AcceptingNewWork != after.AcceptingNewWork {
		t.Fatal("completion metadata changed readiness/admission or did not complete")
	}
	for _, path := range []string{"/system/ready", "/system/instance-status"} {
		out, body := request(path)
		if out.Code != codeBefore[path] || body["startup_maintenance_complete"] != true {
			t.Fatal("HTTP outcome changed or completion metadata missing", body)
		}
	}
}
