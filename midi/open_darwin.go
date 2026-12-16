//go:build darwin && cgo

package midi

import "time"

func openConn(name string, recv func([]byte, time.Time)) (Conn, error) {
	c, err := openCore(name, recv)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func listPorts() ([]string, []string, error) {
	s, d := listCore()
	return s, d, nil
}
