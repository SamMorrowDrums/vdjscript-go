package midi

import (
	"errors"
	"sync/atomic"
	"time"
)

// ErrClosed is returned when writing to a closed connection.
var ErrClosed = errors.New("midi: connection closed")

// ErrUnsupported is returned by Open, OpenExisting and List where this
// package has no MIDI driver (it uses CoreMIDI on macOS with cgo). Use
// New with your own Conn elsewhere.
var ErrUnsupported = errors.New("midi: no MIDI driver on this platform")

// ErrPortUnavailable reports a missing source or destination in OpenExisting.
var ErrPortUnavailable = errors.New("midi: existing source and destination required")

// Open connects to VirtualDJ over the MIDI port named name, and starts
// tracking what VirtualDJ pushes back.
//
// If a MIDI destination with that name exists, such as an IAC Driver bus
// (DefaultPortName, "IAC Driver Bus 1", or just "Bus 1"), Open sends
// to it and listens to the source of the same name. VirtualDJ then keeps
// the port across restarts of your program. Otherwise Open publishes a
// virtual source and destination with that name, which VirtualDJ sees
// only if it starts after them and loses when the program exits.
func Open(name string, opts ...Option) (*Port, error) {
	return openPort(name, false, opts...)
}

// OpenExisting opens an existing bidirectional MIDI bus, such as an IAC
// bus. It never creates virtual ports. It confirms the MIDI endpoints
// exist, not that VirtualDJ is attached or processing their messages.
func OpenExisting(name string, opts ...Option) (*Port, error) {
	return openPort(name, true, opts...)
}

func openPort(name string, existing bool, opts ...Option) (*Port, error) {
	var port atomic.Pointer[Port]
	conn, err := openConn(name, existing, func(msgs []byte, at time.Time) {
		if p := port.Load(); p != nil {
			p.Receive(msgs, at)
		}
	})
	if err != nil {
		return nil, err
	}
	p, err := New(conn, opts...)
	if err != nil {
		conn.Close()
		return nil, err
	}
	port.Store(p)
	return p, nil
}

// List returns the names of the MIDI sources and destinations on this
// machine, as Open matches them.
func List() (sources, destinations []string, err error) { return listPorts() }
