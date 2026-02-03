// Package tcp provides an abstract TCP/IP stack interface with a portable
// implementation backed by Go's standard net package.
package tcp

import (
	"context"
	"errors"
	"net"
	"time"
)

// Common errors returned by the TCP stack.
var (
	ErrNotSupported = errors.New("tcp: operation not supported on this platform")
	ErrTimeout      = errors.New("tcp: operation timed out")
	ErrClosed       = errors.New("tcp: stack is closed")
)

// Stack defines the interface for TCP/IP stack operations.
// Implementations may wrap Go's net package or interface with a kernel module.
type Stack interface {
	// Listen returns a listener accepting connections on the given address.
	Listen(network, address string) (Listener, error)

	// Dial establishes an outbound connection to the given address.
	Dial(network, address string) (Conn, error)

	// Close shuts down the stack and all associated resources.
	Close() error
}

// Listener accepts inbound connections.
type Listener interface {
	// Accept blocks until a new connection is received.
	Accept() (Conn, error)

	// Close stops listening.
	Close() error

	// Addr returns the listener's network address.
	Addr() net.Addr
}

// Conn represents a TCP connection.
type Conn interface {
	net.Conn

	// SetReadDeadline sets the read deadline on the connection.
	SetReadDeadline(t time.Time) error

	// SetWriteDeadline sets the write deadline on the connection.
	SetWriteDeadline(t time.Time) error
}

// NetStack is a portable TCP stack implementation backed by Go's net package.
type NetStack struct {
	dialer    net.Dialer
	listenCfg net.ListenConfig
	closed    bool
}

// NewNetStack creates a new NetStack with default settings.
func NewNetStack() *NetStack {
	return &NetStack{}
}

// Listen returns a net.Listener wrapping the standard library's listen.
func (s *NetStack) Listen(network, address string) (Listener, error) {
	if s.closed {
		return nil, ErrClosed
	}
	l, err := s.listenCfg.Listen(context.Background(), network, address)
	if err != nil {
		return nil, err
	}
	return &netListener{l}, nil
}

// Dial connects to the given address using the standard dialer.
func (s *NetStack) Dial(network, address string) (Conn, error) {
	if s.closed {
		return nil, ErrClosed
	}
	conn, err := s.dialer.DialContext(context.Background(), network, address)
	if err != nil {
		return nil, err
	}
	return &netConn{conn}, nil
}

// Close marks the stack as closed. Existing connections are not affected.
func (s *NetStack) Close() error {
	s.closed = true
	return nil
}

// netListener wraps a standard net.Listener to satisfy the Listener interface.
type netListener struct {
	net.Listener
}

// Accept wraps net.Listener.Accept and returns a Conn.
func (l *netListener) Accept() (Conn, error) {
	conn, err := l.Listener.Accept()
	if err != nil {
		return nil, err
	}
	return &netConn{conn}, nil
}

// netConn wraps a standard net.Conn to satisfy the Conn interface.
type netConn struct {
	net.Conn
}
