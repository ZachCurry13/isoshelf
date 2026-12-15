package web

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
)

// A small WebSocket server, only as much as carrying a virtual computer's
// screen to a browser needs: binary messages, pings, closing, and nothing
// else (no compression, no text messages, no extensions). It is written here
// rather than pulled in because that is all of it, and a library would bring
// far more than this ever uses.

const (
	wsGUID     = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"
	wsMaxFrame = 1 << 20 // the most any one message from the browser may carry
)

var errWS = errors.New("websocket: bad frame")

type wsConn struct {
	c  net.Conn
	br *bufio.Reader
	mu sync.Mutex // one writer at a time
}

// upgradeWS turns a request into a WebSocket. A browser's page can open one
// to any address, so the Origin must be this very page's own address: that is
// what stops a page on another site from using the cookie to open a screen.
func upgradeWS(w http.ResponseWriter, r *http.Request) (*wsConn, error) {
	h := r.Header
	if r.Method != http.MethodGet || !strings.EqualFold(h.Get("Upgrade"), "websocket") ||
		!strings.Contains(strings.ToLower(h.Get("Connection")), "upgrade") ||
		h.Get("Sec-WebSocket-Version") != "13" {
		http.Error(w, "This address is for the page's own screen viewer.", http.StatusBadRequest)
		return nil, errors.New("not a websocket request")
	}
	if o, err := url.Parse(h.Get("Origin")); err != nil || o.Host == "" || o.Host != r.Host {
		http.Error(w, "Not from this page.", http.StatusForbidden)
		return nil, errors.New("wrong origin")
	}
	if raw, err := base64.StdEncoding.DecodeString(h.Get("Sec-WebSocket-Key")); err != nil || len(raw) != 16 {
		http.Error(w, "Bad key.", http.StatusBadRequest)
		return nil, errors.New("bad key")
	}
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "Can't be upgraded here.", http.StatusInternalServerError)
		return nil, errors.New("no hijacker")
	}
	sum := sha1.Sum([]byte(h.Get("Sec-WebSocket-Key") + wsGUID))
	c, brw, err := hj.Hijack()
	if err != nil {
		return nil, err
	}
	reply := "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: " +
		base64.StdEncoding.EncodeToString(sum[:]) + "\r\nCache-Control: no-store\r\n\r\n"
	if _, err := c.Write([]byte(reply)); err != nil {
		c.Close()
		return nil, err
	}
	return &wsConn{c: c, br: brw.Reader}, nil
}

// read returns the next binary message from the browser. Pings are answered,
// a close ends it with io.EOF, and anything the browser has no business
// sending (an unmasked frame, a text message, an oversize one) is an error.
func (w *wsConn) read() ([]byte, error) {
	var msg []byte
	for {
		var head [2]byte
		if _, err := io.ReadFull(w.br, head[:]); err != nil {
			return nil, err
		}
		fin, op, masked, n := head[0]&0x80 != 0, head[0]&0x0f, head[1]&0x80 != 0, int64(head[1]&0x7f)
		if head[0]&0x70 != 0 || !masked {
			return nil, errWS
		}
		switch n {
		case 126:
			var b [2]byte
			if _, err := io.ReadFull(w.br, b[:]); err != nil {
				return nil, err
			}
			n = int64(binary.BigEndian.Uint16(b[:]))
		case 127:
			var b [8]byte
			if _, err := io.ReadFull(w.br, b[:]); err != nil {
				return nil, err
			}
			if v := binary.BigEndian.Uint64(b[:]); v > wsMaxFrame {
				return nil, errWS
			} else {
				n = int64(v)
			}
		}
		if n > wsMaxFrame || int64(len(msg))+n > wsMaxFrame {
			return nil, errWS
		}
		var key [4]byte
		if _, err := io.ReadFull(w.br, key[:]); err != nil {
			return nil, err
		}
		payload := make([]byte, n)
		if _, err := io.ReadFull(w.br, payload); err != nil {
			return nil, err
		}
		for i := range payload {
			payload[i] ^= key[i%4]
		}
		switch op {
		case 0x8: // close
			w.write(0x8, nil)
			return nil, io.EOF
		case 0x9: // ping
			if n > 125 || !fin {
				return nil, errWS
			}
			if err := w.write(0xA, payload); err != nil {
				return nil, err
			}
		case 0xA: // pong
		case 0x2, 0x0: // binary, or the rest of one
			msg = append(msg, payload...)
			if fin {
				return msg, nil
			}
		default:
			return nil, errWS
		}
	}
}

// write sends one unmasked frame.
func (w *wsConn) write(op byte, p []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	head := []byte{0x80 | op}
	switch n := len(p); {
	case n < 126:
		head = append(head, byte(n))
	case n < 1<<16:
		head = append(head, 126, byte(n>>8), byte(n))
	default:
		head = append(head, 127, 0, 0, 0, 0, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}
	if _, err := w.c.Write(head); err != nil {
		return err
	}
	_, err := w.c.Write(p)
	return err
}

func (w *wsConn) writeBinary(p []byte) error { return w.write(0x2, p) }
func (w *wsConn) close()                     { w.c.Close() }
