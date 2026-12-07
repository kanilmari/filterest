// digest_test.go
// Checks the save's content digest and the browser attempt id the receipts rely on.
// Parses real multipart bodies, so the boundary and field order differ between copies.
// Database behaviour is proved by dtt_crud_workflows/row_submission_retry_postgres_test.go.
package row_submission_receipts

import (
	"bytes"
	"mime/multipart"
	"strings"
	"testing"
)

type formPart struct {
	name, filename, content string
}

func parseForm(t *testing.T, parts ...formPart) *multipart.Form {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	for _, part := range parts {
		if part.filename == "" {
			if err := writer.WriteField(part.name, part.content); err != nil {
				t.Fatal(err)
			}
			continue
		}
		file, err := writer.CreateFormFile(part.name, part.filename)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte(part.content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	form, err := multipart.NewReader(&body, writer.Boundary()).ReadForm(1 << 20)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = form.RemoveAll() })
	return form
}

func digestOf(t *testing.T, tableUID int64, parts ...formPart) string {
	t.Helper()
	digest, err := Digest(parseForm(t, parts...), ActionAddRow, tableUID)
	if err != nil {
		t.Fatal(err)
	}
	return digest
}

func TestDigestIdentifiesTheSameSave(t *testing.T) {
	base := []formPart{
		{name: "jsonPayload", content: `{"title":"Kuva","count":12345678901234567890,"_childRows":[{"relationId":5,"data":{}}]}`},
		{name: FormField, content: "6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11"},
		{name: "file_child_0", filename: "kuva.png", content: "\x89PNG picture bytes"},
	}
	first := digestOf(t, 10, base...)
	if !strings.HasPrefix(first, "v1:") || len(first) != len("v1:")+64 {
		t.Fatalf("digest format %q", first)
	}
	// A resend builds a new body with a new boundary; key order in the JSON may differ
	// and the attempt id is not content.
	resend := digestOf(t, 10,
		formPart{name: "file_child_0", filename: "kuva.png", content: "\x89PNG picture bytes"},
		formPart{name: FormField, content: "0b9f6a40-8d7e-4c2b-a1f3-5e6d7c8b9a01"},
		formPart{name: "jsonPayload", content: `{"_childRows":[{"data":{},"relationId":5}],"count":12345678901234567890, "title":"Kuva"}`},
	)
	if resend != first {
		t.Fatalf("same save digests differ: %s %s", first, resend)
	}
	for name, changed := range map[string]string{
		"another dataset": digestOf(t, 11, base...),
		"another field value": digestOf(t, 10, formPart{name: "jsonPayload", content: `{"title":"Kuva2","count":12345678901234567890,"_childRows":[{"relationId":5,"data":{}}]}`},
			base[2]),
		"a large number off by one": digestOf(t, 10, formPart{name: "jsonPayload", content: `{"title":"Kuva","count":12345678901234567891,"_childRows":[{"relationId":5,"data":{}}]}`},
			base[2]),
		"other picture bytes":       digestOf(t, 10, base[0], formPart{name: "file_child_0", filename: "kuva.png", content: "\x89PNG other bytes"}),
		"other picture name":        digestOf(t, 10, base[0], formPart{name: "file_child_0", filename: "kuva2.png", content: "\x89PNG picture bytes"}),
		"picture for another child": digestOf(t, 10, base[0], formPart{name: "file_child_1", filename: "kuva.png", content: "\x89PNG picture bytes"}),
		"no picture":                digestOf(t, 10, base[0]),
	} {
		if changed == first {
			t.Errorf("%s kept the digest", name)
		}
	}
}

func TestAttemptIDAcceptsOneCanonicalUUID(t *testing.T) {
	if id, ok, err := AttemptID(parseForm(t, formPart{name: "jsonPayload", content: "{}"})); id != "" || ok || err != nil {
		t.Fatalf("absent id: %q %v %v", id, ok, err)
	}
	id, ok, err := AttemptID(parseForm(t, formPart{name: FormField, content: " 6F0C1E52-6D0B-4D55-9A3E-2F3C5B8A7D11 "}))
	if err != nil || !ok || id != "6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11" {
		t.Fatalf("valid id: %q %v %v", id, ok, err)
	}
	for _, refused := range [][]formPart{
		{{name: FormField, content: ""}},
		{{name: FormField, content: "not-an-id"}},
		{{name: FormField, content: "6f0c1e526d0b4d559a3e2f3c5b8a7d11"}},
		{{name: FormField, content: "6f0c1e52-6d0b-4d55-9a3e-2f3c5b8a7d11"}, {name: FormField, content: "0b9f6a40-8d7e-4c2b-a1f3-5e6d7c8b9a01"}},
	} {
		if _, _, err := AttemptID(parseForm(t, refused...)); err == nil {
			t.Errorf("accepted %+v", refused)
		}
	}
}
