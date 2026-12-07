// digest.go
// Reads the browser's attempt id and fingerprints the save it belongs to (#194).
// Bridges a parsed multipart form and the receipt that binds an attempt to its content.
// Exists so a resend is recognised by what it saves, never by the multipart boundary.
package row_submission_receipts

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"mime/multipart"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// FormField carries the browser's attempt id next to jsonPayload.
const FormField = "submission_attempt_id"

// digestVersion names the fingerprint below. A future change to what it covers
// gets a new version, so an older receipt is never compared with a new digest.
const digestVersion = "v1"

var attemptIDPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// AttemptID returns the form's attempt id in canonical lower case. ok is false
// when the caller sent none; an empty, malformed or repeated id is an error.
func AttemptID(form *multipart.Form) (id string, ok bool, err error) {
	if form == nil {
		return "", false, nil
	}
	values, present := form.Value[FormField]
	if !present {
		return "", false, nil
	}
	if len(values) != 1 {
		return "", false, errors.New("submission attempt id must appear once")
	}
	id = strings.ToLower(strings.TrimSpace(values[0]))
	if !attemptIDPattern.MatchString(id) {
		return "", false, errors.New("submission attempt id must be a UUID")
	}
	return id, true, nil
}

// Digest fingerprints one save: the action, the dataset, every form value except
// the attempt id (jsonPayload in canonical key order) and, for every file, its
// field, name, declared type, size and the SHA-256 of its bytes. Only the digest
// is kept; no content reaches the receipt or the logs.
func Digest(form *multipart.Form, action string, tableUID int64) (string, error) {
	if form == nil {
		return "", errors.New("submission digest needs a parsed form")
	}
	sum := sha256.New()
	writeFields(sum, "filterest row submission", digestVersion, action, strconv.FormatInt(tableUID, 10))
	for _, key := range sortedKeys(form.Value) {
		if key == FormField {
			continue
		}
		for _, value := range form.Value[key] {
			if key == "jsonPayload" {
				value = canonicalJSON(value)
			}
			writeFields(sum, "value", key, value)
		}
	}
	for _, key := range sortedKeys(form.File) {
		for _, header := range form.File[key] {
			fileSum, size, err := fileDigest(header)
			if err != nil {
				return "", fmt.Errorf("submission digest: %w", err)
			}
			writeFields(sum, "file", key, header.Filename, header.Header.Get("Content-Type"),
				strconv.FormatInt(size, 10), fileSum)
		}
	}
	return digestVersion + ":" + hex.EncodeToString(sum.Sum(nil)), nil
}

// writeFields length-prefixes every part, so no two different saves share a byte stream.
func writeFields(sum hash.Hash, parts ...string) {
	var length [8]byte
	for _, part := range parts {
		binary.BigEndian.PutUint64(length[:], uint64(len(part)))
		sum.Write(length[:])
		io.WriteString(sum, part)
	}
}

// canonicalJSON orders object keys and keeps every number exactly as written.
// Text that is not JSON is fingerprinted as it is; the handler refuses it later.
func canonicalJSON(text string) string {
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	var value interface{}
	if err := decoder.Decode(&value); err != nil {
		return text
	}
	if _, err := decoder.Token(); err != io.EOF {
		return text
	}
	var canonical bytes.Buffer
	encoder := json.NewEncoder(&canonical)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return text
	}
	return canonical.String()
}

func fileDigest(header *multipart.FileHeader) (string, int64, error) {
	file, err := header.Open()
	if err != nil {
		return "", 0, err
	}
	defer file.Close()
	sum := sha256.New()
	size, err := io.Copy(sum, file)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(sum.Sum(nil)), size, nil
}

func sortedKeys[V any](values map[string]V) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
