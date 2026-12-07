// add_row_submission_receipt_test.go
// Checks that the add-row receipt fingerprints every value the handler can read (#194).
// Builds real multipart requests, so the boundary differs between copies.
// Database behaviour is proved by dtt_crud_workflows/row_submission_retry_postgres_test.go.
package dtt_1_row_create

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func addRowRequest(t *testing.T, query url.Values, payload string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("jsonPayload", payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.WriteField("submission_attempt_id", "6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11"); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest(http.MethodPost, "/api/add-row-multipart?"+query.Encode(), &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = request.MultipartForm.RemoveAll() })
	return request
}

func TestAddRowSubmissionDigestCoversQueryValues(t *testing.T) {
	digest := func(request *http.Request) string {
		t.Helper()
		value, err := addRowSubmissionDigest(request, 10)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	plain := url.Values{"dataset": {"tiketit"}}
	first := digest(addRowRequest(t, plain, `{"otsikko":"A"}`))
	if resend := digest(addRowRequest(t, plain, `{"otsikko":"A"}`)); resend != first {
		t.Fatal("the same save got another digest")
	}
	// r.FormValue("jsonPayload") returns a query value before the multipart one, so
	// a query payload is what the handler saves and must change the digest.
	withQueryA := url.Values{"dataset": {"tiketit"}, "jsonPayload": {`{"otsikko":"A"}`}}
	withQueryB := url.Values{"dataset": {"tiketit"}, "jsonPayload": {`{"otsikko":"B"}`}}
	requestA := addRowRequest(t, withQueryA, `{"otsikko":"A"}`)
	requestB := addRowRequest(t, withQueryB, `{"otsikko":"A"}`)
	if requestB.FormValue("jsonPayload") != `{"otsikko":"B"}` {
		t.Fatal("the handler no longer reads the query payload first; revisit this test")
	}
	if digest(requestA) == digest(requestB) {
		t.Fatal("a changed query payload kept the digest")
	}
	if digest(addRowRequest(t, url.Values{"dataset": {"toinen"}}, `{"otsikko":"A"}`)) == first {
		t.Fatal("another dataset name kept the digest")
	}
}
