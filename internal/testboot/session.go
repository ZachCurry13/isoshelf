package testboot

import (
	"errors"
	"os/exec"
	"sync"
)

// Session is one running test.
type Session struct {
	Image string
	cmd   *exec.Cmd
	done  chan struct{}
	mu    sync.Mutex
	err   error
}

// Start runs QEMU on image (absolute path), without a shell, and returns at
// once. The test ends when its window is closed or Stop is called.
func Start(qemu, image string, uefi bool) (*Session, error) {
	if qemu == "" {
		return nil, ErrNoQEMU
	}
	firmware := ""
	if uefi {
		if firmware = Firmware(qemu); firmware == "" {
			return nil, errors.New("no UEFI firmware was found for QEMU; start the test without UEFI")
		}
	}
	args, err := Args(image, firmware)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(qemu, args...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	s := &Session{Image: image, cmd: cmd, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		s.mu.Lock()
		s.err = err
		s.mu.Unlock()
		close(s.done)
	}()
	return s, nil
}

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

// Err is why the test ended, once it has: nil when its window was closed.
func (s *Session) Err() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.err
}
