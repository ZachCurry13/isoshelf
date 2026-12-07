package testboot

import (
	"errors"
	"os/exec"
	"sync"
)

// tail keeps the last few kilobytes written to it: what QEMU said, for when
// it stops before it has shown anything.
type tail struct {
	mu sync.Mutex
	b  []byte
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.b = append(t.b, p...)
	if len(t.b) > 4096 {
		t.b = t.b[len(t.b)-4096:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.b)
}

// Session is one running test.
type Session struct {
	Image string
	cmd   *exec.Cmd
	said  *tail
	done  chan struct{}
	mu    sync.Mutex
	err   error
}

// Start runs QEMU on image (absolute path), without a shell, and returns at
// once. The test ends when its window is closed or Stop is called. tmp, when
// set, is the folder QEMU keeps its throwaway layer in: whatever a disk image
// writes during the test goes there instead of over the image. QEMU unlinks
// that file as soon as it has made it, so the room is given back when the test
// ends however it ends, and nothing is left behind to pile up.
func Start(qemu, image string, uefi bool, tmp string) (*Session, error) {
	return start(qemu, image, uefi, "", tmp)
}

// StartHeadless runs QEMU with no window of its own: the screen is at the VNC
// address (see ArgsWith) for as long as it runs.
func StartHeadless(qemu, image string, uefi bool, vnc, tmp string) (*Session, error) {
	return start(qemu, image, uefi, vnc, tmp)
}

func start(qemu, image string, uefi bool, vnc, tmp string) (*Session, error) {
	if qemu == "" {
		return nil, ErrNoQEMU
	}
	firmware := ""
	if uefi {
		if firmware = Firmware(qemu); firmware == "" {
			return nil, errors.New("no UEFI firmware was found for QEMU; start the test without UEFI")
		}
	}
	args, err := ArgsWith(image, firmware, vnc)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(qemu, args...)
	if tmp != "" {
		cmd.Env = append(cmd.Environ(), "TMPDIR="+tmp)
	}
	said := &tail{}
	cmd.Stderr = said
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &Session{Image: image, cmd: cmd, said: said, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
		close(s.done)
	}()
	return s, nil
}

// Done is closed when the test has ended.
func (s *Session) Done() <-chan struct{} { return s.done }

// Running says whether the test window is still open.
func (s *Session) Running() bool {
	select {
	case <-s.done:
		return false
	default:
		return true
	}
}

// Stop closes the test. It is safe to call after the test ended.
func (s *Session) Stop() {
	if s.Running() {
		s.cmd.Process.Kill()
		<-s.done
	}
}

// Said is what QEMU wrote to its error output, last part only.
func (s *Session) Said() string { return s.said.String() }

// Err is why the test ended, once it has: nil when its window was closed.
func (s *Session) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}
