// Package testboot starts an image in QEMU, a free program that pretends to
// be a computer, so it can be tried before it goes on a USB stick.
//
// Nothing here writes to the image: a CD image is attached read-only, a disk
// image is attached as a throwaway copy (QEMU's "snapshot" mode, so whatever
// the test writes is thrown away when the window closes), and the virtual
// computer has no network and no other disk. isoshelf never installs QEMU;
// it only looks for it.
package testboot

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

var (
	// ErrNoQEMU means the program that runs the test isn't installed.
	ErrNoQEMU = errors.New("QEMU isn't installed")
	// ErrUnpack means the file is compressed: unpack it (Make bootable) first.
	ErrUnpack = errors.New("this file is compressed; unpack it first")
	// ErrKind means the file isn't something a virtual computer can start.
	ErrKind = errors.New("only .iso, .img and .raw files can be test booted")
)

// Find returns the path of QEMU's 64-bit PC program, or "" when it isn't
// installed.
func Find() string {
	name := "qemu-system-x86_64"
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	if runtime.GOOS == "windows" {
		for _, dir := range []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")} {
			if dir == "" {
				continue
			}
			p := filepath.Join(dir, "qemu", name+".exe")
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

// Firmware returns a UEFI firmware file for QEMU, or "" when none is found.
// Without one the test starts the old way (BIOS), which is what a CD image
// made for older computers needs anyway.
func Firmware(qemu string) string {
	// Complete firmware images first. The "CODE" files are one half of a
	// pair, and have to be attached differently (see ArgsWith).
	list := []string{
		"/usr/share/OVMF/OVMF.fd",
		"/usr/share/edk2/x64/OVMF.4m.fd",
		"/usr/share/edk2/x64/OVMF.fd",
		"/usr/share/ovmf/OVMF.fd",
		"/usr/share/ovmf/bios.bin",
		"/usr/share/edk2/OVMF_CODE_4M.fd",
		"/usr/share/edk2/x64/OVMF_CODE.4m.fd",
		"/usr/share/OVMF/OVMF_CODE_4M.fd",
		"/usr/share/OVMF/OVMF_CODE.fd",
		"/usr/share/qemu/edk2-x86_64-code.fd",
	}
	if qemu != "" {
		list = append(list, filepath.Join(filepath.Dir(qemu), "share", "edk2-x86_64-code.fd"))
	}
	for _, p := range list {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// Args is the argument list that starts image in a virtual computer with its
// own window. image must be an absolute path to a file; firmware is empty for
// BIOS. A comma in a QEMU option's value ends it, so one in a file name is
// doubled.
func Args(image, firmware string) ([]string, error) {
	return ArgsWith(image, firmware, "")
}

// ArgsWith is Args, and with a VNC address the virtual computer has no window
// of its own: its screen is offered at that address instead ("unix:/path" for
// a socket only this machine's isoshelf can reach, or "127.0.0.1:N" for a
// port on this machine), which isoshelf then carries to a page in a browser.
func ArgsWith(image, firmware, vnc string) ([]string, error) {
	if !filepath.IsAbs(image) {
		return nil, fmt.Errorf("testboot: %q is not an absolute path", image)
	}
	drive := "file=" + strings.ReplaceAll(image, ",", ",,")
	switch strings.ToLower(filepath.Ext(image)) {
	case ".iso":
		drive += ",media=cdrom,readonly=on"
	case ".img", ".raw":
		drive += ",format=raw,snapshot=on"
	case ".xz", ".gz", ".zip":
		return nil, ErrUnpack
	default:
		return nil, ErrKind
	}
	args := []string{
		"-name", "isoshelf test: " + strings.ReplaceAll(filepath.Base(image), ",", " "),
		"-m", "2048", "-smp", "2", "-cpu", "max", "-nic", "none",
		// A tablet says where the pointer is, which is what a screen seen from
		// somewhere else needs; a plain mouse only says how far it moved.
		"-usb", "-device", "usb-tablet",
		"-drive", drive,
	}
	if strings.EqualFold(filepath.Ext(image), ".iso") {
		args = append(args, "-boot", "d")
	}
	switch runtime.GOOS {
	case "linux":
		args = append(args, "-accel", "kvm", "-accel", "tcg")
	case "windows":
		args = append(args, "-accel", "whpx", "-accel", "tcg")
	}
	switch {
	case firmware == "":
	case strings.Contains(strings.ToLower(filepath.Base(firmware)), "code"):
		// Half of a pair: QEMU can't load it as a BIOS ("could not load PC
		// BIOS", #134), only as the flash chip it is.
		args = append(args, "-drive", "if=pflash,format=raw,readonly=on,file="+strings.ReplaceAll(firmware, ",", ",,"))
	default:
		args = append(args, "-bios", firmware)
	}
	if vnc != "" {
		// No window, and no way in but the screen: the console that QEMU
		// would otherwise open on its own is switched off.
		args = append(args, "-display", "none", "-vnc", strings.ReplaceAll(vnc, ",", ",,"), "-monitor", "none", "-serial", "none", "-parallel", "none")
	}
	return args, nil
}
