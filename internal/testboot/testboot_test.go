package testboot

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

// argsFor is ArgsWith for a test: a disk image gets a stand-in stick.
func argsFor(image string, o Options) ([]string, error) {
	o.Stick = "/tmp/stick.qcow2"
	return ArgsWith(image, o)
}

func TestArgsAttachACDReadOnlyAndADiskAsAStick(t *testing.T) {
	dir := t.TempDir()
	iso, _ := argsFor(filepath.Join(dir, "a.iso"), Options{})
	if !slices.Contains(iso, "file="+filepath.Join(dir, "a.iso")+",media=cdrom,readonly=on") {
		t.Errorf("a CD image isn't attached read-only: %v", iso)
	}
	img := filepath.Join(dir, "a.img")
	got, _ := argsFor(img, Options{})
	if !slices.Contains(got, "if=none,id=stick,format=qcow2,file=/tmp/stick.qcow2") || strings.Contains(strings.Join(got, " "), "="+img) {
		t.Errorf("a disk image must only be reached through its stick: %v", got)
	}
}

func TestThereIsNoNetworkUnlessAsked(t *testing.T) {
	image := filepath.Join(t.TempDir(), "a.iso")
	off, _ := argsFor(image, Options{})
	on, _ := argsFor(image, Options{Network: true})
	nic := func(a []string) string { return a[slices.Index(a, "-nic")+1] }
	if nic(off) != "none" || nic(on) != "user" {
		t.Errorf("network: off %q, on %q", nic(off), nic(on))
	}
}

func TestTheStickIsBiggerThanASmallImageAndLeavesItAlone(t *testing.T) {
	dir := t.TempDir()
	image := filepath.Join(dir, "a.img")
	os.WriteFile(image, []byte("the image"), 0o444)
	left := filepath.Join(dir, stickPrefix+"old.qcow2")
	os.WriteFile(left, nil, 0o600)

	stick, err := newStick(image, dir)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(stick)
	if string(b[:4]) != "QFI\xfb" || binary.BigEndian.Uint64(b[24:]) != StickSize {
		t.Errorf("not a %d byte qcow2", int64(StickSize))
	}
	at, n := binary.BigEndian.Uint64(b[8:]), binary.BigEndian.Uint32(b[16:])
	if got := string(b[at : at+uint64(n)]); got != image {
		t.Errorf("the stick lies over %q", got)
	}
	if after, _ := os.ReadFile(image); string(after) != "the image" {
		t.Error("the image changed")
	}
	if _, err := os.Stat(left); err == nil {
		t.Error("a stick left behind was not cleared")
	}
}

func TestACommaInTheNameDoesNotStartAnotherOption(t *testing.T) {
	got, err := argsFor(filepath.Join(t.TempDir(), "a,b,readonly=off.iso"), Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range got {
		if strings.HasPrefix(a, "file=") && !strings.Contains(a, "a,,b,,readonly=off.iso,media=cdrom") {
			t.Errorf("commas aren't doubled: %s", a)
		}
	}
}

func TestArgsRefuseWhatCannotBeStarted(t *testing.T) {
	abs := t.TempDir()
	for name, want := range map[string]error{"a.iso.xz": ErrUnpack, "a.zip": ErrUnpack, "a.exe": ErrKind} {
		if _, err := argsFor(filepath.Join(abs, name), Options{}); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", name, err, want)
		}
	}
	if _, err := argsFor("a.iso", Options{}); err == nil {
		t.Error("a relative path was accepted")
	}
}

