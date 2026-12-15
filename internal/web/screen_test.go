package web

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMain lets this test program stand in for QEMU: started with the fake
// switch set, it does what QEMU's -vnc option would - listens on the socket
// it was told and echoes what it is sent - and never runs any tests.
func TestMain(m *testing.M) {
	if os.Getenv("ISOSHELF_FAKE_QEMU") != "" {
		for i, a := range os.Args {
			if a == "-vnc" && i+1 < len(os.Args) {
				if sock, ok := strings.CutPrefix(os.Args[i+1], "unix:"); ok {
					l, err := net.Listen("unix", sock)
					if err != nil {
						os.Exit(1)
					}
					for {
						c, err := l.Accept()
						if err != nil {
							os.Exit(0)
						}
						go io.Copy(c, c)
					}
				}
			}
		}
		select {} // not asked for a screen: just run until killed
	}
	os.Exit(m.Run())
}

// wsRequest opens a WebSocket to the server the way a browser's page would.
func wsRequest(t *testing.T, addr, origin string, cookie bool) (net.Conn, *bufio.Reader, string) {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	key := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef"))
	req := "GET /api/testboot/screen HTTP/1.1\r\nHost: " + addr + "\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: " + key + "\r\n"
	if origin != "" {
		req += "Origin: " + origin + "\r\n"
	}
	if cookie {
		req += "Cookie: " + cookieName + "=" + testToken + "\r\n"
	}
	c.Write([]byte(req + "\r\n"))
	br := bufio.NewReader(c)
	status, _ := br.ReadString('\n')
	for {
		line, err := br.ReadString('\n')
		if err != nil || line == "\r\n" {
			break
		}
		if strings.HasPrefix(line, "Sec-WebSocket-Accept:") {
			sum := sha1.Sum([]byte(key + wsGUID))
			if got := strings.TrimSpace(strings.TrimPrefix(line, "Sec-WebSocket-Accept:")); got != base64.StdEncoding.EncodeToString(sum[:]) {
				t.Errorf("accept key %q is wrong", got)
			}
		}
	}
	return c, br, status
}

func maskedFrame(op byte, payload []byte) []byte {
	key := []byte{1, 2, 3, 4}
	f := []byte{0x80 | op}
	switch n := len(payload); {
	case n < 126:
		f = append(f, 0x80|byte(n))
	default:
		f = append(f, 0x80|126, byte(n>>8), byte(n))
	}
	f = append(f, key...)
	for i, b := range payload {
		f = append(f, b^key[i%4])
	}
	return f
}

func readFrame(t *testing.T, br *bufio.Reader) (byte, []byte) {
	t.Helper()
	var head [2]byte
	if _, err := io.ReadFull(br, head[:]); err != nil {
		t.Fatal(err)
	}
	n := int(head[1] & 0x7f)
	if n == 126 {
		var b [2]byte
		io.ReadFull(br, b[:])
		n = int(binary.BigEndian.Uint16(b[:]))
	}
	p := make([]byte, n)
	io.ReadFull(br, p)
	return head[0] & 0x0f, p
}

func TestAScreenIsCarriedToTheBrowserOnlyForTheSameSiteAndSignedInAndSwitchedOn(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in for QEMU listens on a unix socket")
	}
	t.Setenv("ISOSHELF_FAKE_QEMU", "1")
	old := findQEMU
	findQEMU = func() string { return os.Args[0] }
	t.Cleanup(func() { findQEMU = old })

	dir := sampleDrive(t)
	s := newServer(t, testDirs(t), dir)
	s.cfg.AnyHost = true // as in a container: answers to any address
	request(t, s, http.MethodPost, "/api/scan", nil)
	waitIdle(t, s)
	srv := httptest.NewServer(s)
	defer srv.Close()
	addr := strings.TrimPrefix(srv.URL, "http://")

	// Off until the server's owner switches it on.
	if rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "netboot.xyz.iso"}); rec.Code != http.StatusConflict {
		t.Fatalf("started without the switch: %d", rec.Code)
	}
	request(t, s, http.MethodPost, "/api/settings", map[string]bool{"test_boot_on_server": true})
	if _, _, status := wsRequest(t, addr, "http://"+addr, true); !strings.Contains(status, "404") {
		t.Errorf("a screen with no test running: %q", status)
	}
	rec := request(t, s, http.MethodPost, "/api/testboot", map[string]any{"path": "netboot.xyz.iso"})
	if rec.Code != http.StatusAccepted {
		t.Fatalf("start: %d %s", rec.Code, rec.Body)
	}
	defer request(t, s, http.MethodPost, "/api/testboot/stop", nil)
	if got := decode[testBootJSON](t, rec); got.Mode != "browser" || got.Running != "netboot.xyz.iso" {
		t.Errorf("state %+v", got)
	}

	if _, _, status := wsRequest(t, addr, "http://evil.example", true); !strings.Contains(status, "403") {
		t.Errorf("another site's page got a screen: %q", status)
	}
	if _, _, status := wsRequest(t, addr, "", true); !strings.Contains(status, "403") {
		t.Errorf("a request with no origin got a screen: %q", status)
	}
	if _, _, status := wsRequest(t, addr, "http://"+addr, false); !strings.Contains(status, "403") {
		t.Errorf("a visitor who isn't signed in got a screen: %q", status)
	}

	c, br, status := wsRequest(t, addr, "http://"+addr, true)
	defer c.Close()
	if !strings.Contains(status, "101") {
		t.Fatalf("the page's own request: %q", status)
	}
	c.SetDeadline(time.Now().Add(5 * time.Second))
	c.Write(maskedFrame(0x2, []byte("RFB hello")))
	if op, p := readFrame(t, br); op != 0x2 || string(p) != "RFB hello" {
		t.Errorf("echo: op %d %q", op, p)
	}
	// An unmasked frame is not something a browser sends.
	c.Write([]byte{0x82, 0x02, 'h', 'i'})
	if _, err := br.ReadByte(); err == nil {
		t.Error("an unmasked frame was accepted")
	}
}
