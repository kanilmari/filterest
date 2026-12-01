// http_socket_listener_test.go
// Exercises the private reader listener and exact-node cleanup ownership.
// Uses disposable local Unix sockets, never a service or installation path.
// Host execution is explicit because restricted sandboxes deny socket creation.
package browsing_mode

import (
	"context"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestHTTPSocketRequiresExplicitReader(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	defer Configure("")
	Configure("")
	if ValidateHTTPSocket(HTTPSocketPath) == nil {
		t.Fatal("writer accepted reader socket")
	}
	Configure(Mode)
	if ValidateHTTPSocket(HTTPSocketPath) != nil {
		t.Fatal("reader rejected fixed socket")
	}
	if ValidateHTTPSocket("/tmp/other.sock") == nil {
		t.Fatal("reader accepted arbitrary socket")
	}
}

func TestPrivateHTTPSocketLifecycle(t *testing.T) {
	t.Setenv("FILTEREST_BROWSING_EXPIRES_AT", time.Now().UTC().Add(20*time.Minute).Format("2006-01-02T15:04:05Z"))
	if os.Getenv("FILTEREST_TEST_LOCAL_SOCKETS") != "1" {
		t.Skip("local Unix sockets disabled; enable FILTEREST_TEST_LOCAL_SOCKETS=1 on host")
	}
	root, err := os.MkdirTemp("", "browse-http-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(root)
	path := filepath.Join(root, "http.sock")
	listener, cleanup, err := listenPrivateSocket(path)
	if err != nil {
		t.Fatal(err)
	}
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("reader")) })}
	defer server.Close()
	go server.Serve(listener)
	client := &http.Client{Timeout: time.Second, Transport: &http.Transport{DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, "unix", path)
	}}}
	response, err := client.Get("http://reader.invalid/")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	client.CloseIdleConnections()
	if err != nil || string(body) != "reader" {
		t.Fatal("Unix HTTP read failed", err)
	}
	info, err := os.Lstat(path)
	if err != nil || info.Mode().Perm() != 0660 {
		t.Fatal("incorrect socket mode", err)
	}
	if err := cleanup(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatal("own socket retained")
	}
	if err := os.WriteFile(path, []byte("foreign"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := listenPrivateSocket(path); err == nil {
		t.Fatal("existing file replaced")
	}
	os.Remove(path)
	listener, cleanup, err = listenPrivateSocket(path)
	if err != nil {
		t.Fatal(err)
	}
	listener.Close()
	os.Remove(path)
	os.WriteFile(path, []byte("foreign replacement"), 0600)
	if err := cleanup(); err == nil {
		t.Fatal("foreign replacement not reported")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "foreign replacement" {
		t.Fatal("foreign replacement was removed")
	}
}