func TestStartRunsTheProgramWithoutAShellAndStops(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the stand-in for QEMU")
	}
	dir := t.TempDir()
	fake := filepath.Join(dir, "qemu-system-x86_64")
	log := filepath.Join(dir, "args")
	os.WriteFile(fake, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > "+log+"\nexec sleep 30\n"), 0o755)
	t.Setenv("PATH", dir)
	if got := Find(); got != fake {
		t.Fatalf("Find() = %q, want %q", got, fake)
	}
	s, err := Start(fake, filepath.Join(dir, "x.iso"), false, Options{}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !s.Running() {
		t.Error("not running right after Start")
	}
	for i := 0; i < 50; i++ {
		if b, _ := os.ReadFile(log); strings.Contains(string(b), "x.iso") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	s.Stop()
	if s.Running() {
		t.Error("still running after Stop")
	}
	s.Stop() // a second Stop is harmless
	if b, _ := os.ReadFile(log); !strings.Contains(string(b), "media=cdrom") {
		t.Errorf("the program wasn't given the image: %q", b)
	}
}

func TestStartWithoutQEMUSaysSo(t *testing.T) {
	if _, err := Start("", "/x.iso", false, Options{}, ""); !errors.Is(err, ErrNoQEMU) {
		t.Errorf("got %v", err)
	}
}

func TestAHeadlessTestHasNoWindowAndNoConsole(t *testing.T) {
	args, err := argsFor(filepath.Join(t.TempDir(), "a.iso"), Options{VNC: "unix:/run/x,y/vnc.sock"})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"none", "unix:/run/x,,y/vnc.sock"} {
		if !slices.Contains(args, want) {
			t.Errorf("%q missing from %v", want, args)
		}
	}
	plain, _ := argsFor(filepath.Join(t.TempDir(), "a.iso"), Options{})
	if slices.Contains(plain, "-vnc") || slices.Contains(plain, "-display") {
		t.Errorf("a test with a window was given a display setting: %v", plain)
	}
}

// A CODE firmware file is half of a pair: loading it as a BIOS fails with
// "could not load PC BIOS" (#134), so it goes in as a flash chip.
func TestFirmwareIsAttachedTheWayItsKindNeeds(t *testing.T) {
	image := filepath.Join(t.TempDir(), "a.iso")
	whole, _ := argsFor(image, Options{Firmware: "/usr/share/OVMF/OVMF.fd"})
	if !slices.Contains(whole, "-bios") {
		t.Errorf("a complete firmware: %v", whole)
	}
	half, _ := argsFor(image, Options{Firmware: "/usr/share/OVMF/OVMF_CODE.fd"})
	if slices.Contains(half, "-bios") || !slices.Contains(half, "if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE.fd") {
		t.Errorf("half a firmware: %v", half)
	}
}

// The virtual computer gets a tablet, so the pointer lands where it is put,
// and QEMU is told where to keep what a test writes.
func TestTheTestComputerHasATabletAndWritesWhereItIsTold(t *testing.T) {
	args, _ := argsFor(filepath.Join(t.TempDir(), "a.iso"), Options{})
	if !slices.Contains(args, "usb-tablet") {
		t.Errorf("no tablet: %v", args)
	}
	if runtime.GOOS == "windows" {
		return // the stand-in below is a shell script
	}
	dir, tmp := t.TempDir(), t.TempDir()
	fake, log := filepath.Join(dir, "qemu-system-x86_64"), filepath.Join(dir, "env")
	os.WriteFile(fake, []byte("#!/bin/sh\nprintf %s \"$TMPDIR\" > "+log+"\n"), 0o755)
	s, err := Start(fake, filepath.Join(dir, "x.iso"), false, Options{}, tmp)
	if err != nil {
		t.Fatal(err)
	}
	<-s.Done()
	if got, _ := os.ReadFile(log); string(got) != tmp {
		t.Errorf("TMPDIR = %q, want %q", got, tmp)
	}
}

func TestTheMachineIsSizedToWhatCanBeSpared(t *testing.T) {
	const g = 1 << 30
	for free, want := range map[int64]int{0: 2048, 5 * g: 2048, 6 * g: 4096, 20 * g: 8192} {
		if got := memoryFor(free); got != want {
			t.Errorf("%d GB free: %d MB, want %d", free/g, got, want)
		}
	}
	for left, want := range map[int64]int64{100 * g: DiskSize, 20 * g: 16 * g, 11 * g: 0} {
		if got := diskFor(left); got != want {
			t.Errorf("%d GB of room: a %d GB drive, want %d", left/g, got/g, want/g)
		}
	}
	args, _ := argsFor(filepath.Join(t.TempDir(), "a.iso"), Options{Disk: "/tmp/d,1.qcow2", MemoryMB: 4096, CPUs: 4})
	for _, want := range []string{"4096", "4", "format=qcow2,if=ide,index=1,file=/tmp/d,,1.qcow2"} {
		if !slices.Contains(args, want) {
			t.Errorf("%q missing from %v", want, args)
		}
	}
}
