package transfer

import (
	"errors"
	"net"
	"strconv"
)

func (e *Engine) Scan(code string) (string, error) {
	addr, pass, err := parseCode(code)
	if err != nil {
		return "", err
	}
	ip, port, _ := net.SplitHostPort(addr)
	e.mu.Lock()
	own := strconv.Itoa(e.data.Config.Port)
	e.mu.Unlock()
	if port == own {
		for _, h := range Addresses() {
			if h == ip {
				return "", errors.New("这是本机设备码，请扫描其他设备")
			}
		}
	}
	// A valid offline address is still useful in the list. A successful
	// handshake replaces the placeholder with the remote's persistent ID.
	e.mu.Lock()
	known := false
	for _, d := range e.data.Devices {
		if d.Addr == addr {
			known = true
			break
		}
	}
	if !known && len(e.peers) < MaxPeers {
		e.data.Devices = append(e.data.Devices, Device{ID: "pending:" + addr, Name: ip, Addr: addr})
		e.mark()
	}
	e.mu.Unlock()
	id, err := e.Connect(addr, pass)
	if err != nil {
		return "", err
	}
	e.Select(id)
	return id, nil
}
