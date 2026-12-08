package testboot

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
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
// once. The test ends when its window is closed or Stop is called. With uefi
// it starts the way a newer computer does; the rest of o about the machine is
// filled in here. tmp is where its throwaway drives are kept while it runs ("" for the system's temporary folder).
func Start(qemu, image string, uefi bool, o Options, tmp string) (*Session, error) {
	if qemu == "" {
		return nil, ErrNoQEMU
	}
	if uefi {
		if o.Firmware = Firmware(qemu); o.Firmware == "" {
			return nil, errors.New("no UEFI firmware was found for QEMU; start the test without UEFI")
		}
	}
	switch strings.ToLower(filepath.Ext(image)) {
	case ".img", ".raw":
		stick, err := newStick(image, tmp)
		if err != nil {
			return nil, err
		}
		o.Stick = stick
	}
	disk, err := newDisk(tmp)
	if err != nil {
		os.Remove(o.Stick)
		return nil, err
	}
	o.Disk, o.MemoryMB, o.CPUs = disk, memoryFor(freeMemory()), cpus()
	throwAway := func() {
		os.Remove(o.Stick)
		os.Remove(o.Disk)
	}
	args, err := ArgsWith(image, o)
	if err != nil {
		throwAway()
		return nil, err
	}
	cmd := exec.Command(qemu, args...)
	if tmp != "" {
		cmd.Env = append(cmd.Environ(), "TMPDIR="+tmp)
	}
	said := &tail{}
	cmd.Stderr = said
	if err := cmd.Start(); err != nil {
		throwAway()
		return nil, err
	}
	s := &Session{Image: image, cmd: cmd, said: said, done: make(chan struct{})}
	go func() {
		err := cmd.Wait()
		throwAway()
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
