package web

import (
	"io"
	"net"
	"net/http"
	"sync"
)

// carryScreen joins a browser's WebSocket to the virtual computer's screen
// (a VNC connection on this machine) and carries bytes both ways until either
// end closes. It is the only way anything reaches that screen.
func carryScreen(ws *wsConn, network, address string) {
	vnc, err := net.Dial(network, address)
	if err != nil {
		ws.close()
		return
	}
	var once sync.Once
	end := func() { once.Do(func() { ws.close(); vnc.Close() }) }
	defer end()
	go func() {
		defer end()
		for {
			msg, err := ws.read()
			if err != nil {
				return
			}
			if _, err := vnc.Write(msg); err != nil {
				return
			}
		}
	}()
	buf := make([]byte, 64<<10)
	for {
		n, err := vnc.Read(buf)
		if n > 0 && ws.writeBinary(buf[:n]) != nil {
			return
		}
		if err != nil {
			if err != io.EOF {
				return
			}
			return
		}
	}
}

// screen is the page's way to the screen of the test that is running.
func (s *Server) screen(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	network, address := "", ""
	if s.boot != nil && s.boot.Running() {
		network, address = s.bootScreen.network, s.bootScreen.address
	}
	s.mu.Unlock()
	if address == "" {
		http.Error(w, "No test is running.", http.StatusNotFound)
		return
	}
	ws, err := upgradeWS(w, r)
	if err != nil {
		return // upgradeWS has already answered
	}
	carryScreen(ws, network, address)
}
