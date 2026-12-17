//go:build !darwin || !cgo

package midi

import "time"

func openConn(string, bool, func([]byte, time.Time)) (Conn, error) { return nil, ErrUnsupported }

func listPorts() ([]string, []string, error) { return nil, nil, ErrUnsupported }
