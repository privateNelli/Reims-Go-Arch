//go:build unix

package control

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"time"
)

func currentUserScope() string {
	sum := sha256.Sum256([]byte("uid:" + strconv.Itoa(os.Getuid())))
	return hex.EncodeToString(sum[:8])
}

func ListenWithOptions(socketPath string, handler Handler, options Options) (*Server, error) {
	return listenWithHooks(socketPath, handler, options, serverHooks{})
}

func listenWithHooks(socketPath string, handler Handler, options Options, hooks serverHooks) (*Server, error) {
	if handler == nil {
		return nil, errors.New("control handler is required")
	}
	if socketPath == "" {
		socketPath = PipeName()
	}
	listener, err := listenUnix(socketPath)
	if err != nil {
		return nil, err
	}
	return startServer(listener, handler, options, hooks, func() { _ = os.Remove(socketPath) }), nil
}

func listenUnix(socketPath string) (net.Listener, error) {
	if err := os.MkdirAll(filepath.Dir(socketPath), 0o700); err != nil {
		return nil, fmt.Errorf("create the Reims-Go control socket directory: %w", err)
	}
	ln, err := net.Listen("unix", socketPath)
	if err != nil && errors.Is(err, syscall.EADDRINUSE) {
		if conn, dialErr := net.DialTimeout("unix", socketPath, 200*time.Millisecond); dialErr == nil {
			_ = conn.Close()
			return nil, fmt.Errorf("listen on the Reims-Go control socket: %w", err)
		}
		_ = os.Remove(socketPath)
		ln, err = net.Listen("unix", socketPath)
	}
	if err != nil {
		return nil, fmt.Errorf("listen on the Reims-Go control socket: %w", err)
	}
	if err := os.Chmod(socketPath, 0o600); err != nil {
		_ = ln.Close()
		_ = os.Remove(socketPath)
		return nil, fmt.Errorf("restrict the Reims-Go control socket: %w", err)
	}
	return &unixListener{Listener: ln, uid: uint32(os.Getuid())}, nil
}

type unixListener struct {
	net.Listener
	uid uint32
}

func (l *unixListener) Accept() (net.Conn, error) {
	for {
		conn, err := l.Listener.Accept()
		if err != nil {
			return nil, err
		}
		if unixPeerUID(conn) == l.uid {
			return conn, nil
		}
		_ = conn.Close()
	}
}

func Dial(ctx context.Context) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "unix", PipeName())
}
