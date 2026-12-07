package testboot

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestArgsAttachACDReadOnlyAndADiskAsACopy(t *testing.T) {
	dir := t.TempDir()
	iso, _ := Args(filepath.Join(dir, "a.iso"), "")
	if !slices.Contains(iso, "file="+filepath.Join(dir, "a.iso")+",media=cdrom,readonly=on") {
		t.Errorf("a CD image isn't attached read-only: %v", iso)
	}
	img, _ := Args(filepath.Join(dir, "a.img"), "")
	if !slices.Contains(img, "file="+filepath.Join(dir, "a.img")+",format=raw,snapshot=on") {
		t.Errorf("a disk image isn't attached as a throwaway copy: %v", img)
	}
	if !slices.Contains(iso, "none") {
		t.Errorf("the test computer has a network: %v", iso)
	}
}

func TestACommaInTheNameDoesNotStartAnotherOption(t *testing.T) {
	args, err := Args(filepath.Join(t.TempDir(), "a,b,readonly=off.iso"), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range args {
		if strings.HasPrefix(a, "file=") && !strings.Contains(a, "a,,b,,readonly=off.iso,media=cdrom") {
			t.Errorf("commas aren't doubled: %s", a)
		}
	}
}

func TestArgsRefuseWhatCannotBeStarted(t *testing.T) {
	abs := t.TempDir()
	for name, want := range map[string]error{"a.iso.xz": ErrUnpack, "a.zip": ErrUnpack, "a.exe": ErrKind} {
		if _, err := Args(filepath.Join(abs, name), ""); !errors.Is(err, want) {
			t.Errorf("%s: got %v, want %v", name, err, want)
		}
	}
	if _, err := Args("a.iso", ""); err == nil {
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
	s, err := Start(fake, filepath.Join(dir, "x.iso"), false, "")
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
	if _, err := Start("", "/x.iso", false, ""); !errors.Is(err, ErrNoQEMU) {
		t.Errorf("got %v", err)
	}
}

func TestAHeadlessTestHasNoWindowAndNoConsole(t *testing.T) {
	args, err := ArgsWith(filepath.Join(t.TempDir(), "a.iso"), "", "unix:/run/x,y/vnc.sock")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"none", "unix:/run/x,,y/vnc.sock"} {
		if !slices.Contains(args, want) {
			t.Errorf("%q missing from %v", want, args)
		}
	}
	plain, _ := Args(filepath.Join(t.TempDir(), "a.iso"), "")
	if slices.Contains(plain, "-vnc") || slices.Contains(plain, "-display") {
		t.Errorf("a test with a window was given a display setting: %v", plain)
	}
}

// A CODE firmware file is half of a pair: loading it as a BIOS fails with
// "could not load PC BIOS" (#134), so it goes in as a flash chip.
func TestFirmwareIsAttachedTheWayItsKindNeeds(t *testing.T) {
	image := filepath.Join(t.TempDir(), "a.iso")
	whole, _ := Args(image, "/usr/share/OVMF/OVMF.fd")
	if !slices.Contains(whole, "-bios") {
		t.Errorf("a complete firmware: %v", whole)
	}
	half, _ := Args(image, "/usr/share/OVMF/OVMF_CODE.fd")
	if slices.Contains(half, "-bios") || !slices.Contains(half, "if=pflash,format=raw,readonly=on,file=/usr/share/OVMF/OVMF_CODE.fd") {
		t.Errorf("half a firmware: %v", half)
	}
}

// The virtual computer gets a tablet, so the pointer lands where it is put,
// and QEMU is told where to keep what a test writes.
func TestTheTestComputerHasATabletAndWritesWhereItIsTold(t *testing.T) {
	args, _ := Args(filepath.Join(t.TempDir(), "a.iso"), "")
	if !slices.Contains(args, "usb-tablet") {
		t.Errorf("no tablet: %v", args)
	}
	if runtime.GOOS == "windows" {
		return // the stand-in below is a shell script
	}
	dir, tmp := t.TempDir(), t.TempDir()
	fake, log := filepath.Join(dir, "qemu-system-x86_64"), filepath.Join(dir, "env")
	os.WriteFile(fake, []byte("#!/bin/sh\nprintf %s \"$TMPDIR\" > "+log+"\n"), 0o755)
	s, err := Start(fake, filepath.Join(dir, "x.iso"), false, tmp)
	if err != nil {
		t.Fatal(err)
	}
	<-s.Done()
	if got, _ := os.ReadFile(log); string(got) != tmp {
		t.Errorf("TMPDIR = %q, want %q", got, tmp)
	}
}
