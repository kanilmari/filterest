// http_socket_listener.go
// Provides the optional private Unix HTTP listener for a networkless reader.
// Connects the maintenance reverse proxy without giving the reader IP egress.
// A pre-existing socket/file is never replaced or removed by this process.
package browsing_mode

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
)

const HTTPSocketPath = "/run/filterest-browse-http/http.sock"

// ValidateHTTPSocket refuses socket transport in an ordinary writer process.
func ValidateHTTPSocket(path string) error {
	if path == "" {
		return nil
	}
	if !Enabled() || path != HTTPSocketPath {
		return fmt.Errorf("HTTP socket requires the explicit standby reader and its fixed socket path")
	}
	return nil
}

// ListenHTTP exposes only the fixed operator-owned socket, with mode0660.
func ListenHTTP(path string) (net.Listener, func() error, error) {
	if err := ValidateHTTPSocket(path); err != nil {
		return nil, nil, err
	}
	if path == "" {
		return nil, nil, fmt.Errorf("HTTP socket path missing")
	}
	return listenPrivateSocket(path)
}

func listenPrivateSocket(path string) (net.Listener, func() error, error) {
	directory, err := os.Lstat(filepath.Dir(path))
	if err != nil || !directory.IsDir() || directory.Mode()&os.ModeSymlink != 0 || directory.Mode().Perm()&0007 != 0 {
		return nil, nil, fmt.Errorf("HTTP socket parent must be an existing private directory")
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return nil, nil, fmt.Errorf("HTTP socket path already exists or cannot be inspected")
	}
	listener, err := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if err != nil {
		return nil, nil, err
	}
	listener.SetUnlinkOnClose(false)
	identity, err := os.Lstat(path)
	if err != nil {
		listener.Close()
		return nil, nil, err
	}
	cleanup := func() error {
		_ = listener.Close()
		current, err := os.Lstat(path)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if current.Mode()&os.ModeSocket == 0 || !os.SameFile(identity, current) {
			return fmt.Errorf("HTTP socket identity changed; foreign node retained")
		}
		return os.Remove(path)
	}
	if err := os.Chmod(path, 0660); err != nil {
		_ = cleanup()
		return nil, nil, err
	}
	return listener, cleanup, nil
}

// PrivateUnixHTTPRequest recognizes server-owned listener metadata, never a header.
// The socket ACL is the same trusted host-proxy boundary as a loopback listener.
func PrivateUnixHTTPRequest(r *http.Request) bool {
	address, ok := r.Context().Value(http.LocalAddrContextKey).(*net.UnixAddr)
	return Enabled() && ok && address.Net == "unix" && address.Name == HTTPSocketPath
}
