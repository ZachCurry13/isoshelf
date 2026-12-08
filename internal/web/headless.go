package web

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/ZachCurry13/isoshelf/internal/testboot"
)

// maxServerTest is how long a test on a server may run before it is stopped.
const maxServerTest = 2 * time.Hour

// startHeadlessLocked starts a test with no window, its screen on a socket
// only this machine can reach (a private folder, on Windows a port on
// 127.0.0.1), and waits until the screen is there. The folder goes when the
// test ends. s.mu must be held.
func (s *Server) startHeadlessLocked(image string, uefi, network bool) (*testboot.Session, error) {
	dir, err := os.MkdirTemp("", "isoshelf-screen-")
	if err != nil {
		return nil, err
	}
	var addr screenAddr
	var vnc string
	if runtime.GOOS == "windows" {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			os.RemoveAll(dir)
			return nil, err
		}
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		addr = screenAddr{"tcp", fmt.Sprintf("127.0.0.1:%d", port)}
		vnc = fmt.Sprintf("127.0.0.1:%d", port-5900)
	} else {
		sock := filepath.Join(dir, "screen.sock")
		addr, vnc = screenAddr{"unix", sock}, "unix:"+sock
	}
	session, err := testboot.Start(findQEMU(), image, uefi, testboot.Options{VNC: vnc, Network: network}, s.testScratch())
	if err != nil {
		os.RemoveAll(dir)
		return nil, err
	}
	go func() {
		<-session.Done()
		os.RemoveAll(dir)
	}()
	// A test somebody forgot about would hold two gigabytes of this server's
	// memory for ever.
	time.AfterFunc(maxServerTest, session.Stop)
	deadline := time.Now().Add(8 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case <-session.Done():
			return nil, errors.New("QEMU stopped at once: " + whyStopped(session.Said()))
		default:
		}
		if c, err := net.Dial(addr.network, addr.address); err == nil {
			c.Close()
			s.bootScreen = addr
			return session, nil
		}
		time.Sleep(50 * time.Millisecond)
	}
	session.Stop()
	return nil, errors.New("the screen didn't come up")
}

// whyStopped is what QEMU said, without its notes about there being no KVM:
// it carries on without that, so they only bury the line that matters (#134).
func whyStopped(said string) string {
	var keep []string
	for _, line := range strings.Split(strings.TrimSpace(said), "\n") {
		if !strings.Contains(line, "-accel kvm") && !strings.Contains(line, "falling back to tcg") {
			keep = append(keep, line)
		}
	}
	return strings.Join(keep, "\n")
}

// testScratch is where a running test keeps what it writes: beside isoshelf's
// own settings, which on a NAS is the config folder, usually on the faster
// drive. "" (the system's temporary folder) when there is nowhere else.
func (s *Server) testScratch() string {
	if s.cfg.Dirs.Config == "" {
		return ""
	}
	dir := filepath.Join(s.cfg.Dirs.Config, "test-boot")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ""
	}
	return dir
}
